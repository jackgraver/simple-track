package workoutrepo_test

import (
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/core/workout/testutil"
	"testing"
)

func TestUpdateWorkoutPlanID_clearsPlan(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := models.WorkoutPlan{Name: "Temp"}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	wl := models.WorkoutLog{WorkoutPlanID: &plan.ID}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	if err := workoutrepo.UpdateWorkoutPlanID(ctx, wl.ID, nil); err != nil {
		t.Fatal(err)
	}
	var reloaded models.WorkoutLog
	if err := db.First(&reloaded, wl.ID).Error; err != nil {
		t.Fatal(err)
	}
	if reloaded.WorkoutPlanID != nil {
		t.Fatalf("expected nil plan id, got %+v", reloaded.WorkoutPlanID)
	}
}
