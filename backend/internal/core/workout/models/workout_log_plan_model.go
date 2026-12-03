package models

import (
	"time"

	"be-simpletracker/internal/database"
)

// A log with no rows uses its legacy workout_plan_id.
type WorkoutLogPlan struct {
	database.Owner
	WorkoutLogID  uint      `json:"workout_log_id" gorm:"primaryKey"`
	WorkoutPlanID uint      `json:"workout_plan_id" gorm:"primaryKey"`
	Position      int       `json:"position" gorm:"not null"`
	CreatedAt     time.Time `json:"created_at"`
}

func (WorkoutLogPlan) TableName() string { return "workout_log_plans" }
