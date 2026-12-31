package workoutrepo

import (
	"context"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/userday"

	"be-simpletracker/internal/core/workout/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MaxBlocks is the sanity cap on blocks per plan and per workout log. Validation only: the UI
// never shows it.
const MaxBlocks = 30

// lockPlan loads the caller's plan with FOR UPDATE, serializing block position changes per plan.
func lockPlan(ctx context.Context, tx *gorm.DB, planID uint) error {
	var ids []uint
	if err := tx.Model(&models.WorkoutPlan{}).Scopes(database.Owned(ctx)).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", planID).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func planBlocks(ctx context.Context, tx *gorm.DB, planID uint) ([]models.WorkoutPlanBlock, error) {
	var blocks []models.WorkoutPlanBlock
	err := tx.Scopes(database.Owned(ctx)).Where("workout_plan_id = ?", planID).
		Order("position ASC, id ASC").Find(&blocks).Error
	return blocks, err
}

// attachPlanContents loads the plans' Exercises and Blocks in order, each lifts block with its own
// exercises, in a fixed number of queries.
func attachPlanContents(ctx context.Context, plans []models.WorkoutPlan) error {
	if len(plans) == 0 {
		return nil
	}
	own := database.Owned(ctx)
	planIDs := make([]uint, len(plans))
	for i, p := range plans {
		planIDs[i] = p.ID
	}

	var rows []models.WorkoutPlanExercise
	if err := database.From(ctx).Scopes(own).
		Joins("LEFT JOIN workout_plan_blocks AS wpb ON wpb.id = workout_plan_exercises.block_id").
		Where("workout_plan_exercises.workout_plan_id IN ?", planIDs).
		Order("wpb.position IS NULL, wpb.position ASC, workout_plan_exercises.display_order ASC").
		Find(&rows).Error; err != nil {
		return err
	}
	exercises, err := exercisesByID(ctx, rows)
	if err != nil {
		return err
	}
	var blocks []models.WorkoutPlanBlock
	if err := database.From(ctx).Scopes(own).Where("workout_plan_id IN ?", planIDs).
		Order("position ASC, id ASC").Find(&blocks).Error; err != nil {
		return err
	}

	rowsOf := map[uint][]models.WorkoutPlanExercise{}
	for _, r := range rows {
		rowsOf[r.WorkoutPlanID] = append(rowsOf[r.WorkoutPlanID], r)
	}
	blocksOf := map[uint][]models.WorkoutPlanBlock{}
	for _, b := range blocks {
		blocksOf[b.WorkoutPlanID] = append(blocksOf[b.WorkoutPlanID], b)
	}
	for i := range plans {
		plans[i].Exercises, plans[i].Blocks = planContents(rowsOf[plans[i].ID], blocksOf[plans[i].ID], exercises)
	}
	return nil
}

func exercisesByID(ctx context.Context, rows []models.WorkoutPlanExercise) (map[uint]models.Exercise, error) {
	byID := map[uint]models.Exercise{}
	if len(rows) == 0 {
		return byID, nil
	}
	ids := make([]uint, len(rows))
	for i, r := range rows {
		ids[i] = r.ExerciseID
	}
	var exercises []models.Exercise
	if err := database.From(ctx).Where("id IN ?", ids).Find(&exercises).Error; err != nil {
		return nil, err
	}
	if err := decorateAll(ctx, exercises); err != nil {
		return nil, err
	}
	for _, e := range exercises {
		byID[e.ID] = e
	}
	return byID, nil
}

func planContents(rows []models.WorkoutPlanExercise, planBlocks []models.WorkoutPlanBlock, exercises map[uint]models.Exercise) ([]models.Exercise, []models.WorkoutPlanBlock) {
	ordered := make([]models.Exercise, 0, len(rows))
	blocks := append([]models.WorkoutPlanBlock{}, planBlocks...)
	index := make(map[uint]int, len(blocks))
	for i := range blocks {
		index[blocks[i].ID] = i
		if blocks[i].Type == models.BlockTypeLifts {
			blocks[i].Exercises = []models.Exercise{}
		}
	}
	for _, r := range rows {
		ex, ok := exercises[r.ExerciseID]
		if !ok {
			continue // deleted
		}
		ex.Frequency = &models.Frequency{}
		if r.BlockID != nil {
			*ex.Frequency = r.Frequency
			if i, ok := index[*r.BlockID]; ok {
				blocks[i].Exercises = append(blocks[i].Exercises, ex)
			}
		}
		ordered = append(ordered, ex)
	}
	return ordered, blocks
}

func renumberPlanBlocks(ctx context.Context, tx *gorm.DB, planID uint) error {
	blocks, err := planBlocks(ctx, tx, planID)
	if err != nil {
		return err
	}
	for i, b := range blocks {
		if b.Position == i {
			continue
		}
		if err := tx.Model(&models.WorkoutPlanBlock{}).Scopes(database.Owned(ctx)).
			Where("id = ?", b.ID).Update("position", i).Error; err != nil {
			return err
		}
	}
	return nil
}

type NewPlanBlock struct {
	Type          models.BlockType
	Label         string
	MobilityItems []string
	CardioType    *string
	CardioMinutes *int
	// Position inserts the block there (0 = first); nil or past the end appends.
	Position *int
	// ExerciseIDs fill a lifts block in this order (used to undo a delete), each with its
	// ExerciseFrequency if listed there.
	ExerciseIDs       []uint
	ExerciseFrequency map[uint]models.Frequency
	Frequency         models.Frequency
}

// CreatePlanBlock inserts a block into the caller's plan, shifting later blocks down.
func CreatePlanBlock(ctx context.Context, planID uint, in NewPlanBlock) (models.WorkoutPlanBlock, error) {
	var block models.WorkoutPlanBlock
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPlan(ctx, tx, planID); err != nil {
			return err
		}
		existing, err := planBlocks(ctx, tx, planID)
		if err != nil {
			return err
		}
		if len(existing) >= MaxBlocks {
			return apierr.Invalidf("a plan can have at most %d blocks", MaxBlocks)
		}
		pos := len(existing)
		if in.Position != nil && *in.Position >= 0 && *in.Position < pos {
			pos = *in.Position
		}
		if err := renumberPlanBlocks(ctx, tx, planID); err != nil {
			return err
		}
		if err := tx.Model(&models.WorkoutPlanBlock{}).Scopes(database.Owned(ctx)).
			Where("workout_plan_id = ? AND position >= ?", planID, pos).
			Update("position", gorm.Expr("position + 1")).Error; err != nil {
			return err
		}
		block = models.WorkoutPlanBlock{
			WorkoutPlanID: planID,
			Position:      pos,
			Type:          in.Type,
			Label:         in.Label,
			MobilityItems: in.MobilityItems,
			CardioType:    in.CardioType,
			CardioMinutes: in.CardioMinutes,
			Frequency:     in.Frequency,
		}
		if err := tx.Omit(clause.Associations).Create(&block).Error; err != nil {
			return err
		}
		for i, eid := range in.ExerciseIDs {
			if err := insertPlanExercise(ctx, tx, planID, block.ID, eid, i, frequencyOr(in.ExerciseFrequency, eid)); err != nil {
				return err
			}
		}
		return nil
	})
	return block, err
}

