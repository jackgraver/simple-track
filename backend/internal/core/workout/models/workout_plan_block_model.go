package models

import (
	"time"

	"be-simpletracker/internal/database"
)

type BlockType string

const (
	BlockTypeMobility BlockType = "mobility"
	BlockTypeLifts    BlockType = "lifts"
	BlockTypeCardio   BlockType = "cardio"
)

func (t BlockType) Valid() bool {
	switch t {
	case BlockTypeMobility, BlockTypeLifts, BlockTypeCardio:
		return true
	}
	return false
}

type WorkoutPlanBlock struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	database.Owner
	WorkoutPlanID uint       `gorm:"not null" json:"workout_plan_id"`
	Position      int        `gorm:"not null" json:"position"`
	Type          BlockType  `gorm:"not null" json:"type"`
	Label         string     `gorm:"not null;default:''" json:"label"`
	MobilityItems []string   `gorm:"type:jsonb;serializer:json" json:"mobility_items,omitempty"`
	CardioType    *string    `json:"cardio_type,omitempty"`
	CardioMinutes *int       `json:"cardio_minutes,omitempty"`
	Frequency     Frequency  `json:"frequency" gorm:"embedded"`
	Exercises     []Exercise `json:"exercises,omitempty" gorm:"-"`
}

func (WorkoutPlanBlock) TableName() string {
	return "workout_plan_blocks"
}
