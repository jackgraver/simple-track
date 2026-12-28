package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/userday"
)

type timingJSON struct {
	Workout struct {
		Count         int     `json:"count"`
		MedianSeconds float64 `json:"median_seconds"`
	} `json:"workout"`
	SetInterval struct {
		Count int `json:"count"`
	} `json:"set_interval"`
}

var timingSetN int

func logSetOn(t *testing.T, api *twousers.API, u twousers.User, exerciseID uint, date string) {
	t.Helper()
	timingSetN++
	api.Do(u, http.MethodPost, "/workout/sets", map[string]any{"client_id": fmt.Sprintf("0193a1b2-c3d4-7e5f-8a9b-%012d", timingSetN), "date": date, "exercise_id": exerciseID, "reps": 5, "weight": 100}).Status(t, http.StatusOK)
}

func TestWorkoutTiming_perPlanBeforeADay(t *testing.T) {
	h, api := workoutAPI(t)
	bench := createExercise(t, api, h.Alice, "Bench", nil)
	push := newPlan(t, api, h.Alice, "Push")
	pull := newPlan(t, api, h.Alice, "Pull")
	week := userday.ServerMidnight(0).AddDate(0, 0, -7).Format("2006-01-02")
	for range 3 {
		logSetOn(t, api, h.Alice, bench.ID, week)
		logSetOn(t, api, h.Alice, bench.ID, today())
	}
	bobBench := createExercise(t, api, h.Bob, "Bob Bench", nil)
	for range 3 {
		logSetOn(t, api, h.Bob, bobBench.ID, week)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if err := h.Owner.Exec(q, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE workout_logs SET workout_plan_id = ? WHERE user_id = ?`, push.ID, h.Alice.ID)
	exec(`DELETE FROM workout_log_plans WHERE user_id = ?`, h.Alice.ID)
	exec(`UPDATE logged_sets SET created_at = s.at
		FROM (SELECT logged_sets.id, workout_logs.date + interval '18 hours'
				+ (row_number() OVER (PARTITION BY workout_logs.id ORDER BY logged_sets.id) - 1) * interval '3 minutes' AS at
			FROM logged_sets
			JOIN logged_exercises ON logged_exercises.id = logged_sets.logged_exercise_id
			JOIN workout_logs ON workout_logs.id = logged_exercises.workout_log_id) s
		WHERE s.id = logged_sets.id`)

	get := func(u twousers.User, query string) timingJSON {
		t.Helper()
		var out timingJSON
		api.Do(u, http.MethodGet, "/workout/logs/timing?"+query, nil).Status(t, http.StatusOK).JSON(t, fresh(&out))
		return out
	}
	if got := get(h.Alice, fmt.Sprintf("days=30&plan_ids=%d&before=%s", push.ID, today())); got.Workout.Count != 1 || got.Workout.MedianSeconds != 360 || got.SetInterval.Count != 2 {
		t.Fatalf("push before today = %+v, want last week's 6 min only", got)
	}
	if got := get(h.Alice, fmt.Sprintf("days=30&plan_ids=%d", push.ID)); got.Workout.Count != 2 {
		t.Fatalf("push incl. today = %+v, want 2 workouts", got)
	}
	if got := get(h.Alice, fmt.Sprintf("days=30&plan_ids=%d,%d", pull.ID, pull.ID+1000)); got.Workout.Count != 0 {
		t.Fatalf("pull = %+v, want none", got)
	}
	if got := get(h.Bob, "days=30"); got.Workout.Count != 1 {
		t.Fatalf("bob = %+v, want only his own workout", got)
	}
	api.Do(h.Alice, http.MethodGet, "/workout/logs/timing?plan_ids=1,x", nil).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodGet, "/workout/logs/timing?before=12-01", nil).Status(t, http.StatusBadRequest)
}
