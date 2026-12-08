package service

import (
	"context"
	"strings"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/tracking/common"
	"be-simpletracker/internal/database"
)

type WeekNoteInput struct {
	DietRating *int   `json:"diet_rating"`
	Note       string `json:"note"`
}

// GetWeekNote returns the note for the week starting on start, or nil.
func GetWeekNote(ctx context.Context, start models.Day) (*models.WeekNote, error) {
	var rows []models.WeekNote
	err := database.From(ctx).Scopes(database.Owned(ctx)).Where("week_start = ?", start).Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// ListWeekNotes returns notes for weeks starting in [from, to], newest first.
func ListWeekNotes(ctx context.Context, from, to models.Day) ([]models.WeekNote, error) {
	var rows []models.WeekNote
	err := database.From(ctx).Scopes(database.Owned(ctx)).
		Where("week_start BETWEEN ? AND ?", from, to).Order("week_start DESC").Find(&rows).Error
	return rows, err
}

// SaveWeekNote sets the note for the week starting on start, which must be a week start under the
// user's current settings.
func SaveWeekNote(ctx context.Context, start models.Day, in WeekNoteInput) (*models.WeekNote, error) {
	if in.DietRating != nil && (*in.DietRating < 1 || *in.DietRating > 5) {
		return nil, common.Invalid("diet_rating must be 1 to 5")
	}
	settings, err := GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	if settings.WeekStart(start) != start {
		return nil, common.Invalid("week_start " + start.String() + " is not the first day of a week")
	}
	if start.After(settings.Today()) {
		return nil, common.Invalid("that week hasn't started yet")
	}
	if weekStatus(settings, start) == WeekClosed {
		return nil, conflict("week is closed")
	}
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return nil, database.ErrNoIdentity
	}
	now := clock.Now()
	err = database.From(ctx).Exec(`INSERT INTO week_notes (user_id, created_at, updated_at, week_start, diet_rating, note)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, week_start) DO UPDATE SET updated_at = EXCLUDED.updated_at,
			diet_rating = EXCLUDED.diet_rating, note = EXCLUDED.note`,
		id.UserID, now, now, start, in.DietRating, strings.TrimSpace(in.Note)).Error
	if err != nil {
		return nil, err
	}
	return GetWeekNote(ctx, start)
}
