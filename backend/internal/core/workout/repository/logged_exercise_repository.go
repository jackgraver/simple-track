package workoutrepo

import (
	"context"
	"errors"
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"be-simpletracker/internal/core/workout/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrLoggedExerciseExists is returned by CreateLoggedExercise when the workout log already has a
// live row for that exercise. The exercise's ID is set to the existing row.
var ErrLoggedExerciseExists = apierr.New(http.StatusConflict, "Exercise already in this block")

// liveLoggedExerciseConflict targets idx_logged_exercises_block_exercise (partial, live rows only).
func liveLoggedExerciseConflict() clause.OnConflict {
	return clause.OnConflict{
		Columns:     []clause.Column{{Name: "log_block_id"}, {Name: "exercise_id"}},
		TargetWhere: clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "deleted_at IS NULL"}}},
		DoNothing:   true,
	}
}

// upsertLoggedExercise returns the live logged_exercise for (log block, exercise), inserting it if
// missing. Safe under concurrency: the unique index decides which insert wins and the loser reads
// the winner's row. When the winner's row is deleted between the insert and the read (a racing
// DeleteSet of its last set), the insert runs again.
func upsertLoggedExercise(ctx context.Context, tx *gorm.DB, workoutLogID, blockID, exerciseID uint, notes string) (uint, bool, error) {
	for attempt := 0; attempt < 5; attempt++ {
		le := models.LoggedExercise{WorkoutLogID: workoutLogID, LogBlockID: &blockID, ExerciseID: exerciseID, Notes: notes}
		res := tx.Omit(clause.Associations).Clauses(liveLoggedExerciseConflict()).Create(&le)
		if res.Error != nil {
			return 0, false, res.Error
		}
		if res.RowsAffected == 1 && le.ID != 0 {
			return le.ID, true, nil
		}
		var existing []uint
		if err := tx.Model(&models.LoggedExercise{}).Scopes(database.Owned(ctx)).
			Where("log_block_id = ? AND exercise_id = ?", blockID, exerciseID).
			Limit(1).Pluck("id", &existing).Error; err != nil {
			return 0, false, err
		}
		if len(existing) == 1 {
			return existing[0], false, nil
		}
	}
	return 0, false, errors.New("logged exercise kept disappearing while upserting it")
}

// requireOwnLogAndExercise is the up-front check for requests that name a workout log and an
// exercise: the log must be the caller's (404 otherwise, the same as a missing one) and the
// exercise must exist in the catalog. The composite FK would refuse another user's log anyway,
// but with a database error instead of a 404.
func requireOwnLogAndExercise(ctx context.Context, tx *gorm.DB, workoutLogID, exerciseID uint) error {
	if err := tx.Model(&models.WorkoutLog{}).Scopes(database.Owned(ctx)).Select("id").First(&models.WorkoutLog{}, workoutLogID).Error; err != nil {
		return err
	}
	// Unscoped: an exercise deleted from the catalog still takes logs for old sessions.
	return tx.Unscoped().Model(&models.Exercise{}).Select("id").First(&models.Exercise{}, exerciseID).Error
}

