// Package engine turns a week of raw facts into a progress Summary. It is pure: no database, no
// clock, everything arrives through Input.
package engine

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
)

// EngineVersion is bumped when a Summary's meaning changes, so stored snapshots can be told apart.
const EngineVersion = 1

// DailyFacts is everything known about one calendar day. Nil means "not logged".
type DailyFacts struct {
	Date          clock.Day `json:"date"`
	WeightLbs     *float64  `json:"weight_lbs"`
	Steps         *int      `json:"steps"`
	CardioMinutes int       `json:"cardio_minutes"`
	KcalLogged    *float64  `json:"kcal_logged"`
	ProteinLogged *float64  `json:"protein_logged"`
	KcalTarget    *float64  `json:"kcal_target"`
	ProteinTarget *float64  `json:"protein_target"`
	Sessions      int       `json:"sessions"`
}

// Set is one working set, already reduced by SetsForProgression.
type Set struct {
	WeightLbs float64 `json:"weight_lbs"`
	Reps      int     `json:"reps"`
}

// LiftSession is one exercise in one workout.
type LiftSession struct {
	ExerciseID uint      `json:"exercise_id"`
	Date       clock.Day `json:"date"`
	Sets       []Set     `json:"sets"`
}

// Facts is the raw material: contiguous days (oldest first) and every lift session of the goal
// exercises, however old.
type Facts struct {
	Days  []DailyFacts  `json:"days"`
	Lifts []LiftSession `json:"lifts"`
}

// Goal is a lift goal with its exercise's name. Only sets from SetOn count towards achieving it.
type Goal struct {
	ID           uint      `json:"id"`
	ExerciseID   uint      `json:"exercise_id"`
	ExerciseName string    `json:"exercise_name"`
	WeightLbs    float64   `json:"weight_lbs"`
	Reps         int       `json:"reps"`
	SetOn        clock.Day `json:"set_on"`
}

// Input is one week to summarise. Phase and Habits are the ones in force during that week.
type Input struct {
	Facts      Facts
	WeekStart  clock.Day
	Today      clock.Day
	Phase      *models.Phase
	Goals      []Goal
	Habits     *models.HabitTarget
	DietRating *int
}

// Summary is the API contract of a gym week.
type Summary struct {
	WeekStart     clock.Day     `json:"week_start"`
	WeekEnd       clock.Day     `json:"week_end"`
	EngineVersion int           `json:"engine_version"`
	Phase         *PhaseInfo    `json:"phase"`
	Weight        WeightSummary `json:"weight"`
	Lifts         []LiftSummary `json:"lifts"`
	Week          WeekSummary   `json:"week"`
	Highlights    []Highlight   `json:"highlights"`
	Signals       []Signal      `json:"signals"`
}

type PhaseInfo struct {
	Kind            string    `json:"kind"`
	StartedOn       clock.Day `json:"started_on"`
	WeekNumber      int       `json:"week_number"`
	TargetRateLbs   float64   `json:"target_rate_lbs"`
	TargetWeightLbs *float64  `json:"target_weight_lbs"`
	StrengthGoal    string    `json:"strength_goal"`
}

type WeightSummary struct {
	TrendLbs       *float64      `json:"trend_lbs"`
	RateLbsPerWeek *float64      `json:"rate_lbs_per_week"`
	WeighIns       int           `json:"weigh_ins"`
	LowConfidence  bool          `json:"low_confidence"`
	OnPace         *bool         `json:"on_pace"`
	Band           *RateBand     `json:"band"`
	FinishEstimate *clock.Day    `json:"finish_estimate"`
	Series         []WeightPoint `json:"series"`
}

// RateBand is the weekly rate range that counts as on pace.
type RateBand struct {
	Min float64 `json:"min_lbs_per_week"`
	Max float64 `json:"max_lbs_per_week"`
}

type WeightPoint struct {
	Date   clock.Day `json:"date"`
	Weight *float64  `json:"weight"`
	Trend  *float64  `json:"trend"`
}

