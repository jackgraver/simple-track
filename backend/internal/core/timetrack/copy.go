package timetrack

import (
	"context"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxCopyPairs = 62
	maxDeleteIDs = 2000
)

// CopyPair copies the plan of day From onto day To.
type CopyPair struct {
	From clock.Day `json:"from"`
	To   clock.Day `json:"to"`
}

type CopyResult struct {
	CreatedIDs []uint `json:"created_ids"`
	// Skipped counts the blocks left out because something was already planned at that time.
	Skipped int `json:"skipped"`
}

// CopyPlan adds each From day's planned blocks to its To day at the same times of day, around what is
// planned there already. A block belongs to the day it starts in, so a night's sleep is copied once.
// Every source is read before anything is written.
func CopyPlan(ctx context.Context, pairs []CopyPair) (CopyResult, error) {
	res := CopyResult{CreatedIDs: []uint{}}
	if len(pairs) == 0 || len(pairs) > maxCopyPairs {
		return res, apierr.Invalidf("between 1 and %d days to copy", maxCopyPairs)
	}
	targets := map[clock.Day]bool{}
	for _, p := range pairs {
		if p.From.IsZero() || p.To.IsZero() {
			return res, apierr.Invalid("from and to are required")
		}
		if p.From == p.To || targets[p.To] {
			return res, apierr.Invalid("a day can't be copied onto itself, or onto one day twice")
		}
		targets[p.To] = true
	}
	err := database.From(ctx).Transaction(func(tx *gorm.DB) error {
		planned := func() *gorm.DB { return tx.Scopes(database.Owned(ctx)).Where("kind = ?", Planned) }
		var copies []Block
		for _, p := range pairs {
			var source []Block
			err := planned().Where("starts_at >= ? AND starts_at < ?", DayStart(p.From), DayStart(p.From.AddDays(1))).
				Order("starts_at").Find(&source).Error
			if err != nil {
				return err
			}
			shift := p.To.DaysSince(p.From)
			for _, b := range source {
				copies = append(copies, Block{
					Kind: Planned, CategoryID: b.CategoryID, Label: b.Label,
					StartsAt: b.StartsAt.AddDays(shift), EndsAt: b.EndsAt.AddDays(shift),
				})
			}
		}
		for i := range copies {
			b := &copies[i]
			var taken int64
			err := planned().Model(&Block{}).Where("starts_at < ? AND ends_at > ?", b.EndsAt, b.StartsAt).Count(&taken).Error
			if err != nil {
				return err
			}
			if taken > 0 {
				res.Skipped++
				continue
			}
			if err := tx.Omit(clause.Associations).Create(b).Error; err != nil {
				return blockError(err)
			}
			res.CreatedIDs = append(res.CreatedIDs, b.ID)
		}
		return nil
	})
	return res, err
}

// UndoCopy deletes the planned blocks a copy made. Ones deleted since, or not the caller's, are ignored.
func UndoCopy(ctx context.Context, ids []uint) error {
	if len(ids) == 0 || len(ids) > maxDeleteIDs {
		return apierr.Invalidf("between 1 and %d ids", maxDeleteIDs)
	}
	return database.From(ctx).Scopes(database.Owned(ctx)).
		Where("kind = ? AND id IN ?", Planned, ids).Delete(&Block{}).Error
}
