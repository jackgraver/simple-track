package models

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// WorkoutLog represents a single workout session on a specific date
// Contains the exercises performed, sets logged, and optional cardio activity
type WorkoutLog struct {
	gorm.Model
	database.Owner
	Date          clock.Day         `json:"date" gorm:"type:date"`
	WorkoutPlanID *uint             `json:"workout_plan_id"`
	WorkoutPlan   *WorkoutPlan      `json:"workout_plan" gorm:"foreignKey:WorkoutPlanID"`
	WorkoutPlans  []WorkoutPlan     `json:"workout_plans" gorm:"-"`
	Blocks        []WorkoutLogBlock `json:"blocks" gorm:"constraint:OnDelete:CASCADE;"`
	Exercises     []LoggedExercise  `json:"exercises" gorm:"constraint:OnDelete:CASCADE;"`
	Cardio        *Cardio           `json:"cardio" gorm:"constraint:OnDelete:CASCADE;"`
	Cardios       []Cardio          `json:"cardios" gorm:"foreignKey:WorkoutLogID"`
}

func (w WorkoutLog) TableName() string { return "workout_logs" }
