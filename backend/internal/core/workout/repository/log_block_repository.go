package workoutrepo

import (
	"context"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/database"

	"be-simpletracker/internal/core/workout/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func lockLog(ctx context.Context, tx *gorm.DB, logID uint) error {
	var ids []uint
	if err := tx.Model(&models.WorkoutLog{}).Scopes(database.Owned(ctx)).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", logID).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func logBlocks(ctx context.Context, tx *gorm.DB, logID uint) ([]models.WorkoutLogBlock, error) {
	var blocks []models.WorkoutLogBlock
	err := tx.Scopes(database.Owned(ctx)).Where("workout_log_id = ?", logID).
		Order("position ASC, id ASC").Find(&blocks).Error
	return blocks, err
}

func renumberLogBlocks(ctx context.Context, tx *gorm.DB, logID uint) error {
	blocks, err := logBlocks(ctx, tx, logID)
	if err != nil {
		return err
	}
	for i, b := range blocks {
		if b.Position == i {
			continue
		}
		if err := tx.Model(&models.WorkoutLogBlock{}).Scopes(database.Owned(ctx)).
			Where("id = ?", b.ID).UpdateColumn("position", i).Error; err != nil {
			return err
		}
	}
	return nil
}

// FindLogBlock returns one of the caller's log blocks.
func FindLogBlock(ctx context.Context, blockID uint) (models.WorkoutLogBlock, error) {
	var block models.WorkoutLogBlock
	err := database.From(ctx).Scopes(database.Owned(ctx)).Where("id = ?", blockID).First(&block).Error
	return block, err
}

// appendPlanBlocks copies the plan's blocks to the end of the log. The caller holds the log lock.
func appendPlanBlocks(ctx context.Context, tx *gorm.DB, logID, planID uint) error {
	existing, err := logBlocks(ctx, tx, logID)
	if err != nil {
		return err
	}
	plan, err := planBlocks(ctx, tx, planID)
	if err != nil {
		return err
	}
	// A started block kept through a plan switch already stands for its plan block.
	kept := map[uint]bool{}
	for _, b := range existing {
		if b.PlanBlockID != nil {
			kept[*b.PlanBlockID] = true
		}
	}
	position := len(existing)
	for _, pb := range plan {
		if kept[pb.ID] {
			continue
		}
		id := pb.ID
		lb := models.WorkoutLogBlock{
			WorkoutLogID:  logID,
			PlanBlockID:   &id,
			Position:      position,
			Type:          pb.Type,
			Label:         pb.Label,
			MobilityItems: pb.MobilityItems,
		}
		if pb.Type == models.BlockTypeMobility && lb.MobilityItems == nil {
			lb.MobilityItems = []string{}
		}
		if err := tx.Omit(clause.Associations).Create(&lb).Error; err != nil {
			return err
		}
		position++
	}
	return nil
}

// untouchedBlockIDs are the log's blocks that came from the plan and hold nothing yet: no
// logged exercise or cardio, no ticked item, not marked done.
func untouchedBlockIDs(ctx context.Context, tx *gorm.DB, blocks []models.WorkoutLogBlock) ([]uint, error) {
	ids := make([]uint, 0, len(blocks))
	for _, b := range blocks {
		ids = append(ids, b.ID)
	}
	used := map[uint]bool{}
	var withData []*uint
	if err := tx.Model(&models.LoggedExercise{}).Scopes(database.Owned(ctx)).
		Where("log_block_id IN ?", ids).Distinct().Pluck("log_block_id", &withData).Error; err != nil {
		return nil, err
	}
	var withCardio []*uint
	if err := tx.Model(&models.Cardio{}).Scopes(database.Owned(ctx)).
		Where("log_block_id IN ?", ids).Distinct().Pluck("log_block_id", &withCardio).Error; err != nil {
		return nil, err
	}
	for _, id := range append(withData, withCardio...) {
		if id != nil {
			used[*id] = true
		}
	}
	out := []uint{}
	for _, b := range blocks {
		if b.PlanBlockID == nil || b.DoneAt != nil || len(b.MobilityChecked) > 0 || used[b.ID] || b.UpdatedAt.After(b.CreatedAt) {
			continue
		}
		out = append(out, b.ID)
	}
	return out, nil
}