type LiftSummary struct {
	GoalID        uint     `json:"goal_id"`
	ExerciseID    uint     `json:"exercise_id"`
	ExerciseName  string   `json:"exercise_name"`
	GoalWeight    float64  `json:"goal_weight"`
	GoalReps      int      `json:"goal_reps"`
	GoalE1RM      float64  `json:"goal_e1rm"`
	Best          *BestSet `json:"best"`
	PercentOfGoal *float64 `json:"percent_of_goal"`
	// BodyweightRatio is the best e1RM over the current weight trend.
	BodyweightRatio *float64 `json:"bodyweight_ratio"`
	// E1RMPerWeek is the fitted e1RM trend; ProjectedOn is when it reaches the goal (not in a cut).
	E1RMPerWeek     *float64    `json:"e1rm_per_week"`
	ProjectedOn     *clock.Day  `json:"projected_on"`
	Achieved        bool        `json:"achieved"`
	AchievedOn      *clock.Day  `json:"achieved_on"`
	Stalled         bool        `json:"stalled"`
	Holding         bool        `json:"holding"`
	TrainedThisWeek bool        `json:"trained_this_week"`
	Series          []LiftPoint `json:"series"`
}

// BestSet is the highest-e1RM set of the last 28 days.
type BestSet struct {
	Weight float64   `json:"weight"`
	Reps   int       `json:"reps"`
	E1RM   float64   `json:"e1rm"`
	Date   clock.Day `json:"date"`
}

type LiftPoint struct {
	Date    clock.Day `json:"date"`
	E1RM    float64   `json:"e1rm"`
	Percent float64   `json:"percent"`
	// BodyweightRatio is nil when there is no weight trend on that day.
	BodyweightRatio *float64 `json:"bodyweight_ratio"`
}

type WeekSummary struct {
	Sessions        int         `json:"sessions"`
	SessionsTarget  *int        `json:"sessions_target"`
	StepsAvg        *float64    `json:"steps_avg"`
	StepsDaysLogged int         `json:"steps_days_logged"`
	StepsTarget     *int        `json:"steps_target"`
	CardioMinutes   int         `json:"cardio_minutes"`
	CardioTarget    *int        `json:"cardio_target"`
	Diet            DietSummary `json:"diet"`
}

type DietSummary struct {
	CompleteDays  int      `json:"complete_days"`
	DaysElapsed   int      `json:"days_elapsed"`
	KcalAvg       *float64 `json:"kcal_avg"`
	ProteinAvg    *float64 `json:"protein_avg"`
	KcalTarget    *float64 `json:"kcal_target"`
	ProteinTarget *float64 `json:"protein_target"`
	Enough        bool     `json:"enough"`
	Rating        *int     `json:"rating"`
}

type Highlight struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Signal kinds.
const (
	SignalWeightOffPace      = "weight_off_pace"
	SignalLiftStalled        = "lift_stalled"
	SignalStepsBelow         = "steps_below"
	SignalCardioBelow        = "cardio_below"
	SignalSessionsBelow      = "sessions_below"
	SignalDietAdherence      = "diet_adherence"
	SignalDietNotEnoughData  = "diet_not_enough_data"
	SignalPhaseTargetReached = "phase_target_reached"
)

// Action kinds.
const (
	ActionCalories     = "calories"
	ActionStepsTarget  = "steps_target"
	ActionCardioTarget = "cardio_target"
	ActionEndPhase     = "end_phase"
	ActionStartPhase   = "start_phase"
)

type Signal struct {
	Kind     string   `json:"kind"`
	Title    string   `json:"title"`
	Evidence []string `json:"evidence"`
	Actions  []Action `json:"actions"`
}

// Action is a one-tap change the user can apply. Params are the arguments of the action kind:
// calories {delta_kcal}, steps_target {steps_per_day}, cardio_target {minutes_per_week},
// start_phase {kind}.
type Action struct {
	Kind   string         `json:"kind"`
	Label  string         `json:"label"`
	Params map[string]any `json:"params"`
	Reason string         `json:"reason"`
}
