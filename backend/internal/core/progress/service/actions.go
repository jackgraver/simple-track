package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	diet "be-simpletracker/internal/core/diet"
	dietrepo "be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/database"
)

const (
	ActionCalories    = "calories"
	ActionSteps       = "steps_target"
	ActionCardio      = "cardio_target"
	ActionEndPhase    = "end_phase"
	ActionStartPhase  = "start_phase"
	maxActionKcal     = 2000
	maxReasonLength   = 500
	maxHabitTargetVal = 100000
)

var defaultPhaseRates = map[string]float64{"cut": -0.75, "gain": 0.25, "maintain": 0}

type ActionInput struct {
	Kind      string          `json:"kind"`
	Params    json.RawMessage `json:"params"`
	Reason    string          `json:"reason"`
	WeekStart *clock.Day      `json:"week_start"`
}

type ActionResult struct {
	Action models.Action `json:"action"`
	Change ChangeItem    `json:"change"`
}

// ApplyAction validates a quick action, applies its change as of today in the user's timezone and
// records it.
func ApplyAction(ctx context.Context, in ActionInput) (*ActionResult, error) {
	reason := strings.TrimSpace(in.Reason)
	if len(reason) > maxReasonLength {
		return nil, apierr.Invalid("reason is too long")
	}
	settings, err := GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	if in.WeekStart != nil {
		if settings.WeekStart(*in.WeekStart) != *in.WeekStart {
			return nil, apierr.Invalid("week_start " + in.WeekStart.String() + " is not the first day of a week")
		}
		if in.WeekStart.After(settings.Today()) {
			return nil, apierr.Invalid("week_start " + in.WeekStart.String() + " hasn't started yet")
		}
	}

	var params any
	var summary string
	switch in.Kind {
	case ActionCalories:
		var p struct {
			DeltaKcal *int `json:"delta_kcal"`
		}
		if err = decodeParams(in.Params, &p); err == nil {
			params = p
			summary, err = applyCalories(ctx, settings, p.DeltaKcal, reason)
		}
	case ActionSteps, ActionCardio:
		summary, params, err = applyHabit(ctx, settings, in, reason)
	case ActionEndPhase:
		var p struct{}
		if err = decodeParams(in.Params, &p); err == nil {
			params = p
			summary, err = applyEndPhase(ctx, settings, reason)
		}
	case ActionStartPhase:
		summary, params, err = applyStartPhase(ctx, in, reason)
	default:
		err = apierr.Invalid("unknown action kind")
	}
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	row := models.Action{Kind: in.Kind, Params: raw, Reason: reason, WeekStart: in.WeekStart, Summary: summary, CreatedAt: clock.Now()}
	if err := database.CreateInSavepoint(database.From(ctx), &row); err != nil {
		return nil, err
	}
	return &ActionResult{Action: row, Change: actionChange(settings, row)}, nil
}

func decodeParams(raw json.RawMessage, into any) error {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return apierr.Invalid("invalid params")
	}
	return nil
}

// CaloriePreview is the diet targets before and after a calorie action.
type CaloriePreview struct {
	Before DietTargets `json:"before"`
	After  DietTargets `json:"after"`
}

// PreviewCalories is what a calorie action of delta kcal would do now, or the error it would be
// refused with.
func PreviewCalories(ctx context.Context, delta int) (*CaloriePreview, error) {
	settings, err := GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	return calorieShift(ctx, settings, delta)
}

func calorieShift(ctx context.Context, settings models.Settings, delta int) (*CaloriePreview, error) {
	if delta == 0 || delta < -maxActionKcal || delta > maxActionKcal {
		return nil, apierr.Invalid("delta_kcal must be a non-zero whole number between -2000 and 2000")
	}
	cur, err := diet.PlanInForce(ctx, settings.Today())
	if err != nil {
		return nil, err
	}
	before := DietTargets{
		Calories: float64(cur.Calories), Protein: float64(cur.Protein), Fiber: float64(cur.Fiber),
		Carbs: float64(cur.Carbs), Fat: float64(cur.Fat),
	}
	after, err := ShiftCaloriesInRanges(before, float64(delta), settings.MacroRanges)
	if err != nil {
		return nil, err
	}
	return &CaloriePreview{Before: before, After: after}, nil
}

func applyCalories(ctx context.Context, settings models.Settings, delta *int, reason string) (string, error) {
	if delta == nil {
		return "", apierr.Invalid("delta_kcal is required")
	}
	shift, err := calorieShift(ctx, settings, *delta)
	if err != nil {
		return "", err
	}
	next := shift.After
	_, err = diet.SavePlanVersion(ctx, settings.Today(), dietrepo.PlanMacros{
		Calories: float32(next.Calories), Protein: float32(next.Protein), Fiber: float32(next.Fiber),
		Carbs: float32(next.Carbs), Fat: float32(next.Fat),
	}, reason)
	if err != nil {
		return "", err
	}
	return "Calories " + fmtNum(shift.Before.Calories) + " → " + fmtNum(next.Calories), nil
}

