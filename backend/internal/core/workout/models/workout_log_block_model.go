package models

import (
	"time"

	"be-simpletracker/internal/database"
)

type WorkoutLogBlock struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	database.Owner
	WorkoutLogID       uint       `gorm:"not null" json:"workout_log_id"`
	PlanBlockID        *uint      `json:"plan_block_id"`
	Position           int        `gorm:"not null" json:"position"`
	Type               BlockType  `gorm:"not null" json:"type"`
	Label              string     `gorm:"not null;default:''" json:"label"`
	MobilityItems      []string   `gorm:"type:jsonb;serializer:json" json:"mobility_items,omitempty"`
	MobilityChecked    []string   `gorm:"type:jsonb;serializer:json" json:"mobility_checked,omitempty"`
	DoneAt             *time.Time `json:"done_at"`
	SkippedAt          *time.Time `json:"skipped_at"`
	SkippedExerciseIDs []uint     `gorm:"type:jsonb;serializer:json" json:"skipped_exercise_ids,omitempty"`
}

func (WorkoutLogBlock) TableName() string {
	return "workout_log_blocks"
}