func insertPlanExercise(ctx context.Context, tx *gorm.DB, planID, blockID, exerciseID uint, order int, frequency models.Frequency) error {
	if err := tx.Select("id").First(&models.Exercise{}, exerciseID).Error; err != nil {
		return err
	}
	var n int64
	if err := tx.Scopes(database.Owned(ctx)).Model(&models.WorkoutPlanExercise{}).
		Where("workout_plan_id = ? AND exercise_id = ?", planID, exerciseID).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return apierr.Invalidf("exercise already in plan")
	}
	return tx.Omit(clause.Associations).Create(&models.WorkoutPlanExercise{
		WorkoutPlanID: planID,
		ExerciseID:    exerciseID,
		BlockID:       &blockID,
		DisplayOrder:  order,
		Frequency:     frequency,
	}).Error
}

func frequencyOr(byExercise map[uint]models.Frequency, exerciseID uint) models.Frequency {
	if f, ok := byExercise[exerciseID]; ok {
		return f
	}
	return models.EverySession
}

func UpdatePlanExerciseFrequency(ctx context.Context, planID, blockID, exerciseID uint, f models.Frequency) error {
	return database.Affected(database.From(ctx).Model(&models.WorkoutPlanExercise{}).Scopes(database.Owned(ctx)).
		Where("workout_plan_id = ? AND block_id = ? AND exercise_id = ?", planID, blockID, exerciseID).
		Updates(map[string]any{"every_n": f.EveryN, "every_offset": f.EveryOffset, "every_unit": f.EveryUnit}))
}

