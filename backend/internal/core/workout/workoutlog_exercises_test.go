package workout_test

import (
	"testing"

	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/search"
	"be-simpletracker/internal/userday"

	"gorm.io/gorm"
)

func TestCreateExercise_andListExercises(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	created, err := workout.CreateExercise(ctx, "Bench Press", 12, "squeeze")
	if err != nil {
		t.Fatal(err)
	}
	res, err := workoutrepo.ListExercises(ctx, search.Query{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Exercises) != 1 || res.Exercises[0].ID != created.ID {
		t.Fatalf("got %+v", res.Exercises)
	}
	if created.LoadType != models.ExerciseLoadTypePlateLoadedWithBar {
		t.Fatalf("expected default load type, got %q", created.LoadType)
	}
}

func TestUpdateExerciseWithUnilateral_andUpdateExerciseCues(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	created, err := workout.CreateExercise(ctx, "Row", 10, "old")
	if err != nil {
		t.Fatal(err)
	}
	updated, err := workoutrepo.UpdateExerciseWithUnilateral(ctx,
		created.ID,
		"Barbell Row",
		8,
		"pull elbows back",
		nil,
		models.ExerciseLoadTypePlateLoadedWithoutBar,
	)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Barbell Row" ||
		updated.RepRollover != 8 ||
		updated.LoadType != models.ExerciseLoadTypePlateLoadedWithoutBar {
		t.Fatalf("got %+v", updated)
	}
	updated, err = workoutrepo.UpdateExerciseWithUnilateral(ctx,
		created.ID,
		"Barbell Row",
		8,
		"pull elbows back",
		nil,
		models.ExerciseLoadTypeFreeWeights,
	)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LoadType != models.ExerciseLoadTypeFreeWeights {
		t.Fatalf("expected free weights load type, got %q", updated.LoadType)
	}
	updated, err = workoutrepo.UpdateExerciseWithUnilateral(ctx,
		created.ID,
		"Barbell Row",
		8,
		"pull elbows back",
		nil,
		models.ExerciseLoadTypePlateLoadedTotal,
	)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LoadType != models.ExerciseLoadTypePlateLoadedTotal {
		t.Fatalf("expected total plate load type, got %q", updated.LoadType)
	}
	cued, err := workoutrepo.UpdateExerciseCues(ctx, created.ID, "new cue")
	if err != nil {
		t.Fatal(err)
	}
	if cued.Cues != "new cue" {
		t.Fatalf("got %+v", cued)
	}
}

func TestListExercises_paginates(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		if _, err := workout.CreateExercise(ctx, name, 10, ""); err != nil {
			t.Fatal(err)
		}
	}
	res, err := workoutrepo.ListExercises(ctx, search.Query{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 3 || len(res.Exercises) != 2 {
		t.Fatalf("got total=%d len=%d", res.Total, len(res.Exercises))
	}
}

func TestLogExercise_UpdateLoggedExercise_DeleteLoggedSet(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := userday.ServerMidnight(0)
	ex, err := workout.CreateExercise(ctx, "Curl", 12, "")
	if err != nil {
		t.Fatal(err)
	}
	wl := models.WorkoutLog{Date: today}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	le := models.LoggedExercise{WorkoutLogID: wl.ID, ExerciseID: ex.ID, Sets: []models.LoggedSet{{Reps: 10, Weight: 20}}}
	if err := workoutrepo.CreateLoggedExercise(ctx, &le); err != nil {
		t.Fatal(err)
	}
	if len(le.Sets) != 1 || le.Sets[0].ID == 0 {
		t.Fatalf("sets not persisted: %+v", le.Sets)
	}
	setID := le.Sets[0].ID
	le.Sets[0].Reps = 12
	le.Sets[0].Weight = 22.5
	if err := workoutrepo.UpdateLoggedExerciseWithSets(ctx, le); err != nil {
		t.Fatal(err)
	}
	loaded, err := workoutrepo.LoadLoggedExercise(ctx, le.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Sets[0].Reps != 12 || loaded.Sets[0].Weight != 22.5 {
		t.Fatalf("update failed: %+v", loaded.Sets)
	}
	if err := workoutrepo.DeleteLoggedSet(ctx, setID); err != nil {
		t.Fatal(err)
	}
	_, err = workoutrepo.LoadLoggedExercise(ctx, le.ID)
	if err != gorm.ErrRecordNotFound {
		t.Fatalf("expected logged exercise removed, got %v", err)
	}
}

func TestRemoveLoggedExerciseForDay(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := userday.ServerMidnight(0)
	ex, err := workout.CreateExercise(ctx, "Lat Raise", 15, "")
	if err != nil {
		t.Fatal(err)
	}
	wl := models.WorkoutLog{Date: today}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	le := models.LoggedExercise{WorkoutLogID: wl.ID, ExerciseID: ex.ID}
	if err := workoutrepo.CreateLoggedExercise(ctx, &le); err != nil {
		t.Fatal(err)
	}
	if err := workout.RemoveLoggedExerciseForDay(ctx, 0, ex.ID); err != nil {
		t.Fatal(err)
	}
	_, err = workoutrepo.LoadLoggedExercise(ctx, le.ID)
	if err != gorm.ErrRecordNotFound {
		t.Fatalf("expected removal, got %v", err)
	}
}

func TestGetExerciseProgression(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	ex, err := workout.CreateExercise(ctx, "OHP", 10, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, day := range []struct {
		offset int
		weight float32
	}{
		{1, 50},
		{0, 52.5},
	} {
		wl := models.WorkoutLog{Date: userday.ServerMidnight(day.offset)}
		if err := db.Create(&wl).Error; err != nil {
			t.Fatal(err)
		}
		le := models.LoggedExercise{WorkoutLogID: wl.ID, ExerciseID: ex.ID}
		if err := db.Create(&le).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&models.LoggedSet{LoggedExerciseID: le.ID, Reps: 5, Weight: day.weight}).Error; err != nil {
			t.Fatal(err)
		}
	}
	entries, err := workoutrepo.GetExerciseProgression(ctx, ex.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Weight != 50 || entries[1].Weight != 52.5 {
		t.Fatalf("got %+v", entries)
	}
}
