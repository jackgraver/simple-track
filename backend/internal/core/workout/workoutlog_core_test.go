package workout_test

import (
	"fmt"
	"strings"
	"testing"

	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/testutil"

	"gorm.io/gorm"
)

func TestGetOrCreateToday_returnsExistingLog(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := testutil.Day(0)
	wl := models.WorkoutLog{Date: today}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	got, err := workout.GetOrCreateDay(ctx, testutil.Day(0))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != wl.ID {
		t.Fatalf("got id %d want %d", got.ID, wl.ID)
	}
}

func TestGetOrCreateToday_createsLogWithPlanForDay(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := testutil.Day(0)
	dow := int(today.Weekday())
	var program models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&program).Error; err != nil {
		t.Fatal(err)
	}
	plan := models.WorkoutPlan{Name: "Push", DayOfWeek: &dow, WorkoutProgramID: &program.ID}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	got, err := workout.GetOrCreateDay(ctx, testutil.Day(0))
	if err != nil {
		t.Fatal(err)
	}
	if got.WorkoutPlanID == nil || *got.WorkoutPlanID != plan.ID {
		t.Fatalf("expected plan id %d, got %+v", plan.ID, got.WorkoutPlanID)
	}
}

func TestSwitchPlan_updatesPlanAndReturnsView(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := testutil.Day(0)
	dow := int(today.Weekday())
	plan := models.WorkoutPlan{Name: "Legs", DayOfWeek: &dow}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	ex := models.Exercise{Name: "Squat"}
	if err := db.Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.WorkoutPlanExercise{
		WorkoutPlanID: plan.ID,
		ExerciseID:    ex.ID,
		DisplayOrder:  0,
	}).Error; err != nil {
		t.Fatal(err)
	}
	planID := plan.ID
	res, err := workout.SwitchPlan(ctx, testutil.Day(0), &planID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Day.WorkoutPlanID == nil || *res.Day.WorkoutPlanID != plan.ID {
		t.Fatalf("day plan %+v", res.Day.WorkoutPlanID)
	}
	if len(res.PlannedExercises) != 1 || res.PlannedExercises[0].Planned.Name != "Squat" {
		t.Fatalf("planned exercises %+v", res.PlannedExercises)
	}
}

func TestSwitchPlan_rejectsMissingPlan(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	missing := uint(9999)
	_, err := workout.SwitchPlan(ctx, testutil.Day(0), &missing)
	if err == nil || !strings.Contains(err.Error(), "workout plan not found") {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestGetPreviousWorkoutView_includesPreviousLog(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := testutil.Day(0)
	yesterday := testutil.Day(1)
	ex := models.Exercise{Name: "Deadlift"}
	if err := db.Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	plan := models.WorkoutPlan{Name: "Pull"}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.WorkoutPlanExercise{
		WorkoutPlanID: plan.ID,
		ExerciseID:    ex.ID,
		DisplayOrder:  0,
	}).Error; err != nil {
		t.Fatal(err)
	}
	wlPrev := models.WorkoutLog{Date: yesterday, WorkoutPlanID: &plan.ID}
	if err := db.Create(&wlPrev).Error; err != nil {
		t.Fatal(err)
	}
	lePrev := models.LoggedExercise{WorkoutLogID: wlPrev.ID, ExerciseID: ex.ID}
	if err := db.Create(&lePrev).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.LoggedSet{LoggedExerciseID: lePrev.ID, Reps: 5, Weight: 140}).Error; err != nil {
		t.Fatal(err)
	}
	wlToday := models.WorkoutLog{Date: today, WorkoutPlanID: &plan.ID}
	if err := db.Create(&wlToday).Error; err != nil {
		t.Fatal(err)
	}
	leToday := models.LoggedExercise{WorkoutLogID: wlToday.ID, ExerciseID: ex.ID}
	if err := db.Create(&leToday).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.LoggedSet{LoggedExerciseID: leToday.ID, Reps: 5, Weight: 145}).Error; err != nil {
		t.Fatal(err)
	}
	res, err := workout.GetPreviousWorkoutView(ctx, testutil.Day(0))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.PlannedExercises) != 1 {
		t.Fatalf("expected 1 group, got %+v", res.PlannedExercises)
	}
	group := res.PlannedExercises[0]
	if group.Logged == nil || group.Previous == nil || group.Max == nil {
		t.Fatalf("expected logged, previous, and max, got %+v", group)
	}
	if len(group.Previous.Sets) != 1 || group.Previous.Sets[0].Weight != 140 {
		t.Fatalf("previous sets %+v", group.Previous.Sets)
	}
	if len(group.Max.Sets) != 1 || group.Max.Sets[0].Weight != 140 {
		t.Fatalf("max sets %+v", group.Max.Sets)
	}
}

func TestPlansForDate_emptyWhenNothingAssigned(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	if plan := firstPlanOn(t, ctx, 3); plan != nil {
		t.Fatalf("expected no plan, got %+v", plan)
	}
}

func TestGetPreviousWorkoutView_queriesDontGrowWithExercises(t *testing.T) {
	queriesWith := func(exercises int) int {
		db := testutil.SetupTestDB(t)
		create := func(row any) {
			t.Helper()
			if err := db.Create(row).Error; err != nil {
				t.Fatal(err)
			}
		}
		plan := models.WorkoutPlan{Name: "Push"}
		create(&plan)
		yesterday := models.WorkoutLog{Date: testutil.Day(1), WorkoutPlanID: &plan.ID}
		create(&yesterday)
		create(&models.WorkoutLog{Date: testutil.Day(0), WorkoutPlanID: &plan.ID})
		for i := range exercises {
			e := models.Exercise{Name: fmt.Sprintf("Lift %d", i)}
			create(&e)
			create(&models.WorkoutPlanExercise{WorkoutPlanID: plan.ID, ExerciseID: e.ID, DisplayOrder: i})
			create(&models.LoggedExercise{WorkoutLogID: yesterday.ID, ExerciseID: e.ID, Sets: []models.LoggedSet{{Weight: 100, Reps: 5}}})
		}
		queries := 0
		if err := db.Callback().Query().After("gorm:query").Register("test:count", func(*gorm.DB) { queries++ }); err != nil {
			t.Fatal(err)
		}
		res, err := workout.GetPreviousWorkoutView(testutil.Ctx(db), testutil.Day(0))
		if err != nil {
			t.Fatal(err)
		}
		if len(res.PlannedExercises) != exercises || res.PlannedExercises[exercises-1].Max == nil {
			t.Fatalf("want %d exercises with their history, got %+v", exercises, res.PlannedExercises)
		}
		return queries
	}
	if one, many := queriesWith(1), queriesWith(8); one != many {
		t.Fatalf("%d queries for 1 exercise, %d for 8", one, many)
	}
}
