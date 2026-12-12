package workout_test

import (
	"testing"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/search"

	"gorm.io/gorm"
)

func TestCreateExercise_andGetAllExercises(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	created, err := workout.CreateExercise(ctx, "Bench Press", 12, "squeeze")
	if err != nil {
		t.Fatal(err)
	}
	all, err := workout.GetAllExercises(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].ID != created.ID {
		t.Fatalf("got %+v", all)
	}
	excluded, err := workout.GetAllExercises(ctx, []uint{created.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(excluded) != 0 {
		t.Fatalf("expected empty list, got %+v", excluded)
	}
	if created.LoadType != models.ExerciseLoadTypePlateLoadedWithBar {
		t.Fatalf("expected default load type, got %q", created.LoadType)
	}
}

func TestUpdateExercise_andUpdateExerciseCues(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	created, err := workout.CreateExercise(ctx, "Row", 10, "old")
	if err != nil {
		t.Fatal(err)
	}
	updated, err := workout.UpdateExercise(ctx,
		created.ID,
		"Barbell Row",
		8,
		"pull elbows back",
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
	updated, err = workout.UpdateExercise(ctx,
		created.ID,
		"Barbell Row",
		8,
		"pull elbows back",
		models.ExerciseLoadTypeFreeWeights,
	)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LoadType != models.ExerciseLoadTypeFreeWeights {
		t.Fatalf("expected free weights load type, got %q", updated.LoadType)
	}
	updated, err = workout.UpdateExercise(ctx,
		created.ID,
		"Barbell Row",
		8,
		"pull elbows back",
		models.ExerciseLoadTypePlateLoadedTotal,
	)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LoadType != models.ExerciseLoadTypePlateLoadedTotal {
		t.Fatalf("expected total plate load type, got %q", updated.LoadType)
	}
	cued, err := workout.UpdateExerciseCues(ctx, created.ID, "new cue")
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
	res, err := workout.ListExercises(ctx, search.Query{Limit: 2})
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
	today := clock.ZerodTime(0)
	ex, err := workout.CreateExercise(ctx, "Curl", 12, "")
	if err != nil {
		t.Fatal(err)
	}
	wl := models.WorkoutLog{Date: today}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	le := models.LoggedExercise{WorkoutLogID: wl.ID, ExerciseID: ex.ID, Sets: []models.LoggedSet{{Reps: 10, Weight: 20}}}
	if err := workout.LogExercise(ctx, &le); err != nil {
		t.Fatal(err)
	}
	if len(le.Sets) != 1 || le.Sets[0].ID == 0 {
		t.Fatalf("sets not persisted: %+v", le.Sets)
	}
	setID := le.Sets[0].ID
	le.Sets[0].Reps = 12
	le.Sets[0].Weight = 22.5
	if err := workout.UpdateLoggedExercise(ctx, le); err != nil {
		t.Fatal(err)
	}
	loaded, err := workout.LoadLoggedExercise(ctx, le.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Sets[0].Reps != 12 || loaded.Sets[0].Weight != 22.5 {
		t.Fatalf("update failed: %+v", loaded.Sets)
	}
	if err := workout.DeleteLoggedSet(ctx, setID); err != nil {
		t.Fatal(err)
	}
	_, err = workout.LoadLoggedExercise(ctx, le.ID)
	if err != gorm.ErrRecordNotFound {
		t.Fatalf("expected logged exercise removed, got %v", err)
	}
}

func TestRemoveLoggedExerciseForDay(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := clock.ZerodTime(0)
	ex, err := workout.CreateExercise(ctx, "Lat Raise", 15, "")
	if err != nil {
		t.Fatal(err)
	}
	wl := models.WorkoutLog{Date: today}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	le := models.LoggedExercise{WorkoutLogID: wl.ID, ExerciseID: ex.ID}
	if err := workout.LogExercise(ctx, &le); err != nil {
		t.Fatal(err)
	}
	if err := workout.RemoveLoggedExerciseForDay(ctx, 0, ex.ID); err != nil {
		t.Fatal(err)
	}
	_, err = workout.LoadLoggedExercise(ctx, le.ID)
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
		wl := models.WorkoutLog{Date: clock.ZerodTime(day.offset)}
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
	entries, err := workout.GetExerciseProgression(ctx, ex.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Weight != 50 || entries[1].Weight != 52.5 {
		t.Fatalf("got %+v", entries)
	}
}
