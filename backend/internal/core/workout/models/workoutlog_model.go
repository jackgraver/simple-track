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
	Date                time.Time        `json:"date"`
	WorkoutPlanID       *uint            `json:"workout_plan_id"`
	WorkoutPlan         *WorkoutPlan     `json:"workout_plan" gorm:"foreignKey:WorkoutPlanID"`
	Exercises           []LoggedExercise `json:"exercises" gorm:"constraint:OnDelete:CASCADE;"`
	Cardio              *Cardio          `json:"cardio" gorm:"constraint:OnDelete:CASCADE;"`
	PreMobilityChecked  []string         `json:"pre_mobility_checked,omitempty" gorm:"type:jsonb;serializer:json"`
	PostMobilityChecked []string         `json:"post_mobility_checked,omitempty" gorm:"type:jsonb;serializer:json"`
	// CompletedAt stamps the day as finished (nil while open); see services.CompleteDay.
	CompletedAt *time.Time `json:"completed_at"`
	// SkippedSteps are step keys marked "won't do today" (lift-<exercise id>, cardio, warmup, cooldown).
	SkippedSteps []string `json:"skipped_steps" gorm:"type:jsonb;serializer:json"`
}

func (w WorkoutLog) TableName() string { return "workout_logs" }
