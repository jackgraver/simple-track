package workoutrepo_test

import (
	"testing"

	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/core/workout/testutil"

	"gorm.io/gorm"
)

func TestUpdateLoggedExerciseWithSets_addUpdateDelete(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := testutil.Day(0)
	ex := models.Exercise{Name: "Press"}
	if err := db.Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	wl := models.WorkoutLog{Date: today}
	if err := db.Create(&wl).Error; err != nil {
		t.Fatal(err)
	}
	le := models.LoggedExercise{
		WorkoutLogID: wl.ID,
		ExerciseID:   ex.ID,
		Sets: []models.LoggedSet{
			{Reps: 8, Weight: 60},
			{Reps: 8, Weight: 60},
		},
	}
	if err := workoutrepo.CreateLoggedExercise(ctx, &le); err != nil {
		t.Fatal(err)
	}
	var sets []models.LoggedSet
	if err := db.Where("logged_exercise_id = ?", le.ID).Find(&sets).Error; err != nil {
		t.Fatal(err)
	}
	if len(sets) != 2 {
		t.Fatalf("expected 2 sets, got %d", len(sets))
	}
	sets[0].Reps = 10
	le.Sets = []models.LoggedSet{sets[0], {Reps: 6, Weight: 65}}
	if err := workoutrepo.UpdateLoggedExerciseWithSets(ctx, le); err != nil {
		t.Fatal(err)
	}
	var after []models.LoggedSet
	if err := db.Where("logged_exercise_id = ?", le.ID).Order("id ASC").Find(&after).Error; err != nil {
		t.Fatal(err)
	}
	if len(after) != 2 || after[0].Reps != 10 || after[1].Reps != 6 {
		t.Fatalf("got %+v", after)
	}
}

func TestRemoveLoggedExerciseForDay_notFound(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	err := workoutrepo.RemoveLoggedExerciseForDay(ctx, testutil.Day(0), 1)
	if err != gorm.ErrRecordNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestLoadExerciseHistory_noMatch(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	got, err := workoutrepo.LoadExerciseHistory(ctx, testutil.Day(0), []string{"Missing"})
	if err != nil || len(got.Previous) != 0 || len(got.Best) != 0 {
		t.Fatalf("want no logs and no error, got %+v, %v", got, err)
	}
}

func TestLoadExerciseHistory_latestAndBestPerExercise(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	today := testutil.Day(0)
	ex := models.Exercise{Name: "Bench"}
	if err := db.Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	older := models.WorkoutLog{Date: today.AddDays(-3)}
	recent := models.WorkoutLog{Date: today.AddDays(-1)}
	current := models.WorkoutLog{Date: today}
	if err := db.Create(&older).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&recent).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&current).Error; err != nil {
		t.Fatal(err)
	}
	olderExercise := models.LoggedExercise{WorkoutLogID: older.ID, ExerciseID: ex.ID}
	recentExercise := models.LoggedExercise{WorkoutLogID: recent.ID, ExerciseID: ex.ID}
	currentExercise := models.LoggedExercise{WorkoutLogID: current.ID, ExerciseID: ex.ID}
	if err := db.Create(&olderExercise).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&recentExercise).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&currentExercise).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.LoggedSet{LoggedExerciseID: olderExercise.ID, Weight: 100, Reps: 5}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.LoggedSet{LoggedExerciseID: recentExercise.ID, Weight: 100, Reps: 8}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.LoggedSet{LoggedExerciseID: currentExercise.ID, Weight: 125, Reps: 1}).Error; err != nil {
		t.Fatal(err)
	}

	row := models.Exercise{Name: "Row"}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	olderRow := models.LoggedExercise{WorkoutLogID: older.ID, ExerciseID: row.ID, Sets: []models.LoggedSet{{Weight: 90, Reps: 5}}}
	recentRow := models.LoggedExercise{WorkoutLogID: recent.ID, ExerciseID: row.ID, Sets: []models.LoggedSet{{Weight: 80, Reps: 12}}}
	if err := db.Create(&olderRow).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&recentRow).Error; err != nil {
		t.Fatal(err)
	}

	history, err := workoutrepo.LoadExerciseHistory(ctx, today, []string{"Bench", "Row"})
	if err != nil {
		t.Fatal(err)
	}
	if p, b := history.Previous["Row"], history.Best["Row"]; p.ID != recentRow.ID || b.ID != olderRow.ID || p.LogDate != recent.Date || b.LogDate != older.Date {
		t.Fatalf("Row: previous %d on %v, best %d on %v", p.ID, p.LogDate, b.ID, b.LogDate)
	}
	if p := history.Previous["Bench"]; p.ID != recentExercise.ID {
		t.Fatalf("Bench: previous %d want %d", p.ID, recentExercise.ID)
	}
	got := history.Best["Bench"]
	if got.ID != recentExercise.ID {
		t.Fatalf("got exercise %d want %d", got.ID, recentExercise.ID)
	}
	if len(got.Sets) != 1 || got.Sets[0].Weight != 100 || got.Sets[0].Reps != 8 {
		t.Fatalf("sets %+v", got.Sets)
	}
	if got.LogDate.IsZero() || got.LogDate != recent.Date {
		t.Fatalf("log date %+v want %+v", got.LogDate, recent.Date)
	}
}