// FindPlanBlock returns one block of the caller's plan.
func FindPlanBlock(ctx context.Context, planID, blockID uint) (models.WorkoutPlanBlock, error) {
	var block models.WorkoutPlanBlock
	err := database.From(ctx).Scopes(database.Owned(ctx)).
		Where("id = ? AND workout_plan_id = ?", blockID, planID).First(&block).Error
	return block, err
}

// UpdatePlanBlock writes the given columns of one block (column name to value).
func UpdatePlanBlock(ctx context.Context, planID, blockID uint, updates map[string]any) error {
	if len(updates) == 0 {
		_, err := FindPlanBlock(ctx, planID, blockID)
		return err
	}
	return database.Affected(database.From(ctx).Model(&models.WorkoutPlanBlock{}).Scopes(database.Owned(ctx)).
		Where("id = ? AND workout_plan_id = ?", blockID, planID).Updates(updates))
}

// DeletePlanBlock removes a block and its exercise rows and closes the gap. It returns the block
// as it was, with its exercises in order, so the client can recreate it to undo.
func DeletePlanBlock(ctx context.Context, planID, blockID uint) (models.WorkoutPlanBlock, error) {
	var block models.WorkoutPlanBlock
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPlan(ctx, tx, planID); err != nil {
			return err
		}
		if err := tx.Scopes(database.Owned(ctx)).Where("id = ? AND workout_plan_id = ?", blockID, planID).First(&block).Error; err != nil {
			return err
		}
		uid, err := callerID(ctx)
		if err != nil {
			return err
		}
		if block.Type == models.BlockTypeLifts {
			if err := tx.Model(&models.Exercise{}).
				Joins("INNER JOIN workout_plan_exercises AS wpe ON wpe.exercise_id = exercises.id AND wpe.block_id = ? AND wpe.user_id = ?", blockID, uid).
				Order("wpe.display_order ASC").Find(&block.Exercises).Error; err != nil {
				return err
			}
			var rows []models.WorkoutPlanExercise
			if err := tx.Scopes(database.Owned(ctx)).Where("block_id = ?", blockID).Find(&rows).Error; err != nil {
				return err
			}
			frequencyOf := make(map[uint]models.Frequency, len(rows))
			for _, r := range rows {
				frequencyOf[r.ExerciseID] = r.Frequency
			}
			for i := range block.Exercises {
				f := frequencyOf[block.Exercises[i].ID]
				block.Exercises[i].Frequency = &f
			}
		}
		if err := dropUntouchedCopies(ctx, tx, blockID); err != nil {
			return err
		}
		if err := tx.Scopes(database.Owned(ctx)).Where("block_id = ?", blockID).Delete(&models.WorkoutPlanExercise{}).Error; err != nil {
			return err
		}
		if err := tx.Scopes(database.Owned(ctx)).Delete(&models.WorkoutPlanBlock{}, blockID).Error; err != nil {
			return err
		}
		return renumberPlanBlocks(ctx, tx, planID)
	})
	return block, err
}

