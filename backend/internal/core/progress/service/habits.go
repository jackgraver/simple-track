package service

import (
	"context"
	"errors"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type HabitTargetInput struct {
	EffectiveFrom        *clock.Day `json:"effective_from"`
	StepsPerDay          *int       `json:"steps_per_day"`
	CardioMinutesPerWeek *int       `json:"cardio_minutes_per_week"`
	SessionsPerWeek      *int       `json:"sessions_per_week"`
	Reason               string     `json:"reason"`
}

// ListHabitTargets returns every version, newest first.
func ListHabitTargets(ctx context.Context) ([]models.HabitTarget, error) {
	var rows []models.HabitTarget
	err := database.From(ctx).Scopes(database.Owned(ctx)).Order("effective_from DESC").Find(&rows).Error
	return rows, err
}

// SaveHabitTargets adds a version from effective_from (today when omitted). Saving twice on the
// same day replaces that day's version. Nil targets mean "no target", not "unchanged".
func SaveHabitTargets(ctx context.Context, in HabitTargetInput) (*models.HabitTarget, error) {
	for _, v := range []*int{in.StepsPerDay, in.CardioMinutesPerWeek} {
		if v != nil && (*v < 0 || *v > 100000) {
			return nil, apierr.Invalid("targets must be between 0 and 100000")
		}
	}
	if in.SessionsPerWeek != nil && (*in.SessionsPerWeek < 0 || *in.SessionsPerWeek > 14) {
		return nil, apierr.Invalid("sessions_per_week must be between 0 and 14")
	}
	from := in.EffectiveFrom
	if from == nil {
		settings, err := GetSettings(ctx)
		if err != nil {
			return nil, err
		}
		today := settings.Today()
		from = &today
	}
	db := database.From(ctx)
	find := func() (*models.HabitTarget, error) {
		var row models.HabitTarget
		if err := db.Scopes(database.Owned(ctx)).Where("effective_from = ?", *from).First(&row).Error; err != nil {
			return nil, err
		}
		return &row, nil
	}
	update := func(row *models.HabitTarget) (*models.HabitTarget, error) {
		row.StepsPerDay, row.CardioMinutesPerWeek, row.SessionsPerWeek = in.StepsPerDay, in.CardioMinutesPerWeek, in.SessionsPerWeek
		row.Reason = strings.TrimSpace(in.Reason)
		if err := db.Omit(clause.Associations).Save(row).Error; err != nil {
			return nil, err
		}
		return row, nil
	}
	row, err := find()
	switch {
	case err == nil:
		return update(row)
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, err
	}
	created := models.HabitTarget{EffectiveFrom: *from}
	created.StepsPerDay, created.CardioMinutesPerWeek, created.SessionsPerWeek = in.StepsPerDay, in.CardioMinutesPerWeek, in.SessionsPerWeek
	created.Reason = strings.TrimSpace(in.Reason)
	if err := database.CreateInSavepoint(db, &created); err != nil {
		if row, ferr := find(); ferr == nil {
			return update(row)
		}
		return nil, err
	}
	return &created, nil
}

func DeleteHabitTarget(ctx context.Context, id uint) error {
	return database.Affected(database.From(ctx).Scopes(database.Owned(ctx)).Delete(&models.HabitTarget{}, id))
}
