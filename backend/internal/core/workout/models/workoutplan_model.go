package models

import (
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// WorkoutPlan represents a workout plan containing a collection of exercises
// that can be assigned to workout logs for tracking training sessions
type WorkoutPlan struct {
	gorm.Model
	database.Owner
	Name             string             `json:"name"`
	WorkoutProgramID *uint              `json:"workout_program_id"`
	WorkoutProgram   *WorkoutProgram    `json:"workout_program,omitempty" gorm:"foreignKey:WorkoutProgramID"`
	DayOfWeek        *int               `json:"day_of_week,omitempty"` // Legacy primary assignment; use AssignedDays for schedules.
	ScheduleKind     ScheduleKind       `json:"schedule_kind" gorm:"not null;default:weekly"`
	ScheduleEvery    int                `json:"schedule_every" gorm:"not null;default:1"`
	ScheduleAnchor   *clock.Day         `json:"schedule_anchor" gorm:"type:date"`
	Blocks           []WorkoutPlanBlock `json:"blocks" gorm:"foreignKey:WorkoutPlanID"`
	Exercises        []Exercise         `gorm:"many2many:workout_plan_exercises;" json:"exercises"`
	AssignedDays     []int              `json:"assigned_days" gorm:"-"`
	AssignedAt       map[int]time.Time  `json:"assigned_at" gorm:"-"`
}

type ScheduleKind string

const (
	ScheduleWeekly     ScheduleKind = "weekly"
	ScheduleEveryNDays ScheduleKind = "every_n_days"
	ScheduleMonthly    ScheduleKind = "monthly"
)

// TableName sets the gorm table name.
func (w WorkoutPlan) TableName() string {
	return "workout_plans"
}
