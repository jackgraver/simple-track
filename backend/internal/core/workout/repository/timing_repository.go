package workoutrepo

import (
	"be-simpletracker/internal/database"
	"context"
	"strings"
	"time"
)

// SetCreatedAt is when the set was saved, which the logging UI does as soon as it's finished.
type TimedSetRow struct {
	WorkoutLogID     uint      `gorm:"column:workout_log_id"`
	LogDate          time.Time `gorm:"column:log_date"`
	LoggedExerciseID uint      `gorm:"column:logged_exercise_id"`
	ExerciseID       uint      `gorm:"column:exercise_id"`
	ExerciseName     string    `gorm:"column:exercise_name"`
	SetCreatedAt     time.Time `gorm:"column:set_created_at"`
}

type TimedSetsFilter struct {
	Start time.Time
	// Before, when set, leaves out logs dated on or after it.
	Before *time.Time
	// PlanIDs, when set, keeps only logs on one of these routines.
	PlanIDs []uint
}

// Ordered by workout, then set time.
func TimedSets(ctx context.Context, f TimedSetsFilter) ([]TimedSetRow, error) {
	uid, err := callerID(ctx)
	if err != nil {
		return nil, err
	}
	var q strings.Builder
	q.WriteString(`
		SELECT
			workout_logs.id AS workout_log_id,
			workout_logs.date AS log_date,
			logged_exercises.id AS logged_exercise_id,
			exercises.id AS exercise_id,
			exercises.name AS exercise_name,
			logged_sets.created_at AS set_created_at
		FROM logged_sets
		JOIN logged_exercises ON logged_exercises.id = logged_sets.logged_exercise_id AND logged_exercises.user_id = ?
		JOIN workout_logs ON workout_logs.id = logged_exercises.workout_log_id AND workout_logs.user_id = ?
		JOIN exercises ON exercises.id = logged_exercises.exercise_id
		WHERE logged_sets.user_id = ? AND workout_logs.date >= ?
			AND logged_sets.created_at IS NOT NULL
			AND logged_sets.deleted_at IS NULL
			AND logged_exercises.deleted_at IS NULL
			AND workout_logs.deleted_at IS NULL`)
	args := []any{uid, uid, uid, f.Start}
	args = f.where(&q, uid, args)
	q.WriteString(`
		ORDER BY workout_logs.id ASC, logged_sets.created_at ASC, logged_sets.id ASC`)
	var rows []TimedSetRow
	err = database.From(ctx).WithContext(ctx).Raw(q.String(), args...).Scan(&rows).Error
	return rows, err
}

func (f TimedSetsFilter) where(q *strings.Builder, uid uint, args []any) []any {
	if f.Before != nil {
		q.WriteString(` AND workout_logs.date < ?`)
		args = append(args, *f.Before)
	}
	if len(f.PlanIDs) > 0 {
		q.WriteString(`
			AND (EXISTS (SELECT 1 FROM workout_log_plans lp
					WHERE lp.workout_log_id = workout_logs.id AND lp.user_id = ? AND lp.workout_plan_id IN ?)
				OR (workout_logs.workout_plan_id IN ? AND NOT EXISTS (SELECT 1 FROM workout_log_plans lp
					WHERE lp.workout_log_id = workout_logs.id AND lp.user_id = ?)))`)
		args = append(args, uid, f.PlanIDs, f.PlanIDs, uid)
	}
	return args
}

type TimedCardioRow struct {
	WorkoutLogID uint      `gorm:"column:workout_log_id"`
	LogDate      time.Time `gorm:"column:log_date"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

// Cardio with minutes logged, for workouts that end (or start) with it.
func TimedCardio(ctx context.Context, f TimedSetsFilter) ([]TimedCardioRow, error) {
	uid, err := callerID(ctx)
	if err != nil {
		return nil, err
	}
	var q strings.Builder
	q.WriteString(`
		SELECT workout_logs.id AS workout_log_id, workout_logs.date AS log_date, cardios.created_at AS created_at
		FROM cardios
		JOIN workout_logs ON workout_logs.id = cardios.workout_log_id AND workout_logs.user_id = ?
		WHERE cardios.user_id = ? AND workout_logs.date >= ? AND cardios.minutes > 0
			AND cardios.deleted_at IS NULL AND workout_logs.deleted_at IS NULL`)
	args := f.where(&q, uid, []any{uid, uid, f.Start})
	var rows []TimedCardioRow
	err = database.From(ctx).WithContext(ctx).Raw(q.String(), args...).Scan(&rows).Error
	return rows, err
}
