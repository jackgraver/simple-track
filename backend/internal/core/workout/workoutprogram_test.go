package workout_test

import (
	"context"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/userday"
)

func TestActiveWorkoutProgramResolvesItsOwnWeek(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	var current models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&current).Error; err != nil {
		t.Fatal(err)
	}
	other := models.WorkoutProgram{Name: "Upper Lower"}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	day := 1
	currentPlan := models.WorkoutPlan{Name: "Current Push", WorkoutProgramID: &current.ID, DayOfWeek: &day}
	otherPlan := models.WorkoutPlan{Name: "Other Push", WorkoutProgramID: &other.ID, DayOfWeek: &day}
	if err := db.Create(&currentPlan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&otherPlan).Error; err != nil {
		t.Fatal(err)
	}
	plan := firstPlanOn(t, ctx, day)
	if plan == nil || plan.ID != currentPlan.ID {
		t.Fatalf("expected current program plan, got %+v", plan)
	}
}

func TestActivatingWorkoutProgramPreservesExistingDayLog(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	var current models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&current).Error; err != nil {
		t.Fatal(err)
	}
	next := models.WorkoutProgram{Name: "Next", IsActive: false}
	if err := db.Create(&next).Error; err != nil {
		t.Fatal(err)
	}
	day := int(userday.ServerMidnight(0).Weekday())
	plan := models.WorkoutPlan{Name: "Current", WorkoutProgramID: &current.ID, DayOfWeek: &day}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := workout.ActivateWorkoutProgram(ctx, next.ID); err != nil {
		t.Fatal(err)
	}
	var currentLog models.WorkoutLog
	if err := db.Order("id DESC").First(&currentLog).Error; err != nil {
		t.Fatal(err)
	}
	if currentLog.WorkoutPlanID == nil || *currentLog.WorkoutPlanID != plan.ID {
		t.Fatalf("expected today's log to preserve plan %d, got %+v", plan.ID, currentLog.WorkoutPlanID)
	}
	var active models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&active).Error; err != nil {
		t.Fatal(err)
	}
	if active.ID != next.ID {
		t.Fatalf("expected program %d active, got %d", next.ID, active.ID)
	}
}

func TestWorkoutPlanCanBeAssignedToMultipleWeekdays(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	var program models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&program).Error; err != nil {
		t.Fatal(err)
	}
	plan := models.WorkoutPlan{Name: "Push", WorkoutProgramID: &program.ID}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := workout.AssignPlanToDay(ctx, plan.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := workout.AssignPlanToDay(ctx, plan.ID, 4); err != nil {
		t.Fatal(err)
	}
	loaded, err := workoutrepo.LoadPlanWithOrderedExercises(ctx, plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.AssignedDays) != 2 || loaded.AssignedDays[0] != 1 || loaded.AssignedDays[1] != 4 {
		t.Fatalf("expected Monday and Thursday, got %v", loaded.AssignedDays)
	}
}

func TestUnassignWorkoutPlanFromSpecificWeekdayKeepsOtherAssignments(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	var program models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&program).Error; err != nil {
		t.Fatal(err)
	}
	plan := models.WorkoutPlan{Name: "Push", WorkoutProgramID: &program.ID}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := workout.AssignPlanToDay(ctx, plan.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := workout.AssignPlanToDay(ctx, plan.ID, 4); err != nil {
		t.Fatal(err)
	}
	loaded, err := workout.UnassignPlanFromSpecificDay(ctx, plan.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.AssignedDays) != 1 || loaded.AssignedDays[0] != 4 {
		t.Fatalf("expected Thursday to remain assigned, got %v", loaded.AssignedDays)
	}
}

func TestCreateWorkoutPlanWithoutDayCreatesUnassignedRoutine(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	program, err := workout.CreateWorkoutProgram(ctx, "New Split")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := workout.CreateWorkoutPlan(ctx, program.ID, "Push", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.AssignedDays) != 0 || plan.DayOfWeek != nil {
		t.Fatalf("expected an unassigned routine, got days=%v legacy_day=%v", plan.AssignedDays, plan.DayOfWeek)
	}
}

// Older databases have the baseline "Default" program and a later one both flagged active. New days
// must take their plan from the one with plans (what the week strip shows), not the first by id.
func TestGetPlanByDayPrefersActiveProgramWithPlans(t *testing.T) {
	db := testutil.SetupTestDB(t) // creates an active, empty "Test Program" first
	ctx := testutil.Ctx(db)
	ppl := models.WorkoutProgram{Name: "PPL", IsActive: true}
	if err := db.Create(&ppl).Error; err != nil {
		t.Fatal(err)
	}
	day := 1
	push := models.WorkoutPlan{Name: "Push", WorkoutProgramID: &ppl.ID, DayOfWeek: &day}
	if err := db.Create(&push).Error; err != nil {
		t.Fatal(err)
	}
	plan := firstPlanOn(t, ctx, day)
	if plan == nil || plan.ID != push.ID {
		t.Fatalf("expected Push from the active program with plans, got %+v", plan)
	}
}

