package workoutrepo

import (
	"time"

	"context"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"be-simpletracker/internal/core/workout/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func FindWorkoutPlanByID(ctx context.Context, planID uint) (models.WorkoutPlan, error) {
	var plan models.WorkoutPlan
	err := database.From(ctx).Scopes(database.Owned(ctx)).First(&plan, planID).Error
	return plan, err
}

func LoadPlanWithOrderedExercises(ctx context.Context, planID uint) (*models.WorkoutPlan, error) {
	plan, err := FindWorkoutPlanByID(ctx, planID)
	if err != nil {
		return nil, err
	}
	plans := []models.WorkoutPlan{plan}
	if err := completePlans(ctx, plans); err != nil {
		return nil, err
	}
	return &plans[0], nil
}

// completePlans loads everything the API shows of the plans, in a fixed number of queries.
func completePlans(ctx context.Context, plans []models.WorkoutPlan) error {
	if err := attachPlanContents(ctx, plans); err != nil {
		return err
	}
	return attachAssignedDays(ctx, plans)
}

func attachAssignedDays(ctx context.Context, plans []models.WorkoutPlan) error {
	if len(plans) == 0 {
		return nil
	}
	index := make(map[uint]int, len(plans))
	ids := make([]uint, len(plans))
	for i := range plans {
		index[plans[i].ID], ids[i] = i, plans[i].ID
		plans[i].AssignedDays = []int{}
		plans[i].AssignedAt = map[int]time.Time{}
	}
	var rows []models.WorkoutPlanDay
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_plan_id IN ?", ids).Order("day_of_week ASC").Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		plan := &plans[index[row.WorkoutPlanID]]
		plan.AssignedDays = append(plan.AssignedDays, row.DayOfWeek)
		if !row.CreatedAt.IsZero() {
			plan.AssignedAt[row.DayOfWeek] = row.CreatedAt
		}
	}
	for i := range plans {
		plan := &plans[i]
		if len(plan.AssignedDays) > 0 {
			day := plan.AssignedDays[0]
			plan.DayOfWeek = &day
		} else if plan.DayOfWeek != nil {
			plan.AssignedDays = append(plan.AssignedDays, *plan.DayOfWeek)
		}
	}
	return nil
}

func FindAllWorkoutPlans(ctx context.Context) ([]models.WorkoutPlan, error) {
	var workoutPlans []models.WorkoutPlan
	err := database.From(ctx).Scopes(database.Owned(ctx)).Find(&workoutPlans).Error
	if err != nil {
		return []models.WorkoutPlan{}, err
	}
	return workoutPlans, completePlans(ctx, workoutPlans)
}

// FindAllWorkoutPrograms lists the caller's programs. A new account has none: the plans page shows
// its "No programs yet" state and the first program created becomes the active one.
func FindAllWorkoutPrograms(ctx context.Context) ([]models.WorkoutProgram, error) {
	var programs []models.WorkoutProgram
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Order("id ASC").Find(&programs).Error; err != nil {
		return nil, err
	}
	var plans []models.WorkoutPlan
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_program_id IS NOT NULL").Order("id ASC").Find(&plans).Error; err != nil {
		return nil, err
	}
	if err := completePlans(ctx, plans); err != nil {
		return nil, err
	}
	for i := range programs {
		programs[i].Plans = []models.WorkoutPlan{}
		for _, plan := range plans {
			if *plan.WorkoutProgramID == programs[i].ID {
				programs[i].Plans = append(programs[i].Plans, plan)
			}
		}
	}
	return programs, nil
}

func FindWorkoutPlansByProgram(ctx context.Context, programID uint) ([]models.WorkoutPlan, error) {
	var plans []models.WorkoutPlan
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_program_id = ?", programID).Order("id ASC").Find(&plans).Error; err != nil {
		return nil, err
	}
	return plans, completePlans(ctx, plans)
}

func CreateWorkoutProgram(ctx context.Context, program *models.WorkoutProgram) error {
	return database.From(ctx).Omit(clause.Associations).Create(program).Error
}

func CreateWorkoutPlan(ctx context.Context, plan *models.WorkoutPlan) error {
	return database.From(ctx).Omit(clause.Associations).Create(plan).Error
}

func FindWorkoutProgramByID(ctx context.Context, id uint) (models.WorkoutProgram, error) {
	var program models.WorkoutProgram
	return program, database.From(ctx).Scopes(database.Owned(ctx)).First(&program, id).Error
}

