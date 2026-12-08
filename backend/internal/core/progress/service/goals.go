package service

import (
	"context"
	"math"
	"strings"

	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/tracking/common"
	"be-simpletracker/internal/database"

	"gorm.io/gorm/clause"
)

// LiftGoalView is a goal with its exercise's name.
type LiftGoalView struct {
	models.LiftGoal
	ExerciseName string `json:"exercise_name"`
}

type LiftGoalInput struct {
	ExerciseID *uint    `json:"exercise_id"`
	WeightLbs  *float64 `json:"weight_lbs"`
	Reps       *int     `json:"reps"`
	Position   *int     `json:"position"`
	Note       *string  `json:"note"`
}

func ListLiftGoals(ctx context.Context) ([]LiftGoalView, error) {
	var rows []models.LiftGoal
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Order("position, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	names, err := exerciseNames(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := make([]LiftGoalView, len(rows))
	for i, r := range rows {
		out[i] = LiftGoalView{LiftGoal: r, ExerciseName: names[r.ExerciseID]}
	}
	return out, nil
}

func exerciseNames(ctx context.Context, goals []models.LiftGoal) (map[uint]string, error) {
	ids := make([]uint, 0, len(goals))
	for _, g := range goals {
		ids = append(ids, g.ExerciseID)
	}
	names := map[uint]string{}
	if len(ids) == 0 {
		return names, nil
	}
	var rows []struct {
		ID   uint
		Name string
	}
	if err := database.From(ctx).Table("exercises").Select("id, name").Where("id IN ?", ids).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		names[r.ID] = r.Name
	}
	return names, nil
}

func view(ctx context.Context, g models.LiftGoal) (*LiftGoalView, error) {
	names, err := exerciseNames(ctx, []models.LiftGoal{g})
	if err != nil {
		return nil, err
	}
	return &LiftGoalView{LiftGoal: g, ExerciseName: names[g.ExerciseID]}, nil
}

func CreateLiftGoal(ctx context.Context, in LiftGoalInput) (*LiftGoalView, error) {
	if in.ExerciseID == nil || in.WeightLbs == nil || in.Reps == nil {
		return nil, common.Invalid("exercise_id, weight_lbs and reps are required")
	}
	db := database.From(ctx)
	var exists int64
	if err := db.Table("exercises").Where("id = ? AND deleted_at IS NULL", *in.ExerciseID).Count(&exists).Error; err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, common.Invalid("unknown exercise")
	}
	var maxPos *int
	if err := db.Model(&models.LiftGoal{}).Scopes(database.Owned(ctx)).Select("max(position)").Scan(&maxPos).Error; err != nil {
		return nil, err
	}
	row := models.LiftGoal{ExerciseID: *in.ExerciseID}
	if maxPos != nil {
		row.Position = *maxPos + 1
	}
	applyGoalInput(&row, in)
	if err := validateGoal(row); err != nil {
		return nil, err
	}
	if err := database.CreateInSavepoint(db, &row); err != nil {
		if isUniqueViolation(err) {
			return nil, conflict("there is already a goal for this exercise")
		}
		return nil, err
	}
	return view(ctx, row)
}

func UpdateLiftGoal(ctx context.Context, id uint, in LiftGoalInput) (*LiftGoalView, error) {
	if in.ExerciseID != nil {
		return nil, common.Invalid("a goal's exercise can't change; delete it and add a new one")
	}
	var row models.LiftGoal
	db := database.From(ctx)
	if err := db.Scopes(database.Owned(ctx)).First(&row, id).Error; err != nil {
		return nil, err
	}
	applyGoalInput(&row, in)
	if err := validateGoal(row); err != nil {
		return nil, err
	}
	if err := db.Omit(clause.Associations).Save(&row).Error; err != nil {
		return nil, err
	}
	return view(ctx, row)
}

func DeleteLiftGoal(ctx context.Context, id uint) error {
	return database.Affected(database.From(ctx).Scopes(database.Owned(ctx)).Delete(&models.LiftGoal{}, id))
}

func applyGoalInput(row *models.LiftGoal, in LiftGoalInput) {
	if in.WeightLbs != nil {
		row.WeightLbs = *in.WeightLbs
	}
	if in.Reps != nil {
		row.Reps = *in.Reps
	}
	if in.Position != nil {
		row.Position = *in.Position
	}
	if in.Note != nil {
		row.Note = strings.TrimSpace(*in.Note)
	}
}

func validateGoal(g models.LiftGoal) error {
	if g.WeightLbs <= 0 || math.IsNaN(g.WeightLbs) || g.WeightLbs > 2000 {
		return common.Invalid("weight_lbs must be between 0 and 2000")
	}
	if g.Reps < 1 || g.Reps > 12 {
		return common.Invalid("reps must be between 1 and 12")
	}
	if g.Position < 0 {
		return common.Invalid("position can't be negative")
	}
	return nil
}
