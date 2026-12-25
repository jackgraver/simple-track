package workoutrepo_test

import (
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/core/workout/testutil"
	"testing"

	"gorm.io/gorm"
)

func TestExerciseExists(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	ex := models.Exercise{Name: "Pull-up"}
	if err := db.Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	if err := workoutrepo.ExerciseExists(ctx, ex.ID); err != nil {
		t.Fatal(err)
	}
	if err := workoutrepo.ExerciseExists(ctx, 9999); err != gorm.ErrRecordNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestUpdateExerciseWithUnilateral_notFound(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	_, err := workoutrepo.UpdateExerciseWithUnilateral(ctx, 9999, "Missing", 10, "", nil)
	if err != gorm.ErrRecordNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestUpdateExerciseCues_notFound(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	_, err := workoutrepo.UpdateExerciseCues(ctx, 9999, "cue")
	if err != gorm.ErrRecordNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}
