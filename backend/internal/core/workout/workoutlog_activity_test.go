package workout_test

import (
	"errors"
	"strings"
	"testing"

	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/userday"
)

func TestGetWorkoutActivity_year_includesDayWithSet(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := userday.ServerMidnight(0)
	ex := models.Exercise{Name: "Bench"}
	if err := db.Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	wl := models.WorkoutLog{Date: today}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	le := models.LoggedExercise{WorkoutLogID: wl.ID, ExerciseID: ex.ID}
	if err := db.Create(&le).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.LoggedSet{LoggedExerciseID: le.ID, Reps: 5, Weight: 100}).Error; err != nil {
		t.Fatal(err)
	}
	res, err := workout.GetWorkoutActivity(ctx, "year", 52)
	if err != nil {
		t.Fatal(err)
	}
	want := today.Format("2006-01-02")
	found := false
	for _, d := range res.ActiveDates {
		if d == want {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected %s in %+v", want, res.ActiveDates)
	}
	if res.Mode != "year" {
		t.Fatalf("mode %q", res.Mode)
	}
}

func TestGetWorkoutActivity_rolling_excludesOldDayOutsideWindow(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	ex := models.Exercise{Name: "Squat"}
	if err := db.Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	old := userday.ServerMidnight(400)
	wlOld := models.WorkoutLog{Date: old}
	if err := db.Create(&wlOld).Error; err != nil {
		t.Fatal(err)
	}
	leOld := models.LoggedExercise{WorkoutLogID: wlOld.ID, ExerciseID: ex.ID}
	if err := db.Create(&leOld).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.LoggedSet{LoggedExerciseID: leOld.ID, Reps: 3, Weight: 50}).Error; err != nil {
		t.Fatal(err)
	}
	res, err := workout.GetWorkoutActivity(ctx, "rolling", 52)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range res.ActiveDates {
		if d == old.Format("2006-01-02") {
			t.Fatalf("old day should be outside window: %+v", res.ActiveDates)
		}
	}
}

func TestGetWorkoutActivity_invalidMode(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	_, err := workout.GetWorkoutActivity(ctx, "nope", 52)
	if !errors.Is(err, workout.ErrInvalidActivityMode) {
		t.Fatalf("expected ErrInvalidActivityMode, got %v", err)
	}
}

func TestGetWorkoutActivity_dayPlansNameWhatEachLogRan(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	pull := models.WorkoutPlan{Name: "Pull"}
	push := models.WorkoutPlan{Name: "Push"}
	for _, p := range []*models.WorkoutPlan{&pull, &push} {
		if err := db.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	shared := models.WorkoutLog{Date: userday.ServerMidnight(3)}
	legacy := models.WorkoutLog{Date: userday.ServerMidnight(2), WorkoutPlanID: &push.ID}
	rest := models.WorkoutLog{Date: userday.ServerMidnight(1)}
	for _, l := range []*models.WorkoutLog{&shared, &legacy, &rest} {
		if err := db.Create(l).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := workoutrepo.SetLogPlans(ctx, shared.ID, []uint{pull.ID, push.ID}); err != nil {
		t.Fatal(err)
	}
	res, err := workout.GetWorkoutActivity(ctx, "rolling", 1)
	if err != nil {
		t.Fatal(err)
	}
	got := func(offset int) string {
		names, ok := res.DayPlans[userday.ServerMidnight(offset).Format("2006-01-02")]
		if !ok {
			return "-"
		}
		return strings.Join(names, "+")
	}
	if got(3) != "Pull+Push" || got(2) != "Push" || got(1) != "" || got(0) != "-" {
		t.Fatalf("day plans: %+v", res.DayPlans)
	}
}
