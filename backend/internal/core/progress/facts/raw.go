package facts

import (
	"context"
	"math"
	"sort"
	"time"

	"be-simpletracker/internal/core/progress/engine"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// RawSource reads the current user's raw tables on every call. The tables store a day as the
// server's local midnight, so days are read back in time.Local: that is the zone that wrote them.
type RawSource struct{}

func NewRawSource() RawSource { return RawSource{} }

func localMidnight(d models.Day) time.Time {
	t := d.Time()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

func dayOf(t time.Time) models.Day { return models.DayOf(t.In(time.Local)) }

func owned(ctx context.Context, table string) *gorm.DB {
	return database.From(ctx).Table(table).Scopes(database.Owned(ctx)).Where(table + ".deleted_at IS NULL")
}

func (RawSource) Load(ctx context.Context, from, to models.Day, exerciseIDs []uint) (engine.Facts, error) {
	var out engine.Facts
	if to.Before(from) {
		return out, nil
	}
	l := loader{ctx: ctx, from: localMidnight(from), end: localMidnight(to.AddDays(1)), days: map[models.Day]*engine.DailyFacts{}}
	for d := from; !d.After(to); d = d.AddDays(1) {
		l.days[d] = &engine.DailyFacts{Date: d}
		out.Days = append(out.Days, engine.DailyFacts{})
	}
	for _, step := range []func() error{l.weights, l.steps, l.diet} {
		if err := step(); err != nil {
			return engine.Facts{}, err
		}
	}
	lifts, err := l.workouts(exerciseIDs)
	if err != nil {
		return engine.Facts{}, err
	}
	for i := range out.Days {
		out.Days[i] = *l.days[from.AddDays(i)]
	}
	out.Lifts = lifts
	return out, nil
}

type loader struct {
	ctx       context.Context
	from, end time.Time
	days      map[models.Day]*engine.DailyFacts
}

func (l loader) day(t time.Time) *engine.DailyFacts { return l.days[dayOf(t)] }

func (l loader) inRange(table string) *gorm.DB {
	return owned(l.ctx, table).Where("date >= ? AND date < ?", l.from, l.end)
}

func (l loader) weights() error {
	var rows []struct {
		Date      time.Time
		WeightLbs float64
	}
	if err := l.inRange("body_weight_logs").Select("date, weight_lbs").Order("date, id").Scan(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		if d := l.day(r.Date); d != nil {
			d.WeightLbs = ptr(r.WeightLbs)
		}
	}
	return nil
}

func (l loader) steps() error {
	var rows []struct {
		Date  time.Time
		Steps int
	}
	if err := l.inRange("step_logs").Select("date, steps").Order("date, id").Scan(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		if d := l.day(r.Date); d != nil {
			d.Steps = ptr(r.Steps)
		}
	}
	return nil
}

func ptr[T any](v T) *T { return &v }

func round2(x float64) float64 { return math.Round(x*100) / 100 }

type plan struct {
	ID            uint
	Calories      float64
	Protein       float64
	EffectiveFrom *time.Time
}

// planFor is the plan in force on day, as the diet module picks it: the latest effective_from not
// after the day, else the oldest plan.
func planFor(plans []plan, day time.Time) *plan {
	var best *plan
	for i := range plans {
		p := &plans[i]
		if p.EffectiveFrom == nil || p.EffectiveFrom.After(day) {
			continue
		}
		if best == nil || p.EffectiveFrom.After(*best.EffectiveFrom) ||
			(p.EffectiveFrom.Equal(*best.EffectiveFrom) && p.ID > best.ID) {
			best = p
		}
	}
	if best != nil {
		return best
	}
	for i := range plans {
		if best == nil || plans[i].ID < best.ID {
			best = &plans[i]
		}
	}
	return best
}

func (l loader) diet() error {
	var plans []plan
	if err := owned(l.ctx, "plans").Select("id, calories, protein, effective_from").Scan(&plans).Error; err != nil {
		return err
	}
	for d, f := range l.days {
		if p := planFor(plans, localMidnight(d)); p != nil {
			f.KcalTarget, f.ProteinTarget = ptr(p.Calories), ptr(p.Protein)
		}
	}

	var dayRows []struct {
		ID   uint
		Date time.Time
	}
	if err := l.inRange("days").Select("id, date").Scan(&dayRows).Error; err != nil || len(dayRows) == 0 {
		return err
	}
	dayOfID := map[uint]models.Day{}
	dayIDs := make([]uint, len(dayRows))
	for i, r := range dayRows {
		dayOfID[r.ID] = dayOf(r.Date)
		dayIDs[i] = r.ID
	}
	var logs []struct{ DayID, MealID uint }
	if err := owned(l.ctx, "day_logs").Select("day_id, meal_id").Where("day_id IN ?", dayIDs).Scan(&logs).Error; err != nil || len(logs) == 0 {
		return err
	}
	mealIDs := make([]uint, len(logs))
	for i, r := range logs {
		mealIDs[i] = r.MealID
	}
	var items []struct {
		MealID, FoodID uint
		Amount         float64
	}
	if err := owned(l.ctx, "meal_items").Select("meal_id, food_id, amount").Where("meal_id IN ?", mealIDs).Scan(&items).Error; err != nil {
		return err
	}
	foodIDs := make([]uint, 0, len(items))
	seen := map[uint]bool{}
	for _, it := range items {
		if !seen[it.FoodID] {
			seen[it.FoodID] = true
			foodIDs = append(foodIDs, it.FoodID)
		}
	}
	type macros struct{ Calories, Protein float64 }
	foods := map[uint]macros{}
	if len(foodIDs) > 0 {
		var rows []struct {
			ID       uint
			Calories float64
			Protein  float64
		}
		if err := database.From(l.ctx).Table("foods").Select("id, calories, protein").Where("id IN ?", foodIDs).Scan(&rows).Error; err != nil {
			return err
		}
		for _, r := range rows {
			foods[r.ID] = macros{r.Calories, r.Protein}
		}
	}
	mealTotals := map[uint]macros{}
	for _, it := range items {
		m := mealTotals[it.MealID]
		f := foods[it.FoodID]
		m.Calories += f.Calories * it.Amount
		m.Protein += f.Protein * it.Amount
		mealTotals[it.MealID] = m
	}
	for _, lg := range logs {
		f := l.days[dayOfID[lg.DayID]]
		if f == nil {
			continue
		}
		if f.KcalLogged == nil {
			f.KcalLogged, f.ProteinLogged = ptr(0.0), ptr(0.0)
		}
		*f.KcalLogged += mealTotals[lg.MealID].Calories
		*f.ProteinLogged += mealTotals[lg.MealID].Protein
	}
	for _, f := range l.days {
		if f.KcalLogged != nil {
			f.KcalLogged, f.ProteinLogged = ptr(round2(*f.KcalLogged)), ptr(round2(*f.ProteinLogged))
		}
	}
	return nil
}

type logRow struct {
	ID   uint
	Date time.Time
}

type exerciseRow struct {
	ID, WorkoutLogID, ExerciseID uint
}

type setRow struct {
	LoggedExerciseID uint
	Reps             int
	Weight           float64
	Side             *string
	PairID           *string
	ClientID         *string
}

func ids[T any](rows []T, id func(T) uint) []uint {
	out := make([]uint, 0, len(rows))
	seen := map[uint]bool{}
	for _, r := range rows {
		if v := id(r); !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// workouts fills each day's sessions and cardio minutes and returns the lift sessions of
// exerciseIDs.
func (l loader) workouts(exerciseIDs []uint) ([]engine.LiftSession, error) {
	var windowLogs []logRow
	if err := l.inRange("workout_logs").Select("id, date").Scan(&windowLogs).Error; err != nil {
		return nil, err
	}
	logDay := map[uint]models.Day{}
	for _, r := range windowLogs {
		logDay[r.ID] = dayOf(r.Date)
	}

	var goalExercises []exerciseRow
	if len(exerciseIDs) > 0 {
		if err := owned(l.ctx, "logged_exercises").Select("id, workout_log_id, exercise_id").
			Where("exercise_id IN ?", exerciseIDs).Scan(&goalExercises).Error; err != nil {
			return nil, err
		}
	}
	var liftLogs []logRow
	if len(goalExercises) > 0 {
		err := owned(l.ctx, "workout_logs").Select("id, date").
			Where("id IN ? AND date < ?", ids(goalExercises, func(e exerciseRow) uint { return e.WorkoutLogID }), l.end).Scan(&liftLogs).Error
		if err != nil {
			return nil, err
		}
		for _, r := range liftLogs {
			logDay[r.ID] = dayOf(r.Date)
		}
	}

	hasWork := map[uint]bool{}
	if len(windowLogs) > 0 {
		logIDs := ids(windowLogs, func(r logRow) uint { return r.ID })
		var cardios []struct {
			WorkoutLogID uint
			Minutes      int
		}
		if err := owned(l.ctx, "cardios").Select("workout_log_id, minutes").Where("workout_log_id IN ?", logIDs).Scan(&cardios).Error; err != nil {
			return nil, err
		}
		for _, c := range cardios {
			hasWork[c.WorkoutLogID] = true
			l.days[logDay[c.WorkoutLogID]].CardioMinutes += c.Minutes
		}
		var withSets []exerciseRow
		if err := owned(l.ctx, "logged_exercises").Select("id, workout_log_id, exercise_id").Where("workout_log_id IN ?", logIDs).Scan(&withSets).Error; err != nil {
			return nil, err
		}
		if len(withSets) > 0 {
			var counted []struct{ LoggedExerciseID uint }
			if err := owned(l.ctx, "logged_sets").Select("DISTINCT logged_exercise_id").
				Where("logged_exercise_id IN ?", ids(withSets, func(e exerciseRow) uint { return e.ID })).Scan(&counted).Error; err != nil {
				return nil, err
			}
			has := map[uint]bool{}
			for _, c := range counted {
				has[c.LoggedExerciseID] = true
			}
			for _, e := range withSets {
				if has[e.ID] {
					hasWork[e.WorkoutLogID] = true
				}
			}
		}
		for _, r := range windowLogs {
			if hasWork[r.ID] {
				l.days[logDay[r.ID]].Sessions++
			}
		}
	}
	return l.lifts(goalExercises, logDay)
}

func (l loader) lifts(exercises []exerciseRow, logDay map[uint]models.Day) ([]engine.LiftSession, error) {
	if len(exercises) == 0 {
		return nil, nil
	}
	var sets []setRow
	if err := owned(l.ctx, "logged_sets").Select("logged_exercise_id, reps, weight, side, pair_id, client_id").
		Where("logged_exercise_id IN ?", ids(exercises, func(e exerciseRow) uint { return e.ID })).Order("id").Scan(&sets).Error; err != nil {
		return nil, err
	}
	byExercise := map[uint][]engine.SidedSet{}
	for _, s := range sets {
		set := engine.SidedSet{WeightLbs: round2(s.Weight), Reps: s.Reps}
		if s.Side != nil {
			set.Side = *s.Side
		}
		if s.PairID != nil {
			set.PairID = *s.PairID
		}
		if s.ClientID != nil {
			set.ClientID = *s.ClientID
		}
		byExercise[s.LoggedExerciseID] = append(byExercise[s.LoggedExerciseID], set)
	}
	type key struct{ log, exercise uint }
	merged := map[key][]engine.SidedSet{}
	var order []key
	for _, e := range exercises {
		if _, ok := logDay[e.WorkoutLogID]; !ok || len(byExercise[e.ID]) == 0 {
			continue
		}
		k := key{e.WorkoutLogID, e.ExerciseID}
		if _, ok := merged[k]; !ok {
			order = append(order, k)
		}
		merged[k] = append(merged[k], byExercise[e.ID]...)
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := logDay[order[i].log], logDay[order[j].log]
		if a != b {
			return a.Before(b)
		}
		return order[i].log < order[j].log
	})
	out := make([]engine.LiftSession, len(order))
	for i, k := range order {
		out[i] = engine.LiftSession{ExerciseID: k.exercise, Date: logDay[k.log], Sets: engine.SetsForProgression(merged[k])}
	}
	return out, nil
}
