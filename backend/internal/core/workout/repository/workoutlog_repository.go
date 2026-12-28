package workoutrepo

import (
	"context"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"be-simpletracker/internal/core/workout/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func LoadByDate(ctx context.Context, date clock.Day) (models.WorkoutLog, error) {
	own := database.Owned(ctx)
	var workoutDay models.WorkoutLog
	err := database.From(ctx).WithContext(ctx).Scopes(own).
		Preload("Blocks", func(db *gorm.DB) *gorm.DB { return own(db).Order("position ASC, id ASC") }).
		Preload("Cardio", own).
		Preload("Cardios", func(db *gorm.DB) *gorm.DB { return own(db).Order("id ASC") }).
		Preload("Exercises", func(db *gorm.DB) *gorm.DB { return own(db).Order("id ASC") }).
		Preload("Exercises.Sets", func(db *gorm.DB) *gorm.DB { return setsInLoggedOrder(own(db)) }).
		Preload("Exercises.Exercise").
		Where("date = ?", date).
		First(&workoutDay).Error
	if err != nil {
		return models.WorkoutLog{}, err
	}
	if err := attachLogPlans(ctx, &workoutDay); err != nil {
		return models.WorkoutLog{}, err
	}
	var logged []*models.Exercise
	for i := range workoutDay.Exercises {
		if workoutDay.Exercises[i].Exercise != nil {
			logged = append(logged, workoutDay.Exercises[i].Exercise)
		}
	}
	if err := DecorateExercises(ctx, logged...); err != nil {
		return models.WorkoutLog{}, err
	}
	return workoutDay, nil
}

// CreateMinimalIfMissing inserts log unless the caller already has a live workout log for
// log.Date. The check-and-insert is serialized per user and date with a transaction-scoped
// advisory lock (database.XactLock puts the user in the key, so two users never wait on each
// other), and the count only sees the caller's rows. If a row already exists, log is left without
// an ID and nil is returned. idx_workout_logs_user_date (migration 0017) is the backstop.
func CreateMinimalIfMissing(ctx context.Context, log *models.WorkoutLog, planIDs []uint) error {
	return database.From(ctx).WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := database.XactLock(ctx, tx, "workout_logs.date", log.Date.String()); err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&models.WorkoutLog{}).Scopes(database.Owned(ctx)).Where("date = ?", log.Date).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		if err := tx.Omit(clause.Associations).Create(log).Error; err != nil {
			return err
		}
		if err := writeLogPlans(ctx, tx, log.ID, planIDs); err != nil {
			return err
		}
		for _, id := range planIDs {
			if err := appendPlanBlocks(ctx, tx, log.ID, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// Unscoped: a routine deleted after the session was logged still names and shapes that log.
func attachLogPlans(ctx context.Context, log *models.WorkoutLog) error {
	ids, err := LogPlanIDs(ctx, *log)
	if err != nil {
		return err
	}
	log.WorkoutPlans = make([]models.WorkoutPlan, 0, len(ids))
	log.WorkoutPlan = nil
	for _, id := range ids {
		var plan models.WorkoutPlan
		err := database.From(ctx).Unscoped().Scopes(database.Owned(ctx)).Where("id = ?", id).First(&plan).Error
		if err == gorm.ErrRecordNotFound {
			continue
		}
		if err != nil {
			return err
		}
		if plan.Exercises, err = LoadExercisesOrderedForPlan(ctx, plan.ID); err != nil {
			return err
		}
		if err := attachPlanBlocks(ctx, &plan); err != nil {
			return err
		}
		log.WorkoutPlans = append(log.WorkoutPlans, plan)
	}
	if len(log.WorkoutPlans) > 0 {
		first := log.WorkoutPlans[0]
		log.WorkoutPlan = &first
	}
	return nil
}

// LogsFrom lists the workout logs dated from or later, without what's in them.
func LogsFrom(ctx context.Context, from clock.Day) ([]models.WorkoutLog, error) {
	var logs []models.WorkoutLog
	err := database.From(ctx).Scopes(database.Owned(ctx)).Where("date >= ?", from).Order("date ASC").Find(&logs).Error
	return logs, err
}

func GetByDateRange(ctx context.Context, start, end clock.Day) ([]models.WorkoutLog, error) {
	own := database.Owned(ctx)
	var logs []models.WorkoutLog
	err := database.From(ctx).WithContext(ctx).Scopes(own).
		Preload("Blocks", func(db *gorm.DB) *gorm.DB { return own(db).Order("position ASC, id ASC") }).
		Preload("Cardio", own).
		Preload("Cardios", func(db *gorm.DB) *gorm.DB { return own(db).Order("id ASC") }).
		Preload("Exercises", func(db *gorm.DB) *gorm.DB { return own(db).Order("id ASC") }).
		Preload("Exercises.Sets", own).
		Preload("Exercises.Exercise").
		Where("date >= ? AND date <= ?", start, end).
		Order("date ASC").
		Find(&logs).Error
	return logs, err
}
