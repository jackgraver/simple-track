package weight

import (
	"context"
	"errors"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const defaultListLimit = 365

// UpsertBodyWeight sets the current user's weight for date: one row per (user, date).
func UpsertBodyWeight(ctx context.Context, date clock.Day, weightLbs float64) (*BodyWeightLog, error) {
	if weightLbs <= 0 {
		return nil, apierr.Invalid("weight_lbs must be positive")
	}
	db := database.From(ctx)
	find := func() (*BodyWeightLog, error) {
		var row BodyWeightLog
		if err := db.Scopes(database.Owned(ctx)).Where("date = ?", date).First(&row).Error; err != nil {
			return nil, err
		}
		return &row, nil
	}
	update := func(row *BodyWeightLog) (*BodyWeightLog, error) {
		row.WeightLbs = weightLbs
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
	created := BodyWeightLog{Date: date, WeightLbs: weightLbs}
	if err := database.CreateInSavepoint(db, &created); err != nil {
		// Lost a race with a concurrent first weigh-in for the same day: update the winner's row.
		if row, ferr := find(); ferr == nil {
			return update(row)
		}
		return nil, err
	}
	return &created, nil
}

// ListBodyWeights returns the current user's logs, newest first.
func ListBodyWeights(ctx context.Context, limit int) ([]BodyWeightLog, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	var rows []BodyWeightLog
	err := database.From(ctx).Scopes(database.Owned(ctx)).Order("date DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

// ListBodyWeightsBetween returns the current user's logs from from to to, both included, newest first.
func ListBodyWeightsBetween(ctx context.Context, from, to clock.Day) ([]BodyWeightLog, error) {
	if to.Before(from) {
		return nil, apierr.Invalid("to must not be before from")
	}
	var rows []BodyWeightLog
	err := database.From(ctx).Scopes(database.Owned(ctx)).
		Where("date BETWEEN ? AND ?", from, to).Order("date DESC").Find(&rows).Error
	return rows, err
}

// FirstBodyWeightDay returns the day of the current user's oldest log, nil without logs.
func FirstBodyWeightDay(ctx context.Context) (*clock.Day, error) {
	var rows []BodyWeightLog
	err := database.From(ctx).Scopes(database.Owned(ctx)).Select("date").Order("date").Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0].Date, nil
}

// DeleteBodyWeight returns gorm.ErrRecordNotFound when date has no log. It is a hard delete: a
// soft-deleted row would still hold the unique (user_id, date) and block logging that day again.
func DeleteBodyWeight(ctx context.Context, date clock.Day) error {
	res := database.From(ctx).Unscoped().Scopes(database.Owned(ctx)).Where("date = ?", date).Delete(&BodyWeightLog{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
