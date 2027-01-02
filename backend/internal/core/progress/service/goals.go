package service

import (
	"context"
	"math"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LiftGoalView is a goal with its exercise's name, load type and the caller's base weight (nil
// means the load type's default), so a plate-loaded goal can be set by its plates.
type LiftGoalView struct {
	models.LiftGoal
	ExerciseName string   `json:"exercise_name"`
	LoadType     string   `json:"load_type"`
	BaseWeight   *float64 `json:"base_weight"`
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
	infos, err := exerciseInfos(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := make([]LiftGoalView, len(rows))
	for i, r := range rows {
		out[i] = goalView(r, infos)
	}
	return out, nil
}

type namedGoal struct {
	models.LiftGoal
	ExerciseName string
}

// namedGoals is ListLiftGoals in one query, without what only the goal editor needs.
func namedGoals(ctx context.Context) ([]namedGoal, error) {
	var rows []namedGoal
	err := database.From(ctx).Model(&models.LiftGoal{}).Scopes(database.Owned(ctx)).
		Select("lift_goals.*, COALESCE(exercises.name, '') AS exercise_name").
		Joins("LEFT JOIN exercises ON exercises.id = lift_goals.exercise_id").
		Order("lift_goals.position, lift_goals.id").Scan(&rows).Error
	return rows, err
}

type exerciseInfo struct {
	Name       string
	LoadType   string
	BaseWeight *float64
}

func exerciseInfos(ctx context.Context, goals []models.LiftGoal) (map[uint]exerciseInfo, error) {
	ids := make([]uint, 0, len(goals))
	for _, g := range goals {
		ids = append(ids, g.ExerciseID)
	}
	out := map[uint]exerciseInfo{}
	if len(ids) == 0 {
		return out, nil
	}
	var exercises []struct {
		ID       uint
		Name     string
		LoadType string
	}
	if err := database.From(ctx).Table("exercises").Select("id, name, load_type").Where("id IN ?", ids).Scan(&exercises).Error; err != nil {
		return nil, err
	}
	var settings []struct {
		ExerciseID uint
		BaseWeight *float64
	}
	if err := database.From(ctx).Table("exercise_settings").Scopes(database.Owned(ctx)).
		Select("exercise_id, base_weight").Where("exercise_id IN ?", ids).Scan(&settings).Error; err != nil {
		return nil, err
	}
	base := make(map[uint]*float64, len(settings))
	for _, s := range settings {
		base[s.ExerciseID] = s.BaseWeight
	}
	for _, e := range exercises {
		out[e.ID] = exerciseInfo{Name: e.Name, LoadType: e.LoadType, BaseWeight: base[e.ID]}
	}
	return out, nil
}

func goalView(g models.LiftGoal, infos map[uint]exerciseInfo) LiftGoalView {
	info := infos[g.ExerciseID]
	return LiftGoalView{LiftGoal: g, ExerciseName: info.Name, LoadType: info.LoadType, BaseWeight: info.BaseWeight}
}

func view(ctx context.Context, g models.LiftGoal) (*LiftGoalView, error) {
	infos, err := exerciseInfos(ctx, []models.LiftGoal{g})
	if err != nil {
		return nil, err
	}
	v := goalView(g, infos)
	return &v, nil
}

func CreateLiftGoal(ctx context.Context, in LiftGoalInput) (*LiftGoalView, error) {
	if in.ExerciseID == nil || in.WeightLbs == nil || in.Reps == nil {
		return nil, apierr.Invalid("exercise_id, weight_lbs and reps are required")
	}
	db := database.From(ctx)
	var exists int64
	if err := db.Table("exercises").Where("id = ? AND deleted_at IS NULL", *in.ExerciseID).Count(&exists).Error; err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, apierr.Invalid("unknown exercise")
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
		if database.IsUniqueViolation(err) {
			return nil, conflict("there is already a goal for this exercise")
		}
		return nil, err
	}
	return view(ctx, row)
}

func UpdateLiftGoal(ctx context.Context, id uint, in LiftGoalInput) (*LiftGoalView, error) {
	if in.ExerciseID != nil {
		return nil, apierr.Invalid("a goal's exercise can't change; delete it and add a new one")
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

// ReorderLiftGoals puts the caller's goals in the given order, first = top. ids must be every one
// of the caller's goals, once.
func ReorderLiftGoals(ctx context.Context, ids []uint) error {
	db := database.From(ctx)
	var rows []models.LiftGoal
	if err := db.Scopes(database.Owned(ctx)).Select("id", "position").Find(&rows).Error; err != nil {
		return err
	}
	current := make(map[uint]int, len(rows))
	for _, r := range rows {
		current[r.ID] = r.Position
	}
	seen := make(map[uint]bool, len(ids))
	for _, id := range ids {
		if _, ok := current[id]; !ok || seen[id] {
			return apierr.Invalid("ids must list each of your goals once")
		}
		seen[id] = true
	}
	if len(ids) != len(rows) {
		return apierr.Invalid("ids must list each of your goals once")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for position, id := range ids {
			if current[id] == position {
				continue
			}
			if err := tx.Model(&models.LiftGoal{}).Scopes(database.Owned(ctx)).Where("id = ?", id).
				UpdateColumn("position", position).Error; err != nil {
				return err
			}
		}
		return nil
	})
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
		return apierr.Invalid("weight_lbs must be between 0 and 2000")
	}
	if g.Reps < 1 || g.Reps > 12 {
		return apierr.Invalid("reps must be between 1 and 12")
	}
	if g.Position < 0 {
		return apierr.Invalid("position can't be negative")
	}
	return nil
}
