package workout

import (
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"

	"gorm.io/gorm"
)

func d(s string) clock.Day {
	date, err := clock.ParseDay(s)
	if err != nil {
		panic(err)
	}
	return date
}

func anchor(s string) *clock.Day {
	date := d(s)
	return &date
}

func TestPlanDueOn(t *testing.T) {
	monThu := []int{1, 4}
	tests := []struct {
		name string
		plan models.WorkoutPlan
		due  []string
		not  []string
	}{
		{
			name: "weekly every week ignores the anchor",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1, AssignedDays: monThu, ScheduleAnchor: anchor("2030-01-01")},
			due:  []string{"2026-12-07", "2026-12-10", "2026-12-14", "2020-03-02"},
			not:  []string{"2026-12-08", "2026-12-12", "2026-12-13"},
		},
		{
			name: "unset kind and every behave as weekly every week",
			plan: models.WorkoutPlan{AssignedDays: monThu},
			due:  []string{"2026-12-07"},
			not:  []string{"2026-12-08"},
		},
		{
			name: "every other week counts from the anchor's Sunday-start week",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 2, AssignedDays: monThu, ScheduleAnchor: anchor("2026-12-12")},
			due:  []string{"2026-12-07", "2026-12-10", "2026-12-21", "2026-12-24", "2027-01-04"},
			not:  []string{"2026-12-14", "2026-12-17", "2026-12-28", "2026-11-30", "2026-11-23"},
		},
		{
			name: "every 3 weeks across a year boundary",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 3, AssignedDays: []int{0}, ScheduleAnchor: anchor("2026-12-20")},
			due:  []string{"2026-12-20", "2027-01-10", "2027-01-31"},
			not:  []string{"2026-12-27", "2027-01-03", "2027-01-17", "2026-11-29"},
		},
		{
			name: "every N weeks without an anchor is never due",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 2, AssignedDays: monThu},
			not:  []string{"2026-12-07", "2026-12-14"},
		},
		{
			name: "every 3 days from the anchor, through month and year ends",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleEveryNDays, ScheduleEvery: 3, ScheduleAnchor: anchor("2026-12-28")},
			due:  []string{"2026-12-28", "2026-12-31", "2027-01-03", "2027-03-01"},
			not:  []string{"2026-12-25", "2026-12-29", "2026-12-30", "2027-01-01"},
		},
		{
			name: "every N days ignores weekdays",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleEveryNDays, ScheduleEvery: 2, AssignedDays: []int{3}, ScheduleAnchor: anchor("2026-12-07")},
			due:  []string{"2026-12-07", "2026-12-09", "2026-12-13"},
			not:  []string{"2026-12-08", "2026-12-16"},
		},
		{
			name: "every 1 day is daily from the anchor",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleEveryNDays, ScheduleEvery: 1, ScheduleAnchor: anchor("2026-12-10")},
			due:  []string{"2026-12-10", "2026-12-11", "2027-06-30"},
			not:  []string{"2026-12-09"},
		},
		{
			name: "monthly first of Mon/Thu",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleMonthly, ScheduleEvery: 1, AssignedDays: monThu},
			due:  []string{"2026-12-03", "2027-01-04", "2027-02-01", "2027-04-01"},
			not:  []string{"2026-12-07", "2026-12-10", "2026-12-01", "2027-01-07", "2027-02-04"},
		},
		{
			name: "monthly second and fifth occurrence",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleMonthly, ScheduleEvery: 2, AssignedDays: monThu},
			due:  []string{"2026-12-07", "2027-01-07"},
			not:  []string{"2026-12-03", "2026-12-10"},
		},
		{
			name: "monthly fifth Sunday only in months that have one",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleMonthly, ScheduleEvery: 5, AssignedDays: []int{0}},
			due:  []string{"2027-01-31"},
			not:  []string{"2027-01-24", "2027-02-28"},
		},
		{
			name: "every N days without an anchor is never due",
			plan: models.WorkoutPlan{ScheduleKind: models.ScheduleEveryNDays, ScheduleEvery: 2},
			not:  []string{"2026-12-07"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, day := range tt.due {
				if !planDueOn(tt.plan, d(day)) {
					t.Errorf("expected due on %s (%s)", day, d(day).Weekday())
				}
			}
			for _, day := range tt.not {
				if planDueOn(tt.plan, d(day)) {
					t.Errorf("expected not due on %s (%s)", day, d(day).Weekday())
				}
			}
		})
	}
}

func TestPlanDueOnAcrossDST(t *testing.T) {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Skip("no tzdata")
	}
	plan := models.WorkoutPlan{ScheduleKind: models.ScheduleEveryNDays, ScheduleEvery: 7, ScheduleAnchor: anchor("2027-03-07")}
	afterSpringForward := clock.DayOf(time.Date(2027, 3, 14, 0, 0, 0, 0, loc))
	if !planDueOn(plan, afterSpringForward) {
		t.Fatal("expected due a week after the anchor across the DST change")
	}
}

func TestDuePlansInOrder(t *testing.T) {
	early := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	late := early.Add(time.Hour)
	plans := []models.WorkoutPlan{
		{Model: idModel(1), Name: "every 2 days", ScheduleKind: models.ScheduleEveryNDays, ScheduleEvery: 2, ScheduleAnchor: anchor("2026-12-07")},
		{Model: idModel(2), Name: "late", ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1, AssignedDays: []int{1}, AssignedAt: map[int]time.Time{1: late}},
		{Model: idModel(3), Name: "unknown time", ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1, AssignedDays: []int{1}},
		{Model: idModel(4), Name: "early", ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1, AssignedDays: []int{1}, AssignedAt: map[int]time.Time{1: early}},
		{Model: idModel(5), Name: "tuesday", ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1, AssignedDays: []int{2}},
	}
	got := duePlansInOrder(plans, d("2026-12-07"))
	var names []string
	for _, p := range got {
		names = append(names, p.Name)
	}
	want := []string{"unknown time", "early", "late", "every 2 days"}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("got %v, want %v", names, want)
		}
	}
}

func idModel(id uint) gorm.Model { return gorm.Model{ID: id} }
