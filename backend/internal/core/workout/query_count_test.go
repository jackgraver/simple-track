package workout_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/testutil"

	"gorm.io/gorm"
)

// countQueries returns how many SELECTs run through db while fn does.
func countQueries(t *testing.T, db *gorm.DB, fn func()) int {
	t.Helper()
	const name = "test:count"
	queries := 0
	if err := db.Callback().Query().After("gorm:query").Register(name, func(tx *gorm.DB) {
		if !tx.DryRun {
			queries++
		}
	}); err != nil {
		t.Fatal(err)
	}
	fn()
	if err := db.Callback().Query().Remove(name); err != nil {
		t.Fatal(err)
	}
	return queries
}

func mustCreate(t *testing.T, db *gorm.DB, row any) {
	t.Helper()
	if err := db.Create(row).Error; err != nil {
		t.Fatal(err)
	}
}

// createFullPlan adds a plan due every day, with one lifts block of the given exercises.
func createFullPlan(t *testing.T, db *gorm.DB, programID uint, name string, exercises int) models.WorkoutPlan {
	t.Helper()
	plan := models.WorkoutPlan{Name: name, WorkoutProgramID: &programID, ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1}
	mustCreate(t, db, &plan)
	for weekday := range 7 {
		mustCreate(t, db, &models.WorkoutPlanDay{WorkoutPlanID: plan.ID, DayOfWeek: weekday, CreatedAt: time.Now()})
	}
	block := models.WorkoutPlanBlock{WorkoutPlanID: plan.ID, Type: models.BlockTypeLifts}
	mustCreate(t, db, &block)
	for i := range exercises {
		e := models.Exercise{Name: fmt.Sprintf("%s lift %d", name, i)}
		mustCreate(t, db, &e)
		mustCreate(t, db, &models.WorkoutPlanExercise{WorkoutPlanID: plan.ID, BlockID: &block.ID, ExerciseID: e.ID, DisplayOrder: i})
	}
	return plan
}

func TestPlanRoutes_queriesDontGrowWithPlans(t *testing.T) {
	plansIn := map[string]func(body map[string]any) int{
		"/workout/programs": func(body map[string]any) int {
			return len(body["programs"].([]any)[0].(map[string]any)["plans"].([]any))
		},
		"/workout/plans/all": func(body map[string]any) int { return len(body["plans"].([]any)) },
		"/workout/schedule?from=2026-12-07&to=2026-12-13": func(body map[string]any) int {
			return len(body["days"].(map[string]any)["2026-12-07"].([]any))
		},
	}
	for path, count := range plansIn {
		t.Run(path, func(t *testing.T) {
			queriesWith := func(plans int) int {
				r, db, program := scheduleRouter(t)
				for i := range plans {
					createFullPlan(t, db, program.ID, fmt.Sprintf("Plan %d", i), 3)
				}
				return countQueries(t, db, func() {
					code, body := do(t, r, http.MethodGet, path, "")
					if code != http.StatusOK {
						t.Fatalf("status %d: %v", code, body)
					}
					if got := count(body); got != plans {
						t.Fatalf("want %d plans, got %d: %v", plans, got, body)
					}
				})
			}
			if one, many := queriesWith(1), queriesWith(8); one != many {
				t.Fatalf("%d queries for 1 plan, %d for 8", one, many)
			}
		})
	}
}

func TestLogSet_queriesDontDependOnTheDay(t *testing.T) {
	queriesWith := func(fullDay bool) int {
		db := testutil.SetupTestDB(t)
		day := models.WorkoutLog{Date: testutil.Day(0)}
		if fullDay {
			var program models.WorkoutProgram
			if err := db.First(&program).Error; err != nil {
				t.Fatal(err)
			}
			plan := createFullPlan(t, db, program.ID, "Push", 3)
			day.WorkoutPlanID = &plan.ID
		}
		mustCreate(t, db, &day)
		block := models.WorkoutLogBlock{WorkoutLogID: day.ID, Type: models.BlockTypeLifts}
		mustCreate(t, db, &block)
		if fullDay {
			for i := range 3 {
				mustCreate(t, db, &models.LoggedExercise{WorkoutLogID: day.ID, LogBlockID: &block.ID, ExerciseID: uint(i + 1),
					Sets: []models.LoggedSet{{Weight: 100, Reps: 5}}})
			}
		}
		exercise := models.Exercise{Name: "Bench"}
		mustCreate(t, db, &exercise)
		return countQueries(t, db, func() {
			res, err := workout.LogSet(testutil.Ctx(db), workout.LogSetInput{
				ClientID: clientID(1), Day: day.Date, LogBlockID: &block.ID, ExerciseID: exercise.ID, Reps: 5, Weight: 100,
			})
			if err != nil {
				t.Fatal(err)
			}
			if !res.Created || res.FirstSetOfDay == fullDay || res.Exercise.WorkoutLogID != day.ID {
				t.Fatalf("unexpected result: %+v", res)
			}
		})
	}
	if empty, full := queriesWith(false), queriesWith(true); empty != full {
		t.Fatalf("%d queries on an empty day, %d on a full one", empty, full)
	}
}