// dropUntouchedCopies removes the untouched log blocks copied from a plan block being deleted:
// once plan_block_id is nulled they count as started and the day stops following its plan.
func dropUntouchedCopies(ctx context.Context, tx *gorm.DB, planBlockID uint) error {
	today, err := userday.Today(ctx)
	if err != nil {
		return err
	}
	var copies []models.WorkoutLogBlock
	ongoing := tx.Model(&models.WorkoutLog{}).Scopes(database.Owned(ctx)).Select("id").Where("date >= ?", today)
	if err := tx.Scopes(database.Owned(ctx)).Where("plan_block_id = ? AND workout_log_id IN (?)", planBlockID, ongoing).
		Order("workout_log_id ASC").Find(&copies).Error; err != nil || len(copies) == 0 {
		return err
	}
	drop, err := untouchedBlockIDs(ctx, tx, copies)
	if err != nil || len(drop) == 0 {
		return err
	}
	dropped := make(map[uint]bool, len(drop))
	for _, id := range drop {
		dropped[id] = true
	}
	var logs []uint
	for _, b := range copies {
		if dropped[b.ID] && (len(logs) == 0 || logs[len(logs)-1] != b.WorkoutLogID) {
			logs = append(logs, b.WorkoutLogID)
		}
	}
	for _, logID := range logs {
		if err := lockLog(ctx, tx, logID); err != nil {
			return err
		}
	}
	if err := deleteLogBlockRows(ctx, tx, drop); err != nil {
		return err
	}
	for _, logID := range logs {
		if err := renumberLogBlocks(ctx, tx, logID); err != nil {
			return err
		}
	}
	return nil
}

// ReorderPlanBlocks sets the block order; ids must list every block of the plan once.
func ReorderPlanBlocks(ctx context.Context, planID uint, ids []uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPlan(ctx, tx, planID); err != nil {
			return err
		}
		existing, err := planBlocks(ctx, tx, planID)
		if err != nil {
			return err
		}
		if !samePermutation(existing, ids, func(b models.WorkoutPlanBlock) uint { return b.ID }) {
			return apierr.Invalidf("block_ids must list every block of the plan once")
		}
		for i, id := range ids {
			if err := tx.Model(&models.WorkoutPlanBlock{}).Scopes(database.Owned(ctx)).
				Where("id = ?", id).Update("position", i).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func samePermutation[T any](existing []T, ids []uint, id func(T) uint) bool {
	if len(existing) != len(ids) {
		return false
	}
	want := make(map[uint]struct{}, len(existing))
	for _, e := range existing {
		want[id(e)] = struct{}{}
	}
	for _, i := range ids {
		if _, ok := want[i]; !ok {
			return false
		}
		delete(want, i)
	}
	return len(want) == 0
}

func requireLiftsBlock(ctx context.Context, tx *gorm.DB, planID, blockID uint) error {
	var block models.WorkoutPlanBlock
	if err := tx.Scopes(database.Owned(ctx)).Where("id = ? AND workout_plan_id = ?", blockID, planID).First(&block).Error; err != nil {
		return err
	}
	if block.Type != models.BlockTypeLifts {
		return apierr.Invalidf("exercises go in a lifts block")
	}
	return nil
}

// AddExerciseToPlanBlock appends an exercise to a lifts block. An exercise is in a plan at most
// once (workout_plan_exercises is keyed by plan and exercise).
func AddExerciseToPlanBlock(ctx context.Context, planID, blockID, exerciseID uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPlan(ctx, tx, planID); err != nil {
			return err
		}
		if err := requireLiftsBlock(ctx, tx, planID, blockID); err != nil {
			return err
		}
		var count int64
		if err := tx.Scopes(database.Owned(ctx)).Model(&models.WorkoutPlanExercise{}).
			Where("block_id = ?", blockID).Count(&count).Error; err != nil {
			return err
		}
		return insertPlanExercise(ctx, tx, planID, blockID, exerciseID, int(count), models.EverySession)
	})
}

// RemoveExerciseFromPlanBlock takes an exercise out of one block.
func RemoveExerciseFromPlanBlock(ctx context.Context, planID, blockID, exerciseID uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPlan(ctx, tx, planID); err != nil {
			return err
		}
		if err := requireLiftsBlock(ctx, tx, planID, blockID); err != nil {
			return err
		}
		res := tx.Scopes(database.Owned(ctx)).Where("workout_plan_id = ? AND block_id = ? AND exercise_id = ?", planID, blockID, exerciseID).
			Delete(&models.WorkoutPlanExercise{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotInPlan
		}
		return renumberBlockExercises(ctx, tx, planID, &blockID)
	})
}

