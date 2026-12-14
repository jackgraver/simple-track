package diet

import (
	"context"
	"fmt"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CopyPair copies the planned meals of day From, logged or not, onto day To (day offsets, 0 = today,
// positive = past).
type CopyPair struct {
	From int `json:"from"`
	To   int `json:"to"`
}

type CopyMode string

const (
	// CopySkip leaves a target day that already has unlogged planned meals alone.
	CopySkip CopyMode = "skip"
	// CopyReplace removes a target day's unlogged planned meals before copying onto it.
	CopyReplace CopyMode = "replace"
)

const (
	MaxCopyPairs   = 26 * 7
	MaxCopyUndoIDs = 5000
)

type CopyResult struct {
	CreatedIDs  []uint `json:"created_ids"`
	ReplacedIDs []uint `json:"replaced_ids"`
	FilledDays  int    `json:"filled_days"`
	SkippedDays int    `json:"skipped_days"`
}

func (m CopyMode) valid() bool { return m == CopySkip || m == CopyReplace }

// CopyPlannedPairs copies planned days in one transaction. Every source is read before anything is
// written, so a day that is both a source and a target copies what it had. An empty source day
// leaves its target untouched. Each copy gets its own meal row, as CopyPlannedMeals does.
func CopyPlannedPairs(ctx context.Context, pairs []CopyPair, mode CopyMode) (CopyResult, error) {
	res := CopyResult{CreatedIDs: []uint{}, ReplacedIDs: []uint{}}
	if !mode.valid() {
		return res, fmt.Errorf("%w: mode must be skip or replace", ErrInvalidRequest)
	}
	if len(pairs) == 0 || len(pairs) > MaxCopyPairs {
		return res, fmt.Errorf("%w: between 1 and %d pairs", ErrInvalidRequest, MaxCopyPairs)
	}
	targets := make(map[int]bool, len(pairs))
	for _, p := range pairs {
		if p.From == p.To {
			return res, fmt.Errorf("%w: a day can't be copied onto itself", ErrInvalidRequest)
		}
		if targets[p.To] {
			return res, fmt.Errorf("%w: each target day may appear once", ErrInvalidRequest)
		}
		targets[p.To] = true
	}

	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		sources := map[int][]PlannedMeal{}
		for _, p := range pairs {
			if _, ok := sources[p.From]; ok {
				continue
			}
			planned, err := plannedForOffset(ctx, tx, p.From)
			if err != nil {
				return err
			}
			sources[p.From] = planned
		}
		for _, p := range pairs {
			src := sources[p.From]
			if len(src) == 0 {
				continue
			}
			day, err := findOrCreateDietDayForCalendarDateInTx(ctx, tx, clock.ZerodTime(p.To))
			if err != nil {
				return err
			}
			var existing []uint
			if err := ownedTx(ctx, tx).Model(&PlannedMeal{}).
				Where("day_id = ? AND logged = ?", day.ID, false).
				Pluck("id", &existing).Error; err != nil {
				return err
			}
			if len(existing) > 0 {
				if mode == CopySkip {
					res.SkippedDays++
					continue
				}
				if err := ownedTx(ctx, tx).Where("id IN ?", existing).Delete(&PlannedMeal{}).Error; err != nil {
					return err
				}
				res.ReplacedIDs = append(res.ReplacedIDs, existing...)
			}
			var next int
			if err := ownedTx(ctx, tx).Model(&PlannedMeal{}).
				Where("day_id = ? AND logged = ?", day.ID, false).
				Select("COALESCE(MAX(display_order), -1) + 1").
				Scan(&next).Error; err != nil {
				return err
			}
			for i, pm := range src {
				meal := copyMeal(pm.Meal)
				if err := createMealTx(ctx, tx, &meal); err != nil {
					return err
				}
				row := PlannedMeal{DayID: day.ID, MealID: meal.ID, SavedMealID: pm.SavedMealID, DisplayOrder: next + i}
				if err := tx.Omit(clause.Associations).Create(&row).Error; err != nil {
					return err
				}
				res.CreatedIDs = append(res.CreatedIDs, row.ID)
			}
			res.FilledDays++
		}
		return nil
	})
	return res, err
}

func plannedForOffset(ctx context.Context, tx *gorm.DB, offset int) ([]PlannedMeal, error) {
	day, err := findOrCreateDietDayForCalendarDateInTx(ctx, tx, clock.ZerodTime(offset))
	if err != nil {
		return nil, err
	}
	return plannedToCopy(ctx, tx, day.ID)
}

// plannedToCopy is every planned meal on a day in display order, logged ones included: a day that
// went to plan is the one worth copying. A copy is of the plan, not of what a logged-with-changes
// meal became, and starts unlogged.
func plannedToCopy(ctx context.Context, tx *gorm.DB, dayID uint) ([]PlannedMeal, error) {
	var planned []PlannedMeal
	err := ownedTx(ctx, tx).Where("day_id = ?", dayID).
		Order("display_order ASC, id ASC").
		Preload("Meal", database.Owned(ctx)).
		Preload("Meal.Items", database.Owned(ctx)).
		Find(&planned).Error
	return planned, err
}

func copyMeal(src Meal) Meal {
	meal := Meal{Name: src.Name}
	for _, it := range src.Items {
		meal.Items = append(meal.Items, MealItem{
			FoodID:          it.FoodID,
			Amount:          it.Amount,
			GroupID:         it.GroupID,
			GroupLabel:      it.GroupLabel,
			CompositeFoodID: it.CompositeFoodID,
		})
	}
	return meal
}

// UndoPlannedCopy reverses CopyPlannedPairs: it removes the planned meals it created (and their meal
// rows) and restores the ones it replaced. A created meal that has been logged since is kept, so an
// undo never takes away a log. Ids that aren't the caller's are ignored.
func UndoPlannedCopy(ctx context.Context, createdIDs, replacedIDs []uint) error {
	if len(createdIDs)+len(replacedIDs) > MaxCopyUndoIDs {
		return fmt.Errorf("%w: at most %d ids", ErrInvalidRequest, MaxCopyUndoIDs)
	}
	return database.From(ctx).Transaction(func(tx *gorm.DB) error {
		if len(createdIDs) > 0 {
			var created []PlannedMeal
			if err := ownedTx(ctx, tx).Where("id IN ? AND logged = ?", createdIDs, false).Find(&created).Error; err != nil {
				return err
			}
			for _, pm := range created {
				if err := ownedTx(ctx, tx).Delete(&PlannedMeal{}, pm.ID).Error; err != nil {
					return err
				}
				if err := deleteMealIfUnusedTx(ctx, tx, pm.MealID); err != nil {
					return err
				}
			}
		}
		if len(replacedIDs) > 0 {
			if err := ownedTx(ctx, tx).Unscoped().Model(&PlannedMeal{}).
				Where("id IN ? AND deleted_at IS NOT NULL", replacedIDs).
				Update("deleted_at", nil).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
