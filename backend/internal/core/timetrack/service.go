package timetrack

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/optional"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxNameLen   = 40
	maxLabelLen  = 200
	maxColor     = 5
	maxRangeDays = 62
)

var (
	ErrOverlap       = apierr.New(http.StatusConflict, "that overlaps another block")
	ErrDuplicateName = apierr.New(http.StatusConflict, "you already have a category with that name")
)

// CategoryInput is the body of a create or an edit; omitted fields are left alone on edit.
type CategoryInput struct {
	Name     optional.Field[string] `json:"name"`
	Color    optional.Field[int]    `json:"color"`
	Archived optional.Field[bool]   `json:"archived"`
}

// BlockInput is a whole block: an edit replaces every field but Kind, which can't change.
type BlockInput struct {
	Kind           Kind     `json:"kind"`
	CategoryID     uint     `json:"category_id"`
	Label          string   `json:"label"`
	StartsAt       WallTime `json:"starts_at"`
	EndsAt         WallTime `json:"ends_at"`
	PlannedBlockID *uint    `json:"planned_block_id"`
}

func ListCategories(ctx context.Context) ([]Category, error) {
	rows := []Category{}
	err := database.From(ctx).Scopes(database.Owned(ctx)).Order("id").Find(&rows).Error
	return rows, err
}

func CreateCategory(ctx context.Context, in CategoryInput) (*Category, error) {
	if !in.Name.Set {
		return nil, apierr.Invalid("name is required")
	}
	var c Category
	if err := applyCategory(&c, in); err != nil {
		return nil, err
	}
	if err := database.From(ctx).Omit(clause.Associations).Create(&c).Error; err != nil {
		return nil, categoryError(err)
	}
	return &c, nil
}

func UpdateCategory(ctx context.Context, id uint, in CategoryInput) (*Category, error) {
	db := database.From(ctx)
	var c Category
	if err := db.Scopes(database.Owned(ctx)).First(&c, id).Error; err != nil {
		return nil, err
	}
	if err := applyCategory(&c, in); err != nil {
		return nil, err
	}
	err := db.Scopes(database.Owned(ctx)).Model(&c).Omit(clause.Associations).
		Select("Name", "Color", "Archived").Updates(&c).Error
	if err != nil {
		return nil, categoryError(err)
	}
	return &c, nil
}

func categoryError(err error) error {
	if database.IsUniqueViolation(err) {
		return ErrDuplicateName
	}
	return err
}

func applyCategory(c *Category, in CategoryInput) error {
	if in.Name.Set {
		if in.Name.Value != nil {
			c.Name = strings.Join(strings.Fields(*in.Name.Value), " ")
		} else {
			c.Name = ""
		}
		if c.Name == "" {
			return apierr.Invalid("name is required")
		}
		if utf8.RuneCountInString(c.Name) > maxNameLen {
			return apierr.Invalidf("name can be at most %d characters", maxNameLen)
		}
	}
	if in.Color.Value != nil {
		if *in.Color.Value < 0 || *in.Color.Value > maxColor {
			return apierr.Invalidf("color must be 0 to %d", maxColor)
		}
		c.Color = *in.Color.Value
	}
	if in.Archived.Value != nil {
		c.Archived = *in.Archived.Value
	}
	return nil
}

// ListBlocks returns both layers' blocks that touch the days from..to, in time order. One that
// crosses the start of a day (sleep) is in both days.
func ListBlocks(ctx context.Context, from, to clock.Day) ([]Block, error) {
	if to.Before(from) {
		return nil, apierr.Invalid("to must not be before from")
	}
	if to.DaysSince(from) >= maxRangeDays {
		return nil, apierr.Invalidf("at most %d days at a time", maxRangeDays)
	}
	rows := []Block{}
	err := database.From(ctx).Scopes(database.Owned(ctx)).
		Where("starts_at < ? AND ends_at > ?", DayStart(to.AddDays(1)), DayStart(from)).
		Order("starts_at, id").Find(&rows).Error
	return rows, err
}

func CreateBlock(ctx context.Context, in BlockInput) (*Block, error) {
	if in.Kind != Planned && in.Kind != Actual {
		return nil, apierr.Invalid("kind must be planned or actual")
	}
	b := Block{Kind: in.Kind}
	if err := applyBlock(ctx, &b, in); err != nil {
		return nil, err
	}
	if err := database.From(ctx).Omit(clause.Associations).Create(&b).Error; err != nil {
		return nil, blockError(err)
	}
	return &b, nil
}

func UpdateBlock(ctx context.Context, id uint, in BlockInput) (*Block, error) {
	db := database.From(ctx)
	var b Block
	if err := db.Scopes(database.Owned(ctx)).First(&b, id).Error; err != nil {
		return nil, err
	}
	if err := applyBlock(ctx, &b, in); err != nil {
		return nil, err
	}
	err := db.Scopes(database.Owned(ctx)).Model(&b).Omit(clause.Associations).
		Select("CategoryID", "Label", "StartsAt", "EndsAt", "PlannedBlockID").Updates(&b).Error
	if err != nil {
		return nil, blockError(err)
	}
	return &b, nil
}

// DeleteBlock removes a block. Logged blocks that fulfilled a deleted plan stay, without the link.
func DeleteBlock(ctx context.Context, id uint) error {
	return database.Affected(database.From(ctx).Scopes(database.Owned(ctx)).Delete(&Block{}, id))
}

func applyBlock(ctx context.Context, b *Block, in BlockInput) error {
	label := strings.TrimSpace(in.Label)
	if utf8.RuneCountInString(label) > maxLabelLen {
		return apierr.Invalidf("label can be at most %d characters", maxLabelLen)
	}
	if in.StartsAt.IsZero() || in.EndsAt.IsZero() {
		return apierr.Invalid("starts_at and ends_at are required")
	}
	if length := in.EndsAt.Sub(in.StartsAt); length <= 0 || length > 24*time.Hour {
		return apierr.Invalid("a block must end after it starts, within 24 hours")
	}
	b.CategoryID, b.Label, b.StartsAt, b.EndsAt, b.PlannedBlockID = in.CategoryID, label, in.StartsAt, in.EndsAt, in.PlannedBlockID

	db := database.From(ctx)
	if err := db.Scopes(database.Owned(ctx)).Select("id").First(&Category{}, "id = ?", b.CategoryID).Error; err != nil {
		return orInvalid(err, "pick a category")
	}
	if b.PlannedBlockID != nil {
		if b.Kind != Actual {
			return apierr.Invalid("only a logged block can fulfil a planned one")
		}
		err := db.Scopes(database.Owned(ctx)).Select("id").
			First(&Block{}, "id = ? AND kind = ?", *b.PlannedBlockID, Planned).Error
		if err != nil {
			return orInvalid(err, "that planned block is gone")
		}
	}
	var other Block
	err := db.Scopes(database.Owned(ctx)).
		Where("kind = ? AND id <> ? AND starts_at < ? AND ends_at > ?", b.Kind, b.ID, b.EndsAt, b.StartsAt).
		Order("starts_at").First(&other).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrOverlap
}

func orInvalid(err error, msg string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apierr.Invalid(msg)
	}
	return err
}

// blockError covers two requests writing overlapping blocks at once, which only the database sees.
func blockError(err error) error {
	if database.IsExclusionViolation(err) {
		return ErrOverlap
	}
	return err
}