func LogPlanIDs(ctx context.Context, log models.WorkoutLog) ([]uint, error) {
	return logPlanIDs(ctx, database.From(ctx), log.ID, log.WorkoutPlanID)
}

func logPlanIDs(ctx context.Context, tx *gorm.DB, logID uint, legacy *uint) ([]uint, error) {
	var ids []uint
	if err := tx.Model(&models.WorkoutLogPlan{}).Scopes(database.Owned(ctx)).Where("workout_log_id = ?", logID).
		Order("position ASC").Pluck("workout_plan_id", &ids).Error; err != nil {
		return nil, err
	}
	if len(ids) == 0 && legacy != nil {
		ids = []uint{*legacy}
	}
	return ids, nil
}

// workout_plan_id keeps the first routine for older readers.
func writeLogPlans(ctx context.Context, tx *gorm.DB, logID uint, planIDs []uint) error {
	own := database.Owned(ctx)
	if err := tx.Scopes(own).Where("workout_log_id = ?", logID).Delete(&models.WorkoutLogPlan{}).Error; err != nil {
		return err
	}
	for i, id := range planIDs {
		if err := tx.Omit(clause.Associations).Create(&models.WorkoutLogPlan{WorkoutLogID: logID, WorkoutPlanID: id, Position: i}).Error; err != nil {
			return err
		}
	}
	var first any
	if len(planIDs) > 0 {
		first = planIDs[0]
	}
	return tx.Model(&models.WorkoutLog{}).Scopes(own).Where("id = ?", logID).Update("workout_plan_id", first).Error
}

func planOfBlocks(ctx context.Context, tx *gorm.DB, blocks []models.WorkoutLogBlock) (map[uint]uint, error) {
	ids := []uint{}
	for _, b := range blocks {
		if b.PlanBlockID != nil {
			ids = append(ids, *b.PlanBlockID)
		}
	}
	out := map[uint]uint{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []models.WorkoutPlanBlock
	if err := tx.Scopes(database.Owned(ctx)).Select("id", "workout_plan_id").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ID] = r.WorkoutPlanID
	}
	return out, nil
}

// LogStarted reports whether anything was logged, ticked, marked or edited in the log, including
// exercises and cardio outside any block (rows from before blocks). It locks the log for the rest
// of the request, so the answer holds while the caller changes its routines.
func LogStarted(ctx context.Context, logID uint) (bool, error) {
	started := false
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockLog(ctx, tx, logID); err != nil {
			return err
		}
		for _, logged := range []any{&models.LoggedExercise{}, &models.Cardio{}} {
			var n int64
			if err := tx.Model(logged).Scopes(database.Owned(ctx)).Where("workout_log_id = ?", logID).Count(&n).Error; err != nil {
				return err
			}
			if n > 0 {
				started = true
				return nil
			}
		}
		blocks, err := logBlocks(ctx, tx, logID)
		if err != nil || len(blocks) == 0 {
			return err
		}
		untouched, err := untouchedBlockIDs(ctx, tx, blocks)
		started = len(untouched) != len(blocks)
		return err
	})
	return started, err
}

