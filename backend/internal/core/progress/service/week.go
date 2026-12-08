package service

import (
	"context"
	"encoding/json"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/engine"
	"be-simpletracker/internal/core/progress/facts"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/tracking/common"
	"be-simpletracker/internal/database"
)

const (
	// FactsWeeks is how many weeks of daily facts a week's summary is computed from.
	FactsWeeks = 12

	WeekLive    = "live"
	WeekClosing = "closing"
	WeekClosed  = "closed"
)

var weekFacts facts.Source = facts.NewRawSource()

// WeekView is a gym week and its summary. A closed week's summary is its snapshot; a live or
// closing week's is computed on request.
type WeekView struct {
	Start    models.Day     `json:"start"`
	End      models.Day     `json:"end"`
	Status   string         `json:"status"`
	ClosesAt time.Time      `json:"closes_at"`
	Summary  engine.Summary `json:"summary"`
}

// WeekClosesAt is the end of the week's grace period: midnight at the end of the day after it,
// in the user's timezone.
func WeekClosesAt(s models.Settings, start models.Day) time.Time {
	end := start.AddDays(6).Time()
	return time.Date(end.Year(), end.Month(), end.Day()+2, 0, 0, 0, 0, s.Location())
}

func weekStatus(s models.Settings, start models.Day) string {
	switch {
	case !s.Today().After(start.AddDays(6)):
		return WeekLive
	case clock.Now().Before(WeekClosesAt(s, start)):
		return WeekClosing
	}
	return WeekClosed
}

// GetWeek returns the week starting on start, or the current week when start is nil. A start that
// isn't a week start under the user's settings is invalid.
func GetWeek(ctx context.Context, start *models.Day) (*WeekView, error) {
	settings, err := GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	today := settings.Today()
	first := settings.WeekStart(today)
	if start != nil {
		if settings.WeekStart(*start) != *start {
			return nil, common.Invalid("week start " + start.String() + " is not the first day of a week")
		}
		first = *start
	}
	if first.After(settings.WeekStart(today)) {
		return nil, common.Invalid("week " + first.String() + " hasn't started yet")
	}
	status := weekStatus(settings, first)
	frozen, err := freezes(ctx, settings, first)
	if err != nil {
		return nil, err
	}
	if status != WeekClosed || !frozen {
		view, err := liveWeek(ctx, settings, first)
		if err != nil {
			return nil, err
		}
		taken, err := actionsForWeek(ctx, settings, first)
		if err != nil {
			return nil, err
		}
		markTaken(&view.Summary, taken)
		view.Status = status
		view.ClosesAt = WeekClosesAt(settings, first)
		return view, nil
	}
	snap, err := closeWeek(ctx, settings, first)
	if err != nil {
		return nil, err
	}
	return &WeekView{Start: first, End: first.AddDays(6), Status: WeekClosed, ClosesAt: WeekClosesAt(settings, first), Summary: snap}, nil
}

// freezes reports whether the week gets a snapshot once closed: only weeks from the user's first
// phase on, with saved settings, so history from before setup follows later changes to it.
func freezes(ctx context.Context, settings models.Settings, start models.Day) (bool, error) {
	if !settings.Saved {
		return false, nil
	}
	first, err := firstPhaseWeek(ctx, settings)
	if err != nil || first == nil {
		return false, err
	}
	return !start.Before(*first), nil
}

func firstPhaseWeek(ctx context.Context, settings models.Settings) (*models.Day, error) {
	var firsts []models.Day
	err := database.From(ctx).Model(&models.Phase{}).Scopes(database.Owned(ctx)).
		Order("started_on ASC").Limit(1).Pluck("started_on", &firsts).Error
	if err != nil || len(firsts) == 0 {
		return nil, err
	}
	w := settings.WeekStart(firsts[0])
	return &w, nil
}

// closeWeek returns the week's snapshot, writing it first if there is none. The first writer
// wins, so a concurrent close can't change a frozen week.
func closeWeek(ctx context.Context, settings models.Settings, start models.Day) (engine.Summary, error) {
	if snap, ok, err := readSnapshot(ctx, start); err != nil || ok {
		return snap, err
	}
	live, err := liveWeek(ctx, settings, start)
	if err != nil {
		return engine.Summary{}, err
	}
	actions, err := actionsForWeek(ctx, settings, start)
	if err != nil {
		return engine.Summary{}, err
	}
	markTaken(&live.Summary, actions)
	raw, err := json.Marshal(live.Summary)
	if err != nil {
		return engine.Summary{}, err
	}
	rawActions, err := json.Marshal(actions)
	if err != nil {
		return engine.Summary{}, err
	}
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return engine.Summary{}, database.ErrNoIdentity
	}
	now := clock.Now()
	err = database.From(ctx).Exec(`INSERT INTO week_snapshots
		(user_id, week_start, week_end, engine_version, summary, diet_rating, actions, closed_at, created_at)
		VALUES (?, ?, ?, ?, ?::jsonb, ?, ?::jsonb, ?, ?)
		ON CONFLICT (user_id, week_start) DO NOTHING`,
		id.UserID, start, start.AddDays(6), live.Summary.EngineVersion, string(raw), live.Summary.Week.Diet.Rating, string(rawActions), now, now).Error
	if err != nil {
		return engine.Summary{}, err
	}
	snap, ok, err := readSnapshot(ctx, start)
	if err == nil && !ok {
		err = conflict("week snapshot missing after close")
	}
	return snap, err
}

