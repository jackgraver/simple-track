package workout

import (
	"slices"
	"sort"

	"be-simpletracker/internal/core/workout/models"
)

// planDueOn reports whether plan's schedule puts it on day. Rules are calendar-fixed: a missed day
// doesn't move later ones. Nothing is due before the anchor's day (every_n_days) or week (weekly
// every N > 1 weeks); a plain weekly plan ignores the anchor.
func planDueOn(plan models.WorkoutPlan, day models.Date) bool {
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
	}
	return false
}

func weekStart(d models.Date) models.Date { return d.AddDays(-int(d.Weekday())) }

// plansDueOn keeps the plans due on day in the order the day runs them: weekly plans by when they were
// put on that weekday (unknown times first), then every-N-days plans, ties by id.
func plansDueOn(plans []models.WorkoutPlan, day models.Date) []models.WorkoutPlan {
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