// CreateLoggedExercise inserts a logged exercise and its sets in exercise.LogBlockID (or the block
// liftsBlockFor picks). If that block already has a live row for the exercise, nothing is written
// and ErrLoggedExerciseExists is returned with exercise.ID set to the existing row.
func CreateLoggedExercise(ctx context.Context, exercise *models.LoggedExercise) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := requireOwnLogAndExercise(ctx, tx, exercise.WorkoutLogID, exercise.ExerciseID); err != nil {
			return err
		}
		blockID, err := liftsBlockFor(ctx, tx, exercise.WorkoutLogID, exercise.ExerciseID, exercise.LogBlockID)
		if err != nil {
			return err
		}
		exercise.LogBlockID = &blockID
		id, created, err := upsertLoggedExercise(ctx, tx, exercise.WorkoutLogID, blockID, exercise.ExerciseID, exercise.Notes)
		if err != nil {
			return err
		}
		exercise.ID = id
		if !created {
			return ErrLoggedExerciseExists
		}
		for i := range exercise.Sets {
			exercise.Sets[i].ID = 0
			exercise.Sets[i].LoggedExerciseID = id
			if err := tx.Omit(clause.Associations).Create(&exercise.Sets[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func UpdateLoggedExerciseWithSets(ctx context.Context, exercise models.LoggedExercise) error {
	own := database.Owned(ctx)
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := requireOwnLogAndExercise(ctx, tx, exercise.WorkoutLogID, exercise.ExerciseID); err != nil {
			return err
		}
		if err := database.Affected(tx.Model(&models.LoggedExercise{}).Scopes(own).
			Where("id = ?", exercise.ID).
			Updates(map[string]any{
				"workout_log_id": exercise.WorkoutLogID,
				"exercise_id":    exercise.ExerciseID,
				"notes":          exercise.Notes,
			})); err != nil {
			return err
		}

		incomingSetIDs := make(map[uint]struct{}, len(exercise.Sets))
		for i := range exercise.Sets {
			set := exercise.Sets[i]
			set.LoggedExerciseID = exercise.ID

			if set.ID > 0 {
				incomingSetIDs[set.ID] = struct{}{}
				if err := tx.Model(&models.LoggedSet{}).Scopes(own).
					Where("id = ? AND logged_exercise_id = ?", set.ID, exercise.ID).
					Updates(map[string]any{
						"reps":               set.Reps,
						"weight":             set.Weight,
						"weight_setup":       set.WeightSetup,
						"logged_exercise_id": exercise.ID,
					}).Error; err != nil {
					return err
				}
				continue
			}

			set.ID = 0
			if err := tx.Omit(clause.Associations).Create(&set).Error; err != nil {
				return err
			}
			incomingSetIDs[set.ID] = struct{}{}
		}

		var existingSetIDs []uint
		if err := tx.Model(&models.LoggedSet{}).Scopes(own).
			Where("logged_exercise_id = ?", exercise.ID).
			Pluck("id", &existingSetIDs).Error; err != nil {
			return err
		}

		setIDsToDelete := make([]uint, 0)
		for _, existingSetID := range existingSetIDs {
			if _, ok := incomingSetIDs[existingSetID]; !ok {
				setIDsToDelete = append(setIDsToDelete, existingSetID)
			}
		}

		if len(setIDsToDelete) > 0 {
			if err := tx.Unscoped().Scopes(own).
				Where("logged_exercise_id = ? AND id IN ?", exercise.ID, setIDsToDelete).
				Delete(&models.LoggedSet{}).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func RemoveLoggedExerciseForDay(ctx context.Context, day clock.Day, exerciseID uint) error {
	res := database.From(ctx).WithContext(ctx).Unscoped().Scopes(database.Owned(ctx)).
		Where(
			"exercise_id = ? AND workout_log_id IN (?)",
			exerciseID,
			database.From(ctx).Model(&models.WorkoutLog{}).Scopes(database.Owned(ctx)).Select("id").Where("date = ?", day),
		).
		Delete(&models.LoggedExercise{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// RemoveLoggedExerciseFromBlock deletes an exercise and its sets from one log block.
func RemoveLoggedExerciseFromBlock(ctx context.Context, blockID, exerciseID uint) error {
	own := database.Owned(ctx)
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var ids []uint
		if err := tx.Model(&models.LoggedExercise{}).Scopes(own).
			Where("log_block_id = ? AND exercise_id = ?", blockID, exerciseID).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Unscoped().Scopes(own).Where("logged_exercise_id IN ?", ids).Delete(&models.LoggedSet{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Scopes(own).Where("id IN ?", ids).Delete(&models.LoggedExercise{}).Error
	})
}

func LoadLoggedExercise(ctx context.Context, id uint) (models.LoggedExercise, error) {
	own := database.Owned(ctx)
	var exercise models.LoggedExercise
	err := database.From(ctx).Scopes(own).Preload("Exercise").
		Preload("Sets", func(db *gorm.DB) *gorm.DB { return setsInLoggedOrder(own(db)) }).
		Where("id = ?", id).First(&exercise).Error
	if err != nil {
		return models.LoggedExercise{}, err
	}
	if exercise.Exercise != nil {
		if err := DecorateExercises(ctx, exercise.Exercise); err != nil {
			return models.LoggedExercise{}, err
		}
	}
	if err := attachWorkoutLogDate(ctx, &exercise); err != nil {
		return models.LoggedExercise{}, err
	}
	return exercise, nil
}

func attachWorkoutLogDate(ctx context.Context, exerciseLog *models.LoggedExercise) error {
	if exerciseLog == nil || exerciseLog.ID == 0 {
		return nil
	}
	var workoutLog models.WorkoutLog
	err := database.From(ctx).Scopes(database.Owned(ctx)).Select("date").First(&workoutLog, exerciseLog.WorkoutLogID).Error
	if err != nil {
		return err
	}
	exerciseLog.LogDate = workoutLog.Date
	return nil
}

// ExerciseHistory holds logs from before a day, by exercise name.
type ExerciseHistory struct {
	Previous map[string]models.LoggedExercise
	// Best has the heaviest set, then the most reps.
	Best map[string]models.LoggedExercise
}

// LoadExerciseHistory finds the latest and the best log before day of every named exercise, in a
// fixed number of queries. An exercise without one is left out.
func LoadExerciseHistory(ctx context.Context, day clock.Day, exercises []string) (ExerciseHistory, error) {
	history := ExerciseHistory{Previous: map[string]models.LoggedExercise{}, Best: map[string]models.LoggedExercise{}}
	if len(exercises) == 0 {
		return history, nil
	}
	own := database.Owned(ctx)
	uid, err := callerID(ctx)
	if err != nil {
		return history, err
	}
	logsBefore := func() *gorm.DB {
		return database.From(ctx).WithContext(ctx).Model(&models.LoggedExercise{}).Scopes(own).
			Joins("JOIN workout_logs ON workout_logs.id = logged_exercises.workout_log_id AND workout_logs.user_id = ? AND workout_logs.deleted_at IS NULL", uid).
			Joins("JOIN exercises ON exercises.id = logged_exercises.exercise_id").
			Where("exercises.name IN ?", exercises).
			Where("workout_logs.date < ?", day)
	}
	previous, err := firstPerExercise(ctx, logsBefore(), "workout_logs.date DESC, logged_exercises.id DESC")
	if err != nil {
		return history, err
	}
	best, err := firstPerExercise(ctx, logsBefore().
		Joins("JOIN logged_sets ON logged_sets.logged_exercise_id = logged_exercises.id AND logged_sets.user_id = ? AND logged_sets.deleted_at IS NULL", uid).
		Where("exercises.deleted_at IS NULL"),
		"logged_sets.weight DESC, logged_sets.reps DESC, workout_logs.date DESC, logged_exercises.id DESC")
	if err != nil {
		return history, err
	}

	ids := make([]uint, 0, len(previous)+len(best))
	for _, l := range append(previous, best...) {
		ids = append(ids, l.ID)
	}
	if len(ids) == 0 {
		return history, nil
	}
	var logs []models.LoggedExercise
	err = database.From(ctx).WithContext(ctx).Scopes(own).
		Preload("Sets", func(db *gorm.DB) *gorm.DB { return setsInLoggedOrder(own(db)) }).
		Preload("Exercise").
		Find(&logs, ids).Error
	if err != nil {
		return history, err
	}
	byID := make(map[uint]models.LoggedExercise, len(logs))
	for _, l := range logs {
		byID[l.ID] = l
	}
	collect := func(into map[string]models.LoggedExercise, found []datedLog) {
		for _, f := range found {
			if l, ok := byID[f.ID]; ok {
				l.LogDate = f.Date
				into[f.Name] = l
			}
		}
	}
	collect(history.Previous, previous)
	collect(history.Best, best)
	return history, nil
}

type datedLog struct {
	ID   uint
	Name string
	Date clock.Day
}

func firstPerExercise(ctx context.Context, logs *gorm.DB, order string) ([]datedLog, error) {
	ranked := logs.Select("logged_exercises.id, exercises.name, workout_logs.date, ROW_NUMBER() OVER (PARTITION BY exercises.name ORDER BY " + order + ") AS place")
	var first []datedLog
	err := database.From(ctx).WithContext(ctx).Table("(?) AS ranked", ranked).Select("id, name, date").Where("place = 1").Scan(&first).Error
	return first, err
}

// setsInLoggedOrder preloads sets in the order they were logged. Progression reads the final set as
// where the next session starts, and Postgres returns unordered rows in heap order, which an edit can change.
func setsInLoggedOrder(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }

func callerID(ctx context.Context) (uint, error) {
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return 0, database.ErrNoIdentity
	}
	return id.Owner(), nil
}