func TestWeekdayHoldsSeveralRoutinesButEachOnce(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	var program models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&program).Error; err != nil {
		t.Fatal(err)
	}
	push := models.WorkoutPlan{Name: "Push", WorkoutProgramID: &program.ID}
	core := models.WorkoutPlan{Name: "Core", WorkoutProgramID: &program.ID}
	for _, p := range []*models.WorkoutPlan{&push, &core} {
		if err := db.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []uint{push.ID, core.ID, push.ID} {
		if _, err := workout.AssignPlanToDay(ctx, id, 2); err != nil {
			t.Fatal(err)
		}
	}
	var rows []models.WorkoutPlanDay
	if err := db.Where("day_of_week = ?", 2).Order("workout_plan_id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].WorkoutPlanID != push.ID || rows[1].WorkoutPlanID != core.ID {
		t.Fatalf("expected Push and Core once each on Tuesday, got %+v", rows)
	}
	plan := firstPlanOn(t, ctx, 2)
	if plan == nil || plan.ID != push.ID {
		t.Fatalf("expected the first routine for the day's log, got %+v", plan)
	}
}

func TestWeekdayRoutinesInTheOrderTheyWereAdded(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	var program models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&program).Error; err != nil {
		t.Fatal(err)
	}
	push := models.WorkoutPlan{Name: "Push", WorkoutProgramID: &program.ID}
	core := models.WorkoutPlan{Name: "Core", WorkoutProgramID: &program.ID}
	for _, p := range []*models.WorkoutPlan{&push, &core} {
		if err := db.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []uint{core.ID, push.ID} {
		if _, err := workout.AssignPlanToDay(ctx, id, 3); err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&models.WorkoutPlanDay{}).Where("workout_plan_id = ? AND day_of_week = ?", id, 3).
			Update("created_at", base.Add(time.Duration(i)*time.Hour)).Error; err != nil {
			t.Fatal(err)
		}
	}
	plans, err := workout.PlansForDate(ctx, dateOnWeekday(3))
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 || plans[0].ID != core.ID || plans[1].ID != push.ID {
		t.Fatalf("expected Core then Push, got %+v", plans)
	}
	if !plans[1].AssignedAt[3].Equal(base.Add(time.Hour)) {
		t.Fatalf("expected assigned_at on Wednesday, got %v", plans[1].AssignedAt)
	}
}

func dateOnWeekday(dow int) clock.Day {
	return clock.DayOf(time.Date(2026, 12, 6+dow, 0, 0, 0, 0, time.UTC))
}

func firstPlanOn(t *testing.T, ctx context.Context, dow int) *models.WorkoutPlan {
	t.Helper()
	plans, err := workout.PlansForDate(ctx, dateOnWeekday(dow))
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) == 0 {
		return nil
	}
	return &plans[0]
}

func TestNewDayRunsRoutinesDueByCadence(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	var program models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&program).Error; err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.Local)
	anchor := clock.DayOf(start)
	everyThird := models.WorkoutPlan{Name: "Conditioning", WorkoutProgramID: &program.ID,
		ScheduleKind: models.ScheduleEveryNDays, ScheduleEvery: 3, ScheduleAnchor: &anchor}
	if err := db.Create(&everyThird).Error; err != nil {
		t.Fatal(err)
	}
	stored, err := workout.PlansForDate(ctx, anchor)
	if err != nil || len(stored) != 1 || stored[0].ScheduleAnchor == nil || stored[0].ScheduleAnchor.String() != "2026-12-07" {
		t.Fatalf("expected the anchor to round-trip, got %+v err=%v", stored, err)
	}
	for offset, want := range []bool{true, false, false, true, false, false, true} {
		day, err := workout.GetOrCreateDay(ctx, start.AddDate(0, 0, offset))
		if err != nil {
			t.Fatal(err)
		}
		got := len(day.WorkoutPlans) == 1 && day.WorkoutPlans[0].ID == everyThird.ID
		if got != want || (!want && len(day.WorkoutPlans) != 0) {
			t.Errorf("day +%d: plans %+v, want due=%v", offset, day.WorkoutPlans, want)
		}
	}
}