func SetLogPlans(ctx context.Context, logID uint, planIDs []uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockLog(ctx, tx, logID); err != nil {
			return err
		}
		if err := writeLogPlans(ctx, tx, logID, planIDs); err != nil {
			return err
		}
		blocks, err := logBlocks(ctx, tx, logID)
		if err != nil {
			return err
		}
		if len(blocks) > 0 {
			untouched, err := untouchedBlockIDs(ctx, tx, blocks)
			if err != nil {
				return err
			}
			planOf, err := planOfBlocks(ctx, tx, blocks)
			if err != nil {
				return err
			}
			keep := map[uint]bool{}
			for _, id := range planIDs {
				keep[id] = true
			}
			byID := map[uint]models.WorkoutLogBlock{}
			for _, b := range blocks {
				byID[b.ID] = b
			}
			drop := []uint{}
			for _, id := range untouched {
				if pid, ok := planOf[*byID[id].PlanBlockID]; !ok || !keep[pid] {
					drop = append(drop, id)
				}
			}
			if len(drop) > 0 {
				if err := deleteLogBlockRows(ctx, tx, drop); err != nil {
					return err
				}
			}
			if err := renumberLogBlocks(ctx, tx, logID); err != nil {
				return err
			}
		}
		for _, id := range planIDs {
			if err := appendPlanBlocks(ctx, tx, logID, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// SyncUntouchedLog re-copies the routines' blocks into a log nobody has started (every block
// untouched), when a routine changed since the copy was made.
func SyncUntouchedLog(ctx context.Context, logID uint, planIDs []uint) (bool, error) {
	changed := false
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockLog(ctx, tx, logID); err != nil {
			return err
		}
		blocks, err := logBlocks(ctx, tx, logID)
		if err != nil {
			return err
		}
		if len(blocks) > 0 {
			untouched, err := untouchedBlockIDs(ctx, tx, blocks)
			if err != nil {
				return err
			}
			if len(untouched) != len(blocks) {
				return nil
			}
		}
		var plan []models.WorkoutPlanBlock
		for _, id := range planIDs {
			pb, err := planBlocks(ctx, tx, id)
			if err != nil {
				return err
			}
			plan = append(plan, pb...)
		}
		if blocksMatchPlan(blocks, plan) {
			return nil
		}
		changed = true
		if len(blocks) > 0 {
			ids := make([]uint, 0, len(blocks))
			for _, b := range blocks {
				ids = append(ids, b.ID)
			}
			if err := deleteLogBlockRows(ctx, tx, ids); err != nil {
				return err
			}
		}
		for _, id := range planIDs {
			if err := appendPlanBlocks(ctx, tx, logID, id); err != nil {
				return err
			}
		}
		return nil
	})
	return changed, err
}

func blocksMatchPlan(log []models.WorkoutLogBlock, plan []models.WorkoutPlanBlock) bool {
	if len(log) != len(plan) {
		return false
	}
	for i := range log {
		l, p := log[i], plan[i]
		if l.PlanBlockID == nil || *l.PlanBlockID != p.ID || l.Type != p.Type || l.Label != p.Label {
			return false
		}
		if len(l.MobilityItems) != len(p.MobilityItems) {
			return false
		}
		for j := range l.MobilityItems {
			if l.MobilityItems[j] != p.MobilityItems[j] {
				return false
			}
		}
	}
	return true
}

func deleteLogBlockRows(ctx context.Context, tx *gorm.DB, ids []uint) error {
	own := database.Owned(ctx)
	exercises := tx.Model(&models.LoggedExercise{}).Unscoped().Scopes(own).Select("id").Where("log_block_id IN ?", ids)
	if err := tx.Unscoped().Scopes(own).Where("logged_exercise_id IN (?)", exercises).Delete(&models.LoggedSet{}).Error; err != nil {
		return err
	}
	if err := tx.Unscoped().Scopes(own).Where("log_block_id IN ?", ids).Delete(&models.LoggedExercise{}).Error; err != nil {
		return err
	}
	if err := tx.Unscoped().Scopes(own).Where("log_block_id IN ?", ids).Delete(&models.Cardio{}).Error; err != nil {
		return err
	}
	return tx.Scopes(own).Where("id IN ?", ids).Delete(&models.WorkoutLogBlock{}).Error
}

type NewLogBlock struct {
	Type          models.BlockType
	Label         string
	MobilityItems []string
}

// AddLogBlock appends a block to one day's log only (no plan block): adding a block mid-workout
// never changes the plan.
func AddLogBlock(ctx context.Context, logID uint, in NewLogBlock) (models.WorkoutLogBlock, error) {
	var block models.WorkoutLogBlock
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockLog(ctx, tx, logID); err != nil {
			return err
		}
		existing, err := logBlocks(ctx, tx, logID)
		if err != nil {
			return err
		}
		if len(existing) >= MaxBlocks {
			return apierr.Invalidf("a workout can have at most %d blocks", MaxBlocks)
		}
		block = models.WorkoutLogBlock{
			WorkoutLogID:  logID,
			Position:      len(existing),
			Type:          in.Type,
			Label:         in.Label,
			MobilityItems: in.MobilityItems,
		}
		return tx.Omit(clause.Associations).Create(&block).Error
	})
	return block, err
}

