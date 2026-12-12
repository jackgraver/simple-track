package workout

import (
	"slices"
	"sort"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"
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
