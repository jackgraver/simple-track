package workout

import (
	"context"
	"slices"
	"sort"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
)

// planDueOn reports whether plan's schedule puts it on day. Rules are calendar-fixed: a missed day
// doesn't move later ones. Nothing is due before the anchor's day (every_n_days) or week (weekly
// every N > 1 weeks); a plain weekly plan ignores the anchor. A monthly plan is due on the Nth of its
// weekdays in the month and has no anchor.
func planDueOn(plan models.WorkoutPlan, day clock.Day) bool {
	every := max(plan.ScheduleEvery, 1)
	switch plan.ScheduleKind {
	case models.ScheduleEveryNDays:
		if plan.ScheduleAnchor == nil {
			return false
		}
		since := day.DaysSince(*plan.ScheduleAnchor)
		return since >= 0 && since%every == 0
	case models.ScheduleWeekly, "":
		if !slices.Contains(plan.AssignedDays, int(day.Weekday())) {
			return false
		}
		if every == 1 {
			return true
		}
		if plan.ScheduleAnchor == nil {
			return false
		}
		weeks := weekStart(day).DaysSince(weekStart(*plan.ScheduleAnchor)) / 7
		return weeks >= 0 && weeks%every == 0
	case models.ScheduleMonthly:
		return slices.Contains(plan.AssignedDays, int(day.Weekday())) && occurrenceInMonth(plan.AssignedDays, day) == every
	}
	return false
}

// occurrenceInMonth is how many of weekdays fall between the 1st of day's month and day, inclusive.
func occurrenceInMonth(weekdays []int, day clock.Day) int {
	n := 0
	for d := day.AddDays(1 - day.Time().Day()); !d.After(day); d = d.AddDays(1) {
		if slices.Contains(weekdays, int(d.Weekday())) {
			n++
		}
	}
	return n
}

func weekStart(d clock.Day) clock.Day { return d.AddDays(-int(d.Weekday())) }

// duePlansInOrder keeps the plans due on day in the order the day runs them: weekday plans (weekly,
// monthly) by when they were put on that weekday (unknown times first), then every-N-days plans,
// ties by id.
func duePlansInOrder(plans []models.WorkoutPlan, day clock.Day) []models.WorkoutPlan {
	due := make([]models.WorkoutPlan, 0, len(plans))
	for _, p := range plans {
		if planDueOn(p, day) {
			due = append(due, p)
		}
	}
	dow := int(day.Weekday())
	sort.SliceStable(due, func(i, j int) bool {
		a, b := due[i], due[j]
		aDays, bDays := a.ScheduleKind == models.ScheduleEveryNDays, b.ScheduleKind == models.ScheduleEveryNDays
		if aDays != bDays {
			return !aDays
		}
		if !aDays {
			if at, bt := a.AssignedAt[dow], b.AssignedAt[dow]; !at.Equal(bt) {
				return at.Before(bt)
			}
		}
		return a.ID < b.ID
	})
	return due
}

const (
	maxScheduleEvery     = 365
	maxMonthlyOccurrence = 5
	maxScheduleRangeDays = 62
)

type ScheduleInput struct {
	Kind   models.ScheduleKind `json:"kind"`
	Every  int                 `json:"every"`
	Anchor *clock.Day          `json:"anchor"`
}

// cleanSchedule mirrors the workout_plans CHECK constraints and drops an anchor the kind never reads,
// so a stale one can't come back into effect when the kind changes again.
func cleanSchedule(in ScheduleInput) (ScheduleInput, error) {
	if in.Every == 0 {
		in.Every = 1
	}
	switch in.Kind {
	case models.ScheduleWeekly, models.ScheduleEveryNDays:
		if in.Every < 1 || in.Every > maxScheduleEvery {
			return in, apierr.Invalidf("every must be between 1 and %d", maxScheduleEvery)
		}
	case models.ScheduleMonthly:
		if in.Every < 1 || in.Every > maxMonthlyOccurrence {
			return in, apierr.Invalidf("every must be between 1 and %d for a monthly routine", maxMonthlyOccurrence)
		}
	default:
		return in, apierr.Invalid("kind must be weekly, every_n_days or monthly")
	}
	needsAnchor := in.Kind == models.ScheduleEveryNDays || (in.Kind == models.ScheduleWeekly && in.Every > 1)
	if !needsAnchor {
		in.Anchor = nil
	} else if in.Anchor == nil || in.Anchor.IsZero() {
		return in, apierr.Invalid("anchor is required for this schedule")
	}
	return in, nil
}

func SetPlanSchedule(ctx context.Context, planID uint, in ScheduleInput) (*models.WorkoutPlan, error) {
	in, err := cleanSchedule(in)
	if err != nil {
		return nil, err
	}
	if err := workoutrepo.UpdateWorkoutPlanSchedule(ctx, planID, in.Kind, in.Every, in.Anchor); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

// ScheduleBetween maps each day from..to (inclusive) to the active program's plans due that day, in
// the order the day would run them. Days with nothing due are present with an empty list.
func ScheduleBetween(ctx context.Context, from, to clock.Day) (map[string][]uint, error) {
	span := to.DaysSince(from)
	if span < 0 {
		return nil, apierr.Invalid("to must not be before from")
	}
	if span >= maxScheduleRangeDays {
		return nil, apierr.Invalidf("range is limited to %d days", maxScheduleRangeDays)
	}
	plans, err := activeProgramPlans(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]uint, span+1)
	for d := from; !d.After(to); d = d.AddDays(1) {
		ids := []uint{}
		for _, p := range duePlansInOrder(plans, d) {
			ids = append(ids, p.ID)
		}
		out[d.String()] = ids
	}
	return out, nil
}