type LogBlockPatch struct {
	Label              *string
	Done               *bool
	Skipped            *bool
	SkippedExerciseIDs *[]uint
	MobilityItems      *[]string
}

// UpdateLogBlock applies patch; marking a block done or skipped again keeps the first time.
func UpdateLogBlock(ctx context.Context, block models.WorkoutLogBlock, patch LogBlockPatch, now time.Time) (models.WorkoutLogBlock, error) {
	cols := []string{}
	if patch.Label != nil {
		block.Label = *patch.Label
		cols = append(cols, "Label")
	}
	if patch.Done != nil {
		switch {
		case *patch.Done && block.DoneAt == nil:
			block.DoneAt = &now
		case !*patch.Done:
			block.DoneAt = nil
		}
		cols = append(cols, "DoneAt")
	}
	if patch.Skipped != nil {
		switch {
		case *patch.Skipped && block.SkippedAt == nil:
			block.SkippedAt = &now
		case !*patch.Skipped:
			block.SkippedAt = nil
		}
		cols = append(cols, "SkippedAt")
	}
	if patch.SkippedExerciseIDs != nil {
		block.SkippedExerciseIDs = *patch.SkippedExerciseIDs
		if len(block.SkippedExerciseIDs) == 0 {
			block.SkippedExerciseIDs = nil
		}
		cols = append(cols, "SkippedExerciseIDs")
	}
	if patch.MobilityItems != nil {
		block.MobilityItems = *patch.MobilityItems
		block.MobilityChecked = keepListed(block.MobilityItems, block.MobilityChecked)
		cols = append(cols, "MobilityItems", "MobilityChecked")
	}
	if len(cols) == 0 {
		return block, nil
	}
	cols = append(cols, "UpdatedAt")
	err := database.Affected(database.From(ctx).Model(&models.WorkoutLogBlock{}).Scopes(database.Owned(ctx)).
		Where("id = ?", block.ID).Select(cols).Updates(&block))
	return block, err
}

func keepListed(items, checked []string) []string {
	valid := make(map[string]struct{}, len(items))
	for _, it := range items {
		valid[it] = struct{}{}
	}
	out := make([]string, 0, len(checked))
	for _, c := range checked {
		if _, ok := valid[c]; ok {
			out = append(out, c)
		}
	}
	return out
}

// SetLogBlockMobilityChecked stores the ticked items of a mobility block.
func SetLogBlockMobilityChecked(ctx context.Context, block *models.WorkoutLogBlock, checked []string) error {
	block.MobilityChecked = checked
	return database.Affected(database.From(ctx).Model(&models.WorkoutLogBlock{}).Scopes(database.Owned(ctx)).
		Where("id = ?", block.ID).Select("MobilityChecked", "UpdatedAt").Updates(block))
}

// DeleteLogBlock removes a block with everything logged in it and closes the gap.
func DeleteLogBlock(ctx context.Context, blockID uint) error {
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		var block models.WorkoutLogBlock
		if err := tx.Scopes(database.Owned(ctx)).Where("id = ?", blockID).First(&block).Error; err != nil {
			return err
		}
		if err := lockLog(ctx, tx, block.WorkoutLogID); err != nil {
			return err
		}
		if err := deleteLogBlockRows(ctx, tx, []uint{blockID}); err != nil {
			return err
		}
		return renumberLogBlocks(ctx, tx, block.WorkoutLogID)
	})
}

