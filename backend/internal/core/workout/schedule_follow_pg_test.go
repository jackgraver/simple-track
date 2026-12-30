package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/database/twousers"
)

func routinesOn(t *testing.T, api *twousers.API, u twousers.User, daysAgo int) string {
	t.Helper()
	var out struct {
		Day struct {
			Plans []planJSON `json:"workout_plans"`
		} `json:"day"`
		Blocks []logBlockJSON `json:"blocks"`
	}
	api.Do(u, http.MethodGet, "/workout/logs/previous?date="+testutil.Day(daysAgo).String(), nil).Status(t, http.StatusOK).JSON(t, &out)
	s := ""
	for _, p := range out.Day.Plans {
		s += p.Name + " "
	}
	return s + "| " + viewSummary(out.Blocks)
}

func expectRoutines(t *testing.T, api *twousers.API, u twousers.User, daysAgo int, want string) {
	t.Helper()
	if got := routinesOn(t, api, u, daysAgo); got != want {
		t.Errorf("%d days ago: got %q, want %q", daysAgo, got, want)
	}
}

func TestSchedule_openedDaysFollowChanges(t *testing.T) {
	h, api := workoutAPI(t)
	A := h.Alice
	dow := func(daysAgo int) int { return int(testutil.Day(daysAgo).Weekday()) }
	path := func(id uint, rest string) string { return fmt.Sprintf("/workout/plans/%d%s", id, rest) }
	assign := func(id uint, day int) {
		t.Helper()
		api.Do(A, http.MethodPost, path(id, "/assign-day"), map[string]any{"day_of_week": day}).Status(t, http.StatusOK)
	}
	push, pull := newPlan(t, api, A, "Push"), newPlan(t, api, A, "Pull")
	addPlanBlock(t, api, A, push.ID, map[string]any{"type": "lifts", "label": "Press"})
	addPlanBlock(t, api, A, pull.ID, map[string]any{"type": "lifts", "label": "Row"})
	const pushDay, pullDay = "Push | 0:lifts/Press ", "Pull | 0:lifts/Row "

	// Every weekday is Push, and the days around today are opened that way.
	for d := range 7 {
		assign(push.ID, d)
	}
	for d := -5; d <= 2; d++ {
		expectRoutines(t, api, A, d, pushDay)
	}
	switchTo := func(daysAgo int, id any) {
		t.Helper()
		api.Do(A, http.MethodPatch, "/workout/logs/switch-plan?date="+testutil.Day(daysAgo).String(), map[string]any{"plan_id": id}).Status(t, http.StatusOK)
	}
	switchTo(-3, nil) // tomorrow + 2: rest, picked by hand
	squat := createExercise(t, api, A, "Squat", nil)
	api.Do(A, http.MethodPost, "/workout/sets", map[string]any{
		"client_id": aliceSet, "date": testutil.Day(-2).String(), "exercise_id": squat.ID, "reps": 5, "weight": 100,
	}).Status(t, http.StatusOK)
	logged := routinesOn(t, api, A, -2)

	for d := range 7 {
		api.Do(A, http.MethodDelete, path(push.ID, fmt.Sprintf("/assign-day?day_of_week=%d", d)), nil).Status(t, http.StatusOK)
	}
	for _, d := range []int{0, -1, -4, -5} {
		expectRoutines(t, api, A, d, "| ")
	}
	assign(pull.ID, dow(-1))
	expectRoutines(t, api, A, -1, pullDay)

	// Untouched by any of it: past, logged and hand-picked days.
	expectRoutines(t, api, A, 1, pushDay)
	expectRoutines(t, api, A, 2, pushDay)
	expectRoutines(t, api, A, -2, logged)
	expectRoutines(t, api, A, -3, "| ")

	move := func(from, to, status int) {
		t.Helper()
		api.Do(A, http.MethodPost, path(pull.ID, "/assign-day"), map[string]any{"day_of_week": to, "from_day_of_week": from}).Status(t, status)
	}
	for range 2 { // the second is a retry
		move(dow(-1), dow(-4), http.StatusOK)
		expectRoutines(t, api, A, -1, "| ")
		expectRoutines(t, api, A, -4, pullDay)
	}
	move(dow(-4), dow(-4), http.StatusBadRequest)
	move(7, dow(-1), http.StatusBadRequest)
	move(dow(-4), dow(-1), http.StatusOK)

	api.Do(A, http.MethodDelete, path(pull.ID, ""), nil).Status(t, http.StatusNoContent)
	expectRoutines(t, api, A, -1, "| ")
	api.Do(A, http.MethodPost, path(pull.ID, "/restore"), nil).Status(t, http.StatusOK)
	expectRoutines(t, api, A, -1, pullDay)

	api.Do(A, http.MethodPut, path(push.ID, "/schedule"), map[string]any{
		"kind": "every_n_days", "every": 4, "anchor": testutil.Day(-4).String(),
	}).Status(t, http.StatusOK)
	expectRoutines(t, api, A, -4, pushDay)
	expectRoutines(t, api, A, -5, "| ")

	var made struct{ Program programJSON }
	api.Do(A, http.MethodPost, "/workout/programs", map[string]any{"name": "Other"}).Status(t, http.StatusCreated).JSON(t, &made)
	api.Do(A, http.MethodPost, fmt.Sprintf("/workout/programs/%d/plans", made.Program.ID),
		map[string]any{"name": "Upper", "day_of_week": dow(-5)}).Status(t, http.StatusCreated)
	expectRoutines(t, api, A, -5, "| ") // not the active program yet
	api.Do(A, http.MethodPost, fmt.Sprintf("/workout/programs/%d/activate", made.Program.ID), nil).Status(t, http.StatusOK)
	expectRoutines(t, api, A, -5, "Upper | ")
	expectRoutines(t, api, A, -4, "| ")
	expectRoutines(t, api, A, -2, logged)
}