func applyHabit(ctx context.Context, settings models.Settings, in ActionInput, reason string) (string, any, error) {
	cur, err := habitsInForce(ctx, settings.Today())
	if err != nil {
		return "", nil, err
	}
	next := HabitTargetInput{Reason: reason}
	if cur != nil {
		next.StepsPerDay, next.CardioMinutesPerWeek, next.SessionsPerWeek = cur.StepsPerDay, cur.CardioMinutesPerWeek, cur.SessionsPerWeek
	}
	var params any
	var summary string
	if in.Kind == ActionSteps {
		var p struct {
			StepsPerDay *int `json:"steps_per_day"`
		}
		if err := decodeParams(in.Params, &p); err != nil {
			return "", nil, err
		}
		if p.StepsPerDay == nil || *p.StepsPerDay <= 0 || *p.StepsPerDay > maxHabitTargetVal {
			return "", nil, apierr.Invalid("steps_per_day must be between 1 and 100000")
		}
		if sameInt(next.StepsPerDay, *p.StepsPerDay) {
			return "", nil, conflict("steps target is already " + fmtNum(float64(*p.StepsPerDay)))
		}
		summary = "Steps target " + fmtTarget(next.StepsPerDay, "/day", *p.StepsPerDay)
		next.StepsPerDay, params = p.StepsPerDay, p
	} else {
		var p struct {
			MinutesPerWeek *int `json:"minutes_per_week"`
		}
		if err := decodeParams(in.Params, &p); err != nil {
			return "", nil, err
		}
		if p.MinutesPerWeek == nil || *p.MinutesPerWeek < 0 || *p.MinutesPerWeek > maxHabitTargetVal {
			return "", nil, apierr.Invalid("minutes_per_week must be between 0 and 100000")
		}
		if sameInt(next.CardioMinutesPerWeek, *p.MinutesPerWeek) {
			return "", nil, conflict("cardio target is already " + fmtNum(float64(*p.MinutesPerWeek)) + " min/week")
		}
		summary = "Cardio target " + fmtTarget(next.CardioMinutesPerWeek, " min/week", *p.MinutesPerWeek)
		next.CardioMinutesPerWeek, params = p.MinutesPerWeek, p
	}
	if _, err := SaveHabitTargets(ctx, next); err != nil {
		return "", nil, err
	}
	return summary, params, nil
}

func applyEndPhase(ctx context.Context, settings models.Settings, reason string) (string, error) {
	active, err := activePhase(ctx)
	if err != nil {
		return "", err
	}
	if active == nil {
		return "", conflict("there is no active phase to end")
	}
	if settings.Today().Before(active.StartedOn) {
		return "", conflict("the active phase hasn't started yet")
	}
	if _, err := EndPhase(ctx, active.ID, settings.Today(), reason); err != nil {
		return "", err
	}
	return "Ended " + active.Kind, nil
}

func applyStartPhase(ctx context.Context, in ActionInput, reason string) (string, any, error) {
	var p struct {
		Kind          string   `json:"kind"`
		TargetRateLbs *float64 `json:"target_rate_lbs"`
	}
	if err := decodeParams(in.Params, &p); err != nil {
		return "", nil, err
	}
	def, ok := defaultPhaseRates[p.Kind]
	if !ok {
		return "", nil, apierr.Invalid("kind must be cut, gain or maintain")
	}
	if p.TargetRateLbs == nil {
		p.TargetRateLbs = &def
	}
	active, err := activePhase(ctx)
	if err != nil {
		return "", nil, err
	}
	settings, err := GetSettings(ctx)
	if err != nil {
		return "", nil, err
	}
	if active != nil && !active.StartedOn.Before(settings.Today()) {
		return "", nil, conflict("the active phase started today; end or edit it instead")
	}
	if _, err := StartPhase(ctx, PhaseInput{Kind: &p.Kind, TargetRateLbs: p.TargetRateLbs, Reason: &reason}); err != nil {
		return "", nil, err
	}
	return phaseStartText(p.Kind, *p.TargetRateLbs), p, nil
}

func activePhase(ctx context.Context) (*models.Phase, error) {
	phases, err := ListPhases(ctx)
	if err != nil {
		return nil, err
	}
	for i := range phases {
		if phases[i].EndedOn == nil {
			return &phases[i], nil
		}
	}
	return nil, nil
}

func phaseStartText(kind string, rate float64) string {
	if rate == 0 {
		return "Started " + kind
	}
	return fmt.Sprintf("Started %s (%+g lb/week)", kind, rate)
}

func sameInt(cur *int, v int) bool { return cur != nil && *cur == v }

func fmtTarget(cur *int, unit string, to int) string {
	if cur == nil {
		return "set to " + fmtNum(float64(to)) + unit
	}
	return fmtNum(float64(*cur)) + " → " + fmtNum(float64(to)) + unit
}

// fmtNum is n with thousands separators, and one decimal when it isn't whole.
func fmtNum(n float64) string {
	neg := n < 0
	n = math.Abs(n)
	whole := math.Floor(n)
	s := strconv.FormatFloat(whole, 'f', 0, 64)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if frac := math.Round((n-whole)*10) / 10; frac > 0 && frac < 1 {
		s += strconv.FormatFloat(frac, 'f', 1, 64)[1:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

func actionChange(settings models.Settings, a models.Action) ChangeItem {
	return ChangeItem{Date: settings.DayAt(a.CreatedAt), Kind: a.Kind, Text: a.Summary, Reason: a.Reason, Source: SourceAction}
}

// actionsForWeek is the week's actions: those it prompted, and the unattributed ones taken during it.
func actionsForWeek(ctx context.Context, settings models.Settings, start clock.Day) ([]models.Action, error) {
	loc := settings.Location()
	from := time.Date(start.Time().Year(), start.Time().Month(), start.Time().Day(), 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, 7)
	rows := []models.Action{}
	err := database.From(ctx).Scopes(database.Owned(ctx)).
		Where("week_start = ? OR (week_start IS NULL AND created_at >= ? AND created_at < ?)", start, from, to).
		Order("created_at, id").Find(&rows).Error
	return rows, err
}
