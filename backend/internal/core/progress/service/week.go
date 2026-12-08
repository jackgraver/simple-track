package service

import (
	"context"

	"be-simpletracker/internal/core/progress/engine"
	"be-simpletracker/internal/core/progress/facts"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/tracking/common"
	"be-simpletracker/internal/database"
)

const (
	// FactsWeeks is how many weeks of daily facts a week's summary is computed from.
	FactsWeeks = 12

	WeekLive = "live"
)

var weekFacts facts.Source = facts.NewRawSource()

// WeekView is a gym week and its summary. Status is WeekLive until week snapshots exist.
type WeekView struct {
	Start   models.Day     `json:"start"`
	End     models.Day     `json:"end"`
	Status  string         `json:"status"`
	Summary engine.Summary `json:"summary"`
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
	return liveWeek(ctx, first, today)
}

func liveWeek(ctx context.Context, start, today models.Day) (*WeekView, error) {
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
		in.Goals = append(in.Goals, engine.Goal{ID: g.ID, ExerciseID: g.ExerciseID, ExerciseName: g.ExerciseName, WeightLbs: g.WeightLbs, Reps: g.Reps})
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
