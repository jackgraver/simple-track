package facts

import (
	"context"
	"math"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/engine"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// RawSource reads the current user's raw tables on every call.
type RawSource struct{}

func NewRawSource() RawSource { return RawSource{} }

func owned(ctx context.Context, table string) *gorm.DB {
	return database.From(ctx).Table(table).Scopes(database.Owned(ctx)).Where(table + ".deleted_at IS NULL")
}

// joinOwned joins table's live rows whose column is the parent's id and that have the same owner.
func joinOwned(kind, table, column, parent string) string {
	return kind + " " + table + " ON " + table + "." + column + " = " + parent + ".id AND " +
		table + ".user_id = " + parent + ".user_id AND " + table + ".deleted_at IS NULL"
}

func (RawSource) Load(ctx context.Context, from, to clock.Day, exerciseIDs []uint) (engine.Facts, error) {
	var out engine.Facts
	if to.Before(from) {
		return out, nil
	}
	l := loader{ctx: ctx, first: from, last: to, days: map[clock.Day]*engine.DailyFacts{}}
	for d := from; !d.After(to); d = d.AddDays(1) {
		l.days[d] = &engine.DailyFacts{Date: d}
		out.Days = append(out.Days, engine.DailyFacts{})
	}
	for _, step := range []func() error{l.weights, l.steps, l.diet, l.workouts} {
		if err := step(); err != nil {
			return engine.Facts{}, err
		}
	}
	lifts, err := l.lifts(exerciseIDs)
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
	ctx         context.Context
	first, last clock.Day
	days        map[clock.Day]*engine.DailyFacts
}

func (l loader) onDays(table string) *gorm.DB {
	return owned(l.ctx, table).Where(table+".date BETWEEN ? AND ?", l.first, l.last)
}

func (l loader) weights() error {
	var rows []struct {
		Date      clock.Day
		WeightLbs float64
	}
	if err := l.onDays("body_weight_logs").Select("date, weight_lbs").Order("date, id").Scan(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		l.days[r.Date].WeightLbs = ptr(r.WeightLbs)
	}
	return nil
}

func (l loader) steps() error {
	var rows []struct {
		Date  clock.Day
		Steps int
	}
	if err := l.onDays("step_logs").Select("date, steps").Order("date, id").Scan(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		l.days[r.Date].Steps = ptr(r.Steps)
	}
	return nil
}

func ptr[T any](v T) *T { return &v }

func round2(x float64) float64 { return math.Round(x*100) / 100 }

type plan struct {
	ID            uint
	Calories      float64
	Protein       float64
	EffectiveFrom *clock.Day
}

// planFor is the plan in force on day, as the diet module picks it: the latest effective_from not
// after the day, else the oldest plan.
func planFor(plans []plan, day clock.Day) *plan {
	var best *plan
	for i := range plans {
		p := &plans[i]
		if p.EffectiveFrom == nil || p.EffectiveFrom.After(day) {
			continue
		}
		if best == nil || p.EffectiveFrom.After(*best.EffectiveFrom) ||
			(*p.EffectiveFrom == *best.EffectiveFrom && p.ID > best.ID) {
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
		if p := planFor(plans, d); p != nil {
			f.KcalTarget, f.ProteinTarget = ptr(p.Calories), ptr(p.Protein)
		}
	}

	var logged []struct {
		Date              clock.Day
		Calories, Protein float64
	}
	err := l.onDays("days").
		Select("days.date, COALESCE(SUM(foods.calories * meal_items.amount), 0) AS calories, COALESCE(SUM(foods.protein * meal_items.amount), 0) AS protein").
		Joins(joinOwned("JOIN", "day_logs", "day_id", "days")).
		Joins("LEFT JOIN meal_items ON meal_items.meal_id = day_logs.meal_id AND meal_items.user_id = day_logs.user_id AND meal_items.deleted_at IS NULL").
		Joins("LEFT JOIN foods ON foods.id = meal_items.food_id").
		Group("days.date").Scan(&logged).Error
	if err != nil {
		return err
	}
	for _, r := range logged {
		f := l.days[r.Date]
		f.KcalLogged, f.ProteinLogged = ptr(round2(r.Calories)), ptr(round2(r.Protein))
	}
	return nil
}

// workouts fills each day's sessions and cardio minutes. A workout without a logged set or cardio
// isn't a session.
func (l loader) workouts() error {
	var rows []struct {
		Date          clock.Day
		CardioMinutes int
	}
	err := l.onDays("workout_logs").
		Select("workout_logs.date, COALESCE(cardios.minutes, 0) AS cardio_minutes").
		Joins(joinOwned("LEFT JOIN", "cardios", "workout_log_id", "workout_logs")).
		Where("cardios.id IS NOT NULL OR EXISTS (SELECT 1 FROM logged_exercises " +
			joinOwned("JOIN", "logged_sets", "logged_exercise_id", "logged_exercises") +
			" WHERE logged_exercises.workout_log_id = workout_logs.id AND logged_exercises.user_id = workout_logs.user_id" +
			" AND logged_exercises.deleted_at IS NULL)").
		Scan(&rows).Error
	if err != nil {
		return err
	}
	for _, r := range rows {
		l.days[r.Date].Sessions++
		l.days[r.Date].CardioMinutes += r.CardioMinutes
	}
	return nil
}

// lifts returns the sessions of exerciseIDs up to the last day, oldest first.
func (l loader) lifts(exerciseIDs []uint) ([]engine.LiftSession, error) {
	if len(exerciseIDs) == 0 {
		return nil, nil
	}
	var rows []struct {
		LoggedExerciseID uint
		ExerciseID       uint
		Date             clock.Day
		Reps             int
		Weight           float64
		Side             *string
		PairID           *string
		ClientID         *string
	}
	err := owned(l.ctx, "workout_logs").
		Select("logged_exercises.id AS logged_exercise_id, logged_exercises.exercise_id, workout_logs.date, "+
			"logged_sets.reps, logged_sets.weight, logged_sets.side, logged_sets.pair_id, logged_sets.client_id").
		Joins(joinOwned("JOIN", "logged_exercises", "workout_log_id", "workout_logs")).
		Joins(joinOwned("JOIN", "logged_sets", "logged_exercise_id", "logged_exercises")).
		Where("logged_exercises.exercise_id IN ? AND workout_logs.date <= ?", exerciseIDs, l.last).
		Order("workout_logs.date, workout_logs.id, logged_exercises.id, logged_sets.id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := []engine.LiftSession{}
	for start := 0; start < len(rows); {
		first := rows[start]
		var sets []engine.SidedSet
		end := start
		for ; end < len(rows) && rows[end].LoggedExerciseID == first.LoggedExerciseID; end++ {
			r := rows[end]
			sets = append(sets, engine.SidedSet{WeightLbs: round2(r.Weight), Reps: r.Reps,
				Side: deref(r.Side), PairID: deref(r.PairID), ClientID: deref(r.ClientID)})
		}
		out = append(out, engine.LiftSession{ExerciseID: first.ExerciseID, Date: first.Date, Sets: engine.SetsForProgression(sets)})
		start = end
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
