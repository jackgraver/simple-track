package workout_test

import (
	"errors"
	"testing"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/optional"
	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/userday"
)

func TestExerciseSettings_weightsSetKeepAndClear(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	ex := setsTestExercise(t, db, "EZ Curl")

	got, err := workout.SaveExerciseSettings(ctx, ex.ID, workout.ExerciseSettingsInput{
		BaseWeight: optional.Some(float32(25)),
		WeightStep: optional.Some(float32(2.5)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseWeight == nil || *got.BaseWeight != 25 || got.WeightStep == nil || *got.WeightStep != 2.5 {
		t.Fatalf("saved weights: %+v", got)
	}

	// Machine settings alone leave the weights as they were.
	settings := []models.MachineSetting{{Label: "Seat", Value: "4"}}
	got, err = workout.SaveExerciseSettings(ctx, ex.ID, workout.ExerciseSettingsInput{MachineSettings: &settings})
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseWeight == nil || *got.BaseWeight != 25 || len(got.MachineSettings) != 1 {
		t.Fatalf("machine settings only: %+v", got)
	}

	// Null resets one weight to the default and keeps the rest.
	got, err = workout.SaveExerciseSettings(ctx, ex.ID, workout.ExerciseSettingsInput{
		WeightStep: optional.Field[float32]{Set: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.WeightStep != nil || got.BaseWeight == nil || len(got.MachineSettings) != 1 {
		t.Fatalf("null step should clear only the step: %+v", got)
	}

	// Clearing everything drops the row.
	empty := []models.MachineSetting{}
	if _, err := workout.SaveExerciseSettings(ctx, ex.ID, workout.ExerciseSettingsInput{
		MachineSettings: &empty,
		BaseWeight:      optional.Field[float32]{Set: true},
	}); err != nil {
		t.Fatal(err)
	}
	var rows int64
	db.Model(&models.ExerciseSetting{}).Count(&rows)
	if rows != 0 {
		t.Fatalf("%d settings rows left, want 0", rows)
	}
}

func TestExerciseSettings_rejectsBadWeights(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	ex := setsTestExercise(t, db, "Squat")
	for name, in := range map[string]workout.ExerciseSettingsInput{
		"negative base": {BaseWeight: optional.Some(float32(-5))},
		"zero step":     {WeightStep: optional.Some(float32(0))},
		"negative step": {WeightStep: optional.Some(float32(-2.5))},
	} {
		var invalid *apierr.Error
		if _, err := workout.SaveExerciseSettings(ctx, ex.ID, in); !errors.As(err, &invalid) {
			t.Errorf("%s: want a validation error, got %v", name, err)
		}
	}
}

func TestPlateSetup_logPatchAndClear(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	ex := setsTestExercise(t, db, "Bench")
	setup := &models.PlateSetup{Base: 45, Mode: models.PlateModePerSide, Plates: map[string]int{"45": 1, "2.5": 1}}
	res, err := workout.LogSet(ctx, workout.LogSetInput{
		ClientID: clientID(40), Day: userday.ServerMidnight(0), ExerciseID: ex.ID, Reps: 5, Weight: 140, PlateSetup: setup,
	})
	if err != nil {
		t.Fatal(err)
	}
	var stored models.LoggedSet
	if err := db.First(&stored, res.Set.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.PlateSetup == nil || stored.PlateSetup.Base != 45 || stored.PlateSetup.Plates["2.5"] != 1 {
		t.Fatalf("stored plate setup: %+v", stored.PlateSetup)
	}

	// A patch without plate_setup leaves it alone.
	reps := uint(6)
	set, _, err := workout.UpdateSet(ctx, workoutrepo.SetRef{ClientID: clientID(40)}, workoutrepo.SetPatch{Reps: &reps})
	if err != nil || set.PlateSetup == nil || set.PlateSetup.Plates["45"] != 1 {
		t.Fatalf("reps-only patch: %+v, %v", set.PlateSetup, err)
	}

	// A new setup replaces it.
	next := models.PlateSetup{Base: 45, Mode: models.PlateModePerSide, Plates: map[string]int{"45": 1, "5": 1}}
	set, _, err = workout.UpdateSet(ctx, workoutrepo.SetRef{ClientID: clientID(40)}, workoutrepo.SetPatch{PlateSetup: optional.Some(next)})
	if err != nil || set.PlateSetup == nil || set.PlateSetup.Plates["5"] != 1 || set.PlateSetup.Plates["2.5"] != 0 || set.Reps != 6 {
		t.Fatalf("replace: %+v, %v", set, err)
	}

	// Null clears it.
	set, _, err = workout.UpdateSet(ctx, workoutrepo.SetRef{ClientID: clientID(40)}, workoutrepo.SetPatch{PlateSetup: optional.Field[models.PlateSetup]{Set: true}})
	if err != nil || set.PlateSetup != nil {
		t.Fatalf("clear: %+v, %v", set.PlateSetup, err)
	}
}

func TestPlateSetup_rejectedOnLogAndPatch(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	ex := setsTestExercise(t, db, "Bench")
	bad := models.PlateSetup{Mode: "both"}
	var invalid *apierr.Error
	_, err := workout.LogSet(ctx, workout.LogSetInput{
		ClientID: clientID(41), Day: userday.ServerMidnight(0), ExerciseID: ex.ID, Reps: 5, Weight: 45, PlateSetup: &bad,
	})
	if !errors.As(err, &invalid) {
		t.Fatalf("log: want a validation error, got %v", err)
	}
	_, _, err = workout.UpdateSet(ctx, workoutrepo.SetRef{ClientID: clientID(41)}, workoutrepo.SetPatch{PlateSetup: optional.Some(bad)})
	if !errors.As(err, &invalid) {
		t.Fatalf("patch: want a validation error, got %v", err)
	}
}

func TestPlateSetup_validate(t *testing.T) {
	ok := models.PlateSetup{Base: 45, Mode: models.PlateModePerSide, Plates: map[string]int{"45": 2, "2.5": 1}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]models.PlateSetup{
		"mode":      {Mode: "both"},
		"base":      {Mode: models.PlateModeTotal, Base: -1},
		"key":       {Mode: models.PlateModeTotal, Plates: map[string]int{"heavy": 1}},
		"zero key":  {Mode: models.PlateModeTotal, Plates: map[string]int{"0": 1}},
		"neg count": {Mode: models.PlateModeTotal, Plates: map[string]int{"45": -1}},
	} {
		if bad.Validate() == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