func readSnapshot(ctx context.Context, start models.Day) (engine.Summary, bool, error) {
	var raws [][]byte
	err := database.From(ctx).Table("week_snapshots").Scopes(database.Owned(ctx)).
		Where("week_start = ?", start).Limit(1).Pluck("summary", &raws).Error
	if err != nil || len(raws) == 0 {
		return engine.Summary{}, false, err
	}
	var sum engine.Summary
	if err := json.Unmarshal(raws[0], &sum); err != nil {
		return engine.Summary{}, false, err
	}
	return sum, true, nil
}

// CloseDueWeeks snapshots every week past its grace period that has none, from the user's first
// phase (at most FactsWeeks weeks back). Users who haven't saved their settings are skipped. It returns how many it wrote.
func CloseDueWeeks(ctx context.Context) (int, error) {
	settings, err := GetSettings(ctx)
	if err != nil {
		return 0, err
	}
	if !settings.Saved {
		return 0, nil
	}
	first, err := firstPhaseWeek(ctx, settings)
	if err != nil || first == nil {
		return 0, err
	}
	cur := settings.WeekStart(settings.Today())
	from := *first
	if floor := cur.AddDays(-FactsWeeks * 7); from.Before(floor) {
		from = floor
	}
	var have []models.Day
	err = database.From(ctx).Table("week_snapshots").Scopes(database.Owned(ctx)).
		Where("week_start >= ?", from).Pluck("week_start", &have).Error
	if err != nil {
		return 0, err
	}
	done := map[string]bool{}
	for _, d := range have {
		done[d.String()] = true
	}
	closed := 0
	for s := from; s.Before(cur); s = s.AddDays(7) {
		if done[s.String()] || weekStatus(settings, s) != WeekClosed {
			continue
		}
		if _, err := closeWeek(ctx, settings, s); err != nil {
			return closed, err
		}
		closed++
	}
	return closed, nil
}

func liveWeek(ctx context.Context, settings models.Settings, start models.Day) (*WeekView, error) {
	today := settings.Today()
	end := start.AddDays(6)
	ref := today
	if ref.After(end) {
		ref = end
	}
	in := engine.Input{WeekStart: start, Today: today}

	phase, err := phaseDuring(ctx, start, end)
	if err != nil {
		return nil, err
	}
	in.Phase = phase

	goals, err := ListLiftGoals(ctx)
	if err != nil {
		return nil, err
	}
	exerciseIDs := make([]uint, len(goals))
	for i, g := range goals {
		exerciseIDs[i] = g.ExerciseID
		in.Goals = append(in.Goals, engine.Goal{ID: g.ID, ExerciseID: g.ExerciseID, ExerciseName: g.ExerciseName,
			WeightLbs: g.WeightLbs, Reps: g.Reps, SetOn: models.DayOf(g.CreatedAt.In(settings.Location()))})
	}

	if in.Habits, err = habitsInForce(ctx, ref); err != nil {
		return nil, err
	}
	note, err := GetWeekNote(ctx, start)
	if err != nil {
		return nil, err
	}
	if note != nil {
		in.DietRating = note.DietRating
	}
	if in.Facts, err = weekFacts.Load(ctx, ref.AddDays(1-FactsWeeks*7), ref, exerciseIDs); err != nil {
		return nil, err
	}
	return &WeekView{Start: start, End: end, Status: WeekLive, Summary: engine.Summarize(in)}, nil
}

// phaseDuring is the latest phase that overlaps [start, end].
func phaseDuring(ctx context.Context, start, end models.Day) (*models.Phase, error) {
	var rows []models.Phase
	err := database.From(ctx).Scopes(database.Owned(ctx)).
		Where("started_on <= ? AND (ended_on IS NULL OR ended_on >= ?)", end, start).
		Order("started_on DESC, id DESC").Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func habitsInForce(ctx context.Context, day models.Day) (*models.HabitTarget, error) {
	var rows []models.HabitTarget
	err := database.From(ctx).Scopes(database.Owned(ctx)).
		Where("effective_from <= ?", day).Order("effective_from DESC, id DESC").Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// markTaken drops the actions already applied for the week from its signals, so a signal whose
// fix only counts from today doesn't keep offering it, and notes what was done.
func markTaken(summary *engine.Summary, taken []models.Action) {
	if len(taken) == 0 {
		return
	}
	for i := range summary.Signals {
		sig := &summary.Signals[i]
		kept := sig.Actions[:0]
		for _, a := range sig.Actions {
			done := false
			for _, t := range taken {
				if t.Kind == a.Kind {
					sig.Evidence = append(sig.Evidence, "Done: "+t.Summary)
					done = true
					break
				}
			}
			if !done {
				kept = append(kept, a)
			}
		}
		sig.Actions = kept
	}
}
