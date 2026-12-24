package models

import (
	"encoding/json"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// Settings is one row per user, created on first save; until then DefaultSettings apply.
type Settings struct {
	database.Owner
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
	WeekStartsOn int       `json:"week_starts_on"`
	Timezone     string    `json:"timezone"`
	Saved        bool      `json:"saved" gorm:"-"`
}

func (Settings) TableName() string { return "progress_settings" }

// Location is the user's timezone, UTC when it doesn't load.
func (s Settings) Location() *time.Location {
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// Today is the current day in the user's timezone.
func (s Settings) Today() clock.Day {
	return clock.DayOf(clock.Now().In(s.Location()))
}

// WeekStart is the first day of the gym week that contains d.
func (s Settings) WeekStart(d clock.Day) clock.Day {
	back := (int(d.Weekday()) - s.WeekStartsOn + 7) % 7
	return d.AddDays(-back)
}

// Phase is a cut, gain or maintain block. At most one is active (no ended_on) per user.
type Phase struct {
	gorm.Model
	database.Owner
	Kind            string     `json:"kind"`
	StartedOn       clock.Day  `json:"started_on"`
	EndedOn         *clock.Day `json:"ended_on"`
	TargetRateLbs   float64    `json:"target_rate_lbs"`
	TargetWeightLbs *float64   `json:"target_weight_lbs"`
	StrengthGoal    *string    `json:"strength_goal"`
	Note            string     `json:"note"`
	Reason          string     `json:"reason"`
	EndReason       string     `json:"end_reason"`
}

func (Phase) TableName() string { return "phases" }

// Strength goals of a phase: how much a lift may give while the weight moves.
const (
	StrengthAcceptLoss = "accept_loss"
	StrengthHold       = "hold"
	StrengthProgress   = "progress"
)

// Strength is the phase's strength goal, or its kind's default: hold on a cut, progress otherwise.
func (p Phase) Strength() string {
	if p.StrengthGoal != nil {
		return *p.StrengthGoal
	}
	if p.Kind == "cut" {
		return StrengthHold
	}
	return StrengthProgress
}

// LiftGoal is a weight × reps target on one exercise; one live goal per exercise.
type LiftGoal struct {
	gorm.Model
	database.Owner
	ExerciseID uint    `json:"exercise_id"`
	WeightLbs  float64 `json:"weight_lbs"`
	Reps       int     `json:"reps"`
	Position   int     `json:"position"`
	Note       string  `json:"note"`
}

func (LiftGoal) TableName() string { return "lift_goals" }

// HabitTarget is a version of the user's habit targets, in force from EffectiveFrom until the
// next version. A nil target means none.
type HabitTarget struct {
	gorm.Model
	database.Owner
	EffectiveFrom        clock.Day `json:"effective_from"`
	StepsPerDay          *int      `json:"steps_per_day"`
	CardioMinutesPerWeek *int      `json:"cardio_minutes_per_week"`
	SessionsPerWeek      *int      `json:"sessions_per_week"`
	Reason               string    `json:"reason"`
}

func (HabitTarget) TableName() string { return "habit_targets" }

// WeekNote is the user's own view of a gym week, keyed by the week's first day.
type WeekNote struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	database.Owner
	WeekStart  clock.Day `json:"week_start"`
	DietRating *int      `json:"diet_rating"`
	Note       string    `json:"note"`
}

func (WeekNote) TableName() string { return "week_notes" }

// Action is a change made from a dashboard quick action. Summary says what changed; WeekStart is
// the week whose signal prompted it, when known.
type Action struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`
	database.Owner
	Kind      string          `json:"kind"`
	Params    json.RawMessage `json:"params" gorm:"type:jsonb"`
	Reason    string          `json:"reason"`
	WeekStart *clock.Day      `json:"week_start"`
	Summary   string          `json:"summary"`
}

func (Action) TableName() string { return "progress_actions" }
