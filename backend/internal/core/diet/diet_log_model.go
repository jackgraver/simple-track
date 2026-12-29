package diet

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// DietDay represents a day in the diet plan
type DietDay struct {
	gorm.Model
	database.Owner
	Date         clock.Day     `json:"date" gorm:"not null"`
	PlanID       uint          `json:"plan_id"`
	Plan         Plan          `gorm:"foreignKey:PlanID" json:"plan"`
	PlannedMeals []PlannedMeal `gorm:"foreignKey:DayID" json:"plannedMeals"`
	Logs         []DayLog      `gorm:"foreignKey:DayID" json:"loggedMeals"`
}

func (d DietDay) TableName() string { return "days" }

// DayLog represents a logged meal for a day
type DayLog struct {
	gorm.Model
	database.Owner
	DayID  uint `json:"day_id" gorm:"not null"`
	MealID uint `json:"meal_id" gorm:"not null"`
	Meal   Meal `json:"meal"`
	// PlannedMealID is the planned meal this was logged from, if any.
	PlannedMealID *uint `json:"planned_meal_id,omitempty"`
	// LoggedBy is who logged it for the owner; nil when the owner did. Set by a trigger.
	LoggedBy *uint `json:"logged_by,omitempty" gorm:"<-:false"`
	// Edited: the logged items differ from the planned meal's. Filled when a day loads, not stored.
	Edited bool `json:"edited,omitempty" gorm:"-"`
}

func (d DayLog) TableName() string { return "day_logs" }