// ReorderPlanBlockExercises sets the order inside one lifts block; ids must list each of its
// exercises once.
func ReorderPlanBlockExercises(ctx context.Context, planID, blockID uint, ids []uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPlan(ctx, tx, planID); err != nil {
			return err
		}
		if err := requireLiftsBlock(ctx, tx, planID, blockID); err != nil {
			return err
		}
		var rows []models.WorkoutPlanExercise
		if err := tx.Scopes(database.Owned(ctx)).Where("workout_plan_id = ? AND block_id = ?", planID, blockID).Find(&rows).Error; err != nil {
			return err
		}
		if !samePermutation(rows, ids, func(r models.WorkoutPlanExercise) uint { return r.ExerciseID }) {
			return apierr.Invalidf("exercise_ids must list every exercise of the block once")
		}
		for i, eid := range ids {
			if err := tx.Model(&models.WorkoutPlanExercise{}).Scopes(database.Owned(ctx)).
				Where("workout_plan_id = ? AND exercise_id = ?", planID, eid).
				Update("display_order", i).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// renumberBlockExercises closes gaps in display_order inside one block (nil: exercises with no
// block).
func renumberBlockExercises(ctx context.Context, tx *gorm.DB, planID uint, blockID *uint) error {
	q := tx.Scopes(database.Owned(ctx)).Where("workout_plan_id = ?", planID)
	if blockID == nil {
		q = q.Where("block_id IS NULL")
	} else {
		q = q.Where("block_id = ?", *blockID)
	}
	var rows []models.WorkoutPlanExercise
	if err := q.Order("display_order ASC").Find(&rows).Error; err != nil {
		return err
	}
	for i := range rows {
		if rows[i].DisplayOrder == i {
			continue
		}
		if err := tx.Model(&models.WorkoutPlanExercise{}).Scopes(database.Owned(ctx)).
			Where("workout_plan_id = ? AND exercise_id = ?", planID, rows[i].ExerciseID).
			Update("display_order", i).Error; err != nil {
			return err
		}
	}
	return nil
}

// firstOrNewLiftsBlock returns the plan's first lifts block, appending one when it has none, and
// moves any exercise still without a block into it. The caller holds the plan lock.
func firstOrNewLiftsBlock(ctx context.Context, tx *gorm.DB, planID uint) (uint, error) {
	blocks, err := planBlocks(ctx, tx, planID)
	if err != nil {
		return 0, err
	}
	var blockID uint
	for _, b := range blocks {
		if b.Type == models.BlockTypeLifts {
			blockID = b.ID
			break
		}
	}
	if blockID == 0 {
		if len(blocks) >= MaxBlocks {
			return 0, apierr.Invalidf("a plan can have at most %d blocks", MaxBlocks)
		}
		block := models.WorkoutPlanBlock{WorkoutPlanID: planID, Position: len(blocks), Type: models.BlockTypeLifts}
		if err := tx.Omit(clause.Associations).Create(&block).Error; err != nil {
			return 0, err
		}
		blockID = block.ID
	}
	var held int64
	if err := tx.Scopes(database.Owned(ctx)).Model(&models.WorkoutPlanExercise{}).Where("block_id = ?", blockID).Count(&held).Error; err != nil {
		return 0, err
	}
	if err := tx.Model(&models.WorkoutPlanExercise{}).Scopes(database.Owned(ctx)).
		Where("workout_plan_id = ? AND block_id IS NULL", planID).
		Updates(map[string]any{"block_id": blockID, "display_order": gorm.Expr("display_order + ?", held)}).Error; err != nil {
		return 0, err
	}
	return blockID, nil
}

func UpdatePlanBlockMobilityItems(ctx context.Context, planID, blockID uint, items []string) error {
	block := models.WorkoutPlanBlock{MobilityItems: items}
	return database.Affected(database.From(ctx).Model(&models.WorkoutPlanBlock{}).Scopes(database.Owned(ctx)).
		Where("id = ? AND workout_plan_id = ?", blockID, planID).Select("MobilityItems", "UpdatedAt").Updates(&block))
}

// FindPlanBlockByID returns one of the caller's plan blocks, whatever plan it is in.
func FindPlanBlockByID(ctx context.Context, blockID uint) (models.WorkoutPlanBlock, error) {
	var block models.WorkoutPlanBlock
	err := database.From(ctx).Scopes(database.Owned(ctx)).Where("id = ?", blockID).First(&block).Error
	return block, err
}
