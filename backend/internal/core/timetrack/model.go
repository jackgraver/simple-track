// Package timetrack is time tracking: blocks of time the user planned and blocks they logged, in
// their own categories. The two layers are separate, so logging never changes the plan.
package timetrack

import (
	"time"

	"be-simpletracker/internal/database"
)

type Kind string

const (
	Planned Kind = "planned"
	Actual  Kind = "actual"
)

// Category is archived rather than deleted, so the time logged under it keeps its name.
type Category struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
	database.Owner
	Name string `json:"name"`
	// Color is a chart colour, 1 to 5, or 0 for grey.
	Color    int  `json:"color"`
	Archived bool `json:"archived"`
}

func (Category) TableName() string { return "time_categories" }

// Block is a stretch of time in one layer. Blocks of a layer never overlap (migration 0066).
type Block struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
	database.Owner
	Kind       Kind     `json:"kind"`
	CategoryID uint     `json:"category_id"`
	Label      string   `json:"label"`
	StartsAt   WallTime `json:"starts_at"`
	EndsAt     WallTime `json:"ends_at"`
	// PlannedBlockID is the planned block a logged one fulfilled.
	PlannedBlockID *uint `json:"planned_block_id"`
}

func (Block) TableName() string { return "time_blocks" }
