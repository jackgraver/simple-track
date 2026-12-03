package models

import (
	"be-simpletracker/internal/database"
	"time"

	"gorm.io/gorm"
)

// WorkoutLog represents a single workout session on a specific date
// Contains the exercises performed, sets logged, and optional cardio activity
type WorkoutLog struct {
	gorm.Model
	database.Owner
	Date                time.Time         `json:"date"`
	WorkoutPlanID       *uint             `json:"workout_plan_id"`
	WorkoutPlan         *WorkoutPlan      `json:"workout_plan" gorm:"foreignKey:WorkoutPlanID"`
	Blocks              []WorkoutLogBlock `json:"blocks" gorm:"constraint:OnDelete:CASCADE;"`
	Exercises           []LoggedExercise  `json:"exercises" gorm:"constraint:OnDelete:CASCADE;"`
	Cardio              *Cardio           `json:"cardio" gorm:"constraint:OnDelete:CASCADE;"`
	Cardios             []Cardio          `json:"cardios" gorm:"foreignKey:WorkoutLogID"`
	PreMobilityChecked  []string          `json:"pre_mobility_checked,omitempty" gorm:"type:jsonb;serializer:json"`
	PostMobilityChecked []string          `json:"post_mobility_checked,omitempty" gorm:"type:jsonb;serializer:json"`
}

func (w WorkoutLog) TableName() string { return "workout_logs" }