// FindActiveWorkoutProgram returns the active program. Older data can have several flagged active
// (the baseline "Default" program plus one created later): prefer the first one that has plans, the
// same rule the frontend's week strip uses, so a day created here gets the
// plan the UI shows for it.
func FindActiveWorkoutProgram(ctx context.Context) (models.WorkoutProgram, error) {
	var program models.WorkoutProgram
	err := database.From(ctx).Scopes(database.Owned(ctx)).Where("is_active = ?", true).
		Where("EXISTS (SELECT 1 FROM workout_plans wp WHERE wp.workout_program_id = workout_programs.id AND wp.user_id = workout_programs.user_id AND wp.deleted_at IS NULL)").
		Order("id ASC").First(&program).Error
	if err == gorm.ErrRecordNotFound {
		err = database.From(ctx).Scopes(database.Owned(ctx)).Where("is_active = ?", true).Order("id ASC").First(&program).Error
	}
	return program, err
}

func UpdateWorkoutProgramName(ctx context.Context, id uint, name string) error {
	return database.Affected(database.From(ctx).Scopes(database.Owned(ctx)).Model(&models.WorkoutProgram{}).Where("id = ?", id).Update("name", name))
}

func ActivateWorkoutProgram(ctx context.Context, id uint) error {
	return database.From(ctx).Scopes(database.Owned(ctx)).Transaction(func(tx *gorm.DB) error {
		own := database.Owned(ctx)
		if err := database.Affected(tx.Model(&models.WorkoutProgram{}).Scopes(own).Where("id = ?", id).Update("is_active", true)); err != nil {
			return err
		}
		return tx.Model(&models.WorkoutProgram{}).Scopes(own).Where("id != ?", id).Update("is_active", false).Error
	})
}

// SoftDeleteWorkoutProgram hides an inactive program and its routines. Past logs keep their plan ids.
func SoftDeleteWorkoutProgram(ctx context.Context, id uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		own := database.Owned(ctx)
		res := tx.Scopes(own).Where("is_active = ?", false).Delete(&models.WorkoutProgram{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			if err := tx.Scopes(own).First(&models.WorkoutProgram{}, id).Error; err != nil {
				return err
			}
			return ErrProgramActive
		}
		return tx.Scopes(own).Where("workout_program_id = ?", id).Delete(&models.WorkoutPlan{}).Error
	})
}

func WorkoutPlanExists(ctx context.Context, planID uint) (bool, error) {
	var n int64
	err := database.From(ctx).Scopes(database.Owned(ctx)).WithContext(ctx).Model(&models.WorkoutPlan{}).Where("id = ?", planID).Count(&n).Error
	return n > 0, err
}

func AssignWorkoutPlanToProgram(ctx context.Context, planID uint, programID uint) error {
	return database.Affected(database.From(ctx).Scopes(database.Owned(ctx)).Model(&models.WorkoutPlan{}).Where("id = ?", planID).Update("workout_program_id", programID))
}

func AssignWorkoutPlanToDay(ctx context.Context, planID uint, dayOfWeek int) error {
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Omit(clause.Associations).Where("workout_plan_id = ? AND day_of_week = ?", planID, dayOfWeek).
		FirstOrCreate(&models.WorkoutPlanDay{WorkoutPlanID: planID, DayOfWeek: dayOfWeek}).Error; err != nil {
		return err
	}
	return refreshLegacyDay(ctx, planID)
}

func ClearWorkoutPlanDay(ctx context.Context, planID uint) error {
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_plan_id = ?", planID).Delete(&models.WorkoutPlanDay{}).Error; err != nil {
		return err
	}
	return refreshLegacyDay(ctx, planID)
}

func ClearWorkoutPlanDayOfWeek(ctx context.Context, planID uint, dayOfWeek int) error {
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_plan_id = ? AND day_of_week = ?", planID, dayOfWeek).
		Delete(&models.WorkoutPlanDay{}).Error; err != nil {
		return err
	}
	return refreshLegacyDay(ctx, planID)
}

func refreshLegacyDay(ctx context.Context, planID uint) error {
	var row models.WorkoutPlanDay
	err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_plan_id = ?", planID).Order("day_of_week ASC").First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return database.From(ctx).Scopes(database.Owned(ctx)).Model(&models.WorkoutPlan{}).Where("id = ?", planID).Update("day_of_week", nil).Error
	}
	if err != nil {
		return err
	}
	return database.From(ctx).Scopes(database.Owned(ctx)).Model(&models.WorkoutPlan{}).Where("id = ?", planID).Update("day_of_week", row.DayOfWeek).Error
}

