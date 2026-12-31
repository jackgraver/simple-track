package models

import (
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// LoggedExercise represents an exercise that was performed during a workout session
// It links an exercise to a workout log and contains the sets performed
type LoggedExercise struct {
	gorm.Model
	database.Owner
	// One live row per (log_block_id, exercise_id): idx_logged_exercises_block_exercise
	// (migration 0021). The tags mirror it for the SQLite module tests.
	WorkoutLogID uint        `json:"workout_log_id"`
	ExerciseID   uint        `json:"exercise_id" gorm:"uniqueIndex:idx_logged_exercises_block_exercise,where:deleted_at IS NULL"`
	LogBlockID   *uint       `json:"log_block_id" gorm:"uniqueIndex:idx_logged_exercises_block_exercise,where:deleted_at IS NULL"`
	Exercise     *Exercise   `json:"exercise"`
	Sets         []LoggedSet `json:"sets" gorm:"constraint:OnDelete:CASCADE;"`
	Notes        string      `json:"notes"`
	// LoggedBy is who logged it for the owner; nil when the owner did. Set by a trigger.
	LoggedBy      *uint     `json:"logged_by,omitempty" gorm:"<-:false"`
	PercentChange float32   `json:"percent_change" gorm:"-"`
	LogDate       clock.Day `json:"log_date,omitempty" gorm:"-"`
}

func (l LoggedExercise) TableName() string { return "logged_exercises" }

// LoggedSet represents a single set of an exercise performed during a workout
// Contains reps, weight, and weight setup information for tracking progression
type LoggedSet struct {
	gorm.Model
	database.Owner
	LoggedExerciseID uint `json:"logged_exercise_id"`
	// ClientID is a client-generated uuid that makes POST /workout/sets idempotent.
	// NULL for sets created before migration 0004 or through the legacy full-replace endpoint.
	// Unique per user (idx_logged_sets_client_id on (user_id, client_id), migration 0017).
	ClientID    *string `json:"client_id" gorm:"type:uuid"`
	Reps        uint    `json:"reps"`
	Weight      float32 `json:"weight"`
	WeightSetup string  `json:"weight_setup"`
	// LoggedBy is who logged it for the owner; nil when the owner did. Set by a trigger.
	LoggedBy *uint `json:"logged_by,omitempty" gorm:"<-:false"`
	// Side is "left" or "right" for a set logged on one side of a unilateral exercise,
	// nil for a bilateral set. A unilateral set number is a pair of rows, one per side.
	Side *string `json:"side" gorm:"type:text"`
	// PairID ties the two sides of one unilateral set number together: the client_id of the side
	// logged first, on both rows. Stored rather than derived from log order so deleting or moving
	// one side doesn't re-pair every later set. Nil on bilateral sets.
	PairID *string `json:"pair_id" gorm:"type:uuid"`
	// PlateSetup is the plates the set was lifted with (plate-loaded exercises only). Weight stays
	// the logged total and can differ from what the plates add up to (a typed override). NULL for
	// sets logged before migration 0029 and for other load types; clients then fall back to
	// parsing WeightSetup.
	PlateSetup *PlateSetup `json:"plate_setup" gorm:"type:jsonb;serializer:json"`
}

func (l LoggedSet) TableName() string { return "logged_sets" }

const (
	SideLeft  = "left"
	SideRight = "right"
)

// NormalizeSide returns side as stored ("left", "right" or nil for bilateral) and whether it was valid.
// An empty string means bilateral.
func NormalizeSide(side *string) (*string, bool) {
	if side == nil || *side == "" {
		return nil, true
	}
	switch *side {
	case SideLeft, SideRight:
		s := *side
		return &s, true
	}
	return nil, false
}

type ExerciseLoadType string

const (
	ExerciseLoadTypePlateLoadedWithBar    ExerciseLoadType = "plate_loaded_with_bar"
	ExerciseLoadTypePlateLoadedWithoutBar ExerciseLoadType = "plate_loaded_without_bar"
	ExerciseLoadTypePlateLoadedTotal      ExerciseLoadType = "plate_loaded_total"
	ExerciseLoadTypeWeightStack           ExerciseLoadType = "weight_stack"
	ExerciseLoadTypeFreeWeights           ExerciseLoadType = "free_weights"
)

func NormalizeExerciseLoadType(loadType ExerciseLoadType) ExerciseLoadType {
	switch loadType {
	case ExerciseLoadTypePlateLoadedWithoutBar, ExerciseLoadTypePlateLoadedTotal, ExerciseLoadTypeWeightStack, ExerciseLoadTypeFreeWeights:
		return loadType
	default:
		return ExerciseLoadTypePlateLoadedWithBar
	}
}

// Exercise represents a type of exercise that can be performed in workouts
// Can be associated with multiple workout plans via many-to-many relationship
type Exercise struct {
	gorm.Model
	database.Creator
	Name        string           `gorm:"uniqueIndex;not null" json:"name"`
	RepRollover uint             `json:"rep_rollover"`
	Cues        string           `json:"cues"`
	LoadType    ExerciseLoadType `gorm:"type:text;not null;default:plate_loaded_with_bar" json:"load_type"`
	// Unilateral exercises are logged one side at a time (see LoggedSet.Side).
	Unilateral bool `gorm:"not null;default:false" json:"unilateral"`
	// MachineSettings are the signed-in user's own machine positions for this exercise (seat 4,
	// pad 2, pulley top), shown on the logging screen. They live in exercise_settings, not on the
	// exercise: repositories fill this field for the caller (see workoutrepo.FillMachineSettings).
	MachineSettings []MachineSetting `gorm:"-" json:"machine_settings"`
	// BaseWeight and WeightStep are the caller's own too (exercise_settings). BaseWeight is what's
	// loaded before any plates; nil means the load type's default (45 with the bar, else 0).
	// WeightStep is the automatic increase and the +/- step; nil means the client's default, 5 lb.
	BaseWeight *float32 `gorm:"-" json:"base_weight"`
	WeightStep *float32 `gorm:"-" json:"weight_step"`
	// SetupNotes is the caller's own free text on setting the exercise up (exercise_settings), unlike
	// Cues, which everyone shares.
	SetupNotes string `gorm:"-" json:"setup_notes"`
	// CanEdit is true when the caller may change the shared exercise (its creator or the admin).
	CanEdit bool `gorm:"-" json:"can_edit"`
	// Score is the search rank (internal/search) when the list answers a text query.
	Score float64 `gorm:"-" json:"score,omitempty"`
	// Frequency is how often the exercise comes up in the plan it was loaded for (workout_plan_exercises).
	Frequency    *Frequency    `gorm:"-" json:"frequency,omitempty"`
	WorkoutPlans []WorkoutPlan `gorm:"many2many:workout_plan_exercises;" json:"workout_plans"`
}

// MachineSetting is one labelled machine position, e.g. {"label": "Seat", "value": "4"}.
type MachineSetting struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func (e Exercise) TableName() string { return "exercises" }

// ExerciseSetting is one user's personal data for a shared exercise: machine settings, base weight,
// weight step and setup notes.
// Unique per (user_id, exercise_id).
type ExerciseSetting struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	database.Owner
	ExerciseID      uint             `gorm:"not null"`
	MachineSettings []MachineSetting `gorm:"type:jsonb;serializer:json"`
	BaseWeight      *float32
	WeightStep      *float32
	SetupNotes      string `gorm:"not null;default:''"`
}

func (ExerciseSetting) TableName() string { return "exercise_settings" }

// Cardio represents cardiovascular exercise data for a workout session
// Stores duration and type of cardio activity performed
type Cardio struct {
	gorm.Model
	database.Owner
	WorkoutLogID uint   `json:"workout_log_id" gorm:"not null"`
	LogBlockID   *uint  `json:"log_block_id" gorm:"uniqueIndex:idx_cardios_log_block,where:deleted_at IS NULL"`
	Minutes      int    `json:"minutes"`
	Type         string `json:"type"`
	Notes        string `json:"notes"`
	// LoggedBy is who logged it for the owner; nil when the owner did. Set by a trigger.
	LoggedBy *uint `json:"logged_by,omitempty" gorm:"<-:false"`
}

func (c Cardio) TableName() string { return "cardios" }