// liftsBlockFor picks the lifts block of a log that an exercise is logged in. requested, when
// set, must be a lifts block of that log. Otherwise: the block that already holds the exercise,
// then the block whose plan block lists it, then the first lifts block, then a new one at the
// end. A live row still without a block (logged before blocks) is moved into the chosen one.
func liftsBlockFor(ctx context.Context, tx *gorm.DB, logID, exerciseID uint, requested *uint) (uint, error) {
	own := database.Owned(ctx)
	if requested != nil {
		var block models.WorkoutLogBlock
		if err := tx.Scopes(own).Where("id = ? AND workout_log_id = ?", *requested, logID).First(&block).Error; err != nil {
			return 0, err
		}
		if block.Type != models.BlockTypeLifts {
			return 0, apierr.Invalidf("exercises are logged in a lifts block")
		}
		return block.ID, adoptBlocklessRow(ctx, tx, logID, exerciseID, block.ID)
	}
	var held []*uint
	if err := tx.Model(&models.LoggedExercise{}).Scopes(own).
		Where("workout_log_id = ? AND exercise_id = ?", logID, exerciseID).
		Order("log_block_id IS NULL, id ASC").Pluck("log_block_id", &held).Error; err != nil {
		return 0, err
	}
	if len(held) > 0 && held[0] != nil {
		return *held[0], nil
	}
	blockID, err := defaultLiftsBlock(ctx, tx, logID, exerciseID)
	if err != nil {
		return 0, err
	}
	return blockID, adoptBlocklessRow(ctx, tx, logID, exerciseID, blockID)
}

func adoptBlocklessRow(ctx context.Context, tx *gorm.DB, logID, exerciseID, blockID uint) error {
	var taken int64
	if err := tx.Model(&models.LoggedExercise{}).Scopes(database.Owned(ctx)).
		Where("log_block_id = ? AND exercise_id = ?", blockID, exerciseID).Count(&taken).Error; err != nil {
		return err
	}
	if taken > 0 {
		return nil
	}
	var orphan []uint
	if err := tx.Model(&models.LoggedExercise{}).Scopes(database.Owned(ctx)).
		Where("workout_log_id = ? AND exercise_id = ? AND log_block_id IS NULL", logID, exerciseID).
		Order("id ASC").Limit(1).Pluck("id", &orphan).Error; err != nil || len(orphan) == 0 {
		return err
	}
	return tx.Model(&models.LoggedExercise{}).Scopes(database.Owned(ctx)).
		Where("id = ?", orphan[0]).Update("log_block_id", blockID).Error
}

func defaultLiftsBlock(ctx context.Context, tx *gorm.DB, logID, exerciseID uint) (uint, error) {
	uid, err := callerID(ctx)
	if err != nil {
		return 0, err
	}
	var planned []uint
	if err := tx.Model(&models.WorkoutLogBlock{}).Scopes(database.Owned(ctx)).
		Joins("INNER JOIN workout_plan_exercises AS wpe ON wpe.block_id = workout_log_blocks.plan_block_id AND wpe.exercise_id = ? AND wpe.user_id = ?", exerciseID, uid).
		Where("workout_log_blocks.workout_log_id = ? AND workout_log_blocks.type = ?", logID, models.BlockTypeLifts).
		Order("workout_log_blocks.position ASC").Limit(1).Pluck("workout_log_blocks.id", &planned).Error; err != nil {
		return 0, err
	}
	if len(planned) == 1 {
		return planned[0], nil
	}
	return firstOrNewLogBlock(ctx, tx, logID, models.BlockTypeLifts)
}

// firstOrNewLogBlock returns the log's first block of type t, appending one when there is none.
func firstOrNewLogBlock(ctx context.Context, tx *gorm.DB, logID uint, t models.BlockType) (uint, error) {
	if err := lockLog(ctx, tx, logID); err != nil {
		return 0, err
	}
	blocks, err := logBlocks(ctx, tx, logID)
	if err != nil {
		return 0, err
	}
	for _, b := range blocks {
		if b.Type == t {
			return b.ID, nil
		}
	}
	if len(blocks) >= MaxBlocks {
		return 0, apierr.Invalidf("a workout can have at most %d blocks", MaxBlocks)
	}
	block := models.WorkoutLogBlock{WorkoutLogID: logID, Position: len(blocks), Type: t}
	if err := tx.Omit(clause.Associations).Create(&block).Error; err != nil {
		return 0, err
	}
	return block.ID, nil
}
