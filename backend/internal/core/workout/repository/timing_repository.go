package workoutrepo

import (
	"context"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

type TimedSetRow struct {
	WorkoutLogID     uint      `gorm:"column:workout_log_id"`
	LogDate          clock.Day `gorm:"column:log_date"`
	LoggedExerciseID uint      `gorm:"column:logged_exercise_id"`
	ExerciseID       uint      `gorm:"column:exercise_id"`
	ExerciseName     string    `gorm:"column:exercise_name"`
	SetCreatedAt     time.Time `gorm:"column:set_created_at"`
}

type TimedSetsFilter struct {
	Start   clock.Day
	Before  *clock.Day
	PlanIDs []uint
}

func TimedSets(ctx context.Context, f TimedSetsFilter) ([]TimedSetRow, error) {
	uid, err := callerID(ctx)
	if err != nil {
		return nil, err
	}
	q := database.From(ctx).WithContext(ctx).
		Table("logged_sets").
		Select(`workout_logs.id AS workout_log_id, workout_logs.date AS log_date,
			logged_exercises.id AS logged_exercise_id, exercises.id AS exercise_id,
			exercises.name AS exercise_name, logged_sets.created_at AS set_created_at`).
		Joins("JOIN logged_exercises ON logged_exercises.id = logged_sets.logged_exercise_id AND logged_exercises.user_id = ? AND logged_exercises.deleted_at IS NULL", uid).
		Joins("JOIN workout_logs ON workout_logs.id = logged_exercises.workout_log_id AND workout_logs.user_id = ? AND workout_logs.deleted_at IS NULL", uid).
		Joins("JOIN exercises ON exercises.id = logged_exercises.exercise_id").
		Where("logged_sets.user_id = ? AND logged_sets.created_at IS NOT NULL AND logged_sets.deleted_at IS NULL", uid)
	var rows []TimedSetRow
	err = f.scope(q, uid).
		Order("workout_logs.id ASC, logged_sets.created_at ASC, logged_sets.id ASC").
		Find(&rows).Error
	return rows, err
}

func (f TimedSetsFilter) scope(q *gorm.DB, uid uint) *gorm.DB {
	q = q.Where("workout_logs.date >= ?", f.Start)
	if f.Before != nil {
		q = q.Where("workout_logs.date < ?", *f.Before)
	}
	if len(f.PlanIDs) > 0 {
		q = q.Where(`(EXISTS (SELECT 1 FROM workout_log_plans lp
				WHERE lp.workout_log_id = workout_logs.id AND lp.user_id = ? AND lp.workout_plan_id IN ?)
			OR (workout_logs.workout_plan_id IN ? AND NOT EXISTS (SELECT 1 FROM workout_log_plans lp
				WHERE lp.workout_log_id = workout_logs.id AND lp.user_id = ?)))`, uid, f.PlanIDs, f.PlanIDs, uid)
	}
	return q
}

type TimedCardioRow struct {
	WorkoutLogID uint      `gorm:"column:workout_log_id"`
	LogDate      clock.Day `gorm:"column:log_date"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func TimedCardio(ctx context.Context, f TimedSetsFilter) ([]TimedCardioRow, error) {
	uid, err := callerID(ctx)
	if err != nil {
		return nil, err
	}
	q := database.From(ctx).WithContext(ctx).
		Table("cardios").
		Select("workout_logs.id AS workout_log_id, workout_logs.date AS log_date, cardios.created_at AS created_at").
		Joins("JOIN workout_logs ON workout_logs.id = cardios.workout_log_id AND workout_logs.user_id = ? AND workout_logs.deleted_at IS NULL", uid).
		Where("cardios.user_id = ? AND cardios.minutes > 0 AND cardios.deleted_at IS NULL", uid)
	var rows []TimedCardioRow
	err = f.scope(q, uid).Find(&rows).Error
	return rows, err
}
