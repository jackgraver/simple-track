package steps

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// StepLog is one step count per day per user (unique on (user_id, date), migration 0013).
type StepLog struct {
	gorm.Model
	database.Owner
	Date  clock.Day `json:"date" gorm:"not null"`
	Steps int       `json:"steps" gorm:"not null"`
	// LoggedBy is who logged it for the owner; nil when the owner did. Set by a trigger.
	LoggedBy *uint `json:"logged_by,omitempty" gorm:"<-:false"`
}

func (StepLog) TableName() string { return "step_logs" }