// AddExerciseToPlan appends an exercise to the plan's first lifts block, adding one at the end
// when the plan has none.
func AddExerciseToPlan(ctx context.Context, planID uint, exerciseID uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPlan(ctx, tx, planID); err != nil {
			return err
		}
		blockID, err := firstOrNewLiftsBlock(ctx, tx, planID)
		if err != nil {
			return err
		}
		var count int64
		if err := tx.Scopes(database.Owned(ctx)).Model(&models.WorkoutPlanExercise{}).Where("block_id = ?", blockID).Count(&count).Error; err != nil {
			return err
		}
		return insertPlanExercise(ctx, tx, planID, blockID, exerciseID, int(count), models.EverySession)
	})
}

func RemoveExerciseFromPlan(ctx context.Context, planID uint, exerciseID uint) error {
	var row models.WorkoutPlanExercise
	err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_plan_id = ? AND exercise_id = ?", planID, exerciseID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return ErrNotInPlan
	}
	if err != nil {
		return err
	}
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_plan_id = ? AND exercise_id = ?", planID, exerciseID).Delete(&models.WorkoutPlanExercise{}).Error; err != nil {
		return err
	}
	return renumberBlockExercises(ctx, database.From(ctx), planID, row.BlockID)
}

func ReorderPlanExercises(ctx context.Context, planID uint, exerciseIDs []uint) error {
	var existing []models.WorkoutPlanExercise
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("workout_plan_id = ?", planID).Find(&existing).Error; err != nil {
		return err
	}
	if len(exerciseIDs) != len(existing) {
		return apierr.Invalidf("exercise list must include all plan exercises")
	}
	existingSet := make(map[uint]struct{}, len(existing))
	for _, e := range existing {
		existingSet[e.ExerciseID] = struct{}{}
	}
	for _, id := range exerciseIDs {
		if _, ok := existingSet[id]; !ok {
			return apierr.Invalidf("invalid exercise id for plan")
		}
		delete(existingSet, id)
	}
	if len(existingSet) != 0 {
		return apierr.Invalidf("exercise list must include all plan exercises")
	}
	return database.From(ctx).Scopes(database.Owned(ctx)).Transaction(func(tx *gorm.DB) error {
		for i, eid := range exerciseIDs {
			if err := tx.Model(&models.WorkoutPlanExercise{}).Scopes(database.Owned(ctx)).
				Where("workout_plan_id = ? AND exercise_id = ?", planID, eid).
				Update("display_order", i).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func UpdateWorkoutPlanName(ctx context.Context, id uint, name string) error {
	res := database.From(ctx).Scopes(database.Owned(ctx)).Model(&models.WorkoutPlan{}).Where("id = ?", id).Update("name", name)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func UpdateWorkoutPlanSchedule(ctx context.Context, id uint, kind models.ScheduleKind, every int, anchor *clock.Day) error {
	res := database.From(ctx).Scopes(database.Owned(ctx)).Model(&models.WorkoutPlan{}).Where("id = ?", id).
		Updates(map[string]any{"schedule_kind": kind, "schedule_every": every, "schedule_anchor": anchor})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// SoftDeleteWorkoutPlan hides a routine but keeps its exercises and day rows, so
// RestoreWorkoutPlan can bring it back unchanged. Past logs keep their plan id.
func SoftDeleteWorkoutPlan(ctx context.Context, id uint) error {
	res := database.From(ctx).Scopes(database.Owned(ctx)).Delete(&models.WorkoutPlan{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// RestoreWorkoutPlan can't bring back a routine whose program is deleted: it would be listed with
// no program to show it in.
func RestoreWorkoutPlan(ctx context.Context, id uint) error {
	res := database.From(ctx).Unscoped().Model(&models.WorkoutPlan{}).Scopes(database.Owned(ctx)).
		Where("id = ? AND deleted_at IS NOT NULL", id).
		Where("NOT EXISTS (SELECT 1 FROM workout_programs p WHERE p.id = workout_plans.workout_program_id AND p.user_id = workout_plans.user_id AND p.deleted_at IS NOT NULL)").
		Update("deleted_at", nil)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// RefreshLegacyDay re-syncs workout_plans.day_of_week with the plan's day rows.
func RefreshLegacyDay(ctx context.Context, planID uint) error { return refreshLegacyDay(ctx, planID) }
