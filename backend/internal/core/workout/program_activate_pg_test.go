package workout_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/database/twousers"
)

func newProgram(t *testing.T, api *twousers.API, u twousers.User, name string) uint {
	t.Helper()
	var out struct{ Program programJSON }
	api.Do(u, http.MethodPost, "/workout/programs", map[string]any{"name": name}).Status(t, http.StatusCreated).JSON(t, &out)
	return out.Program.ID
}

func routineIn(t *testing.T, api *twousers.API, u twousers.User, programID uint, name string, today bool) planJSON {
	t.Helper()
	body := map[string]any{"name": name}
	if today {
		body["day_of_week"] = int(testutil.Day(0).Weekday())
	}
	var out struct{ Plan planJSON }
	api.Do(u, http.MethodPost, fmt.Sprintf("/workout/programs/%d/plans", programID), body).Status(t, http.StatusCreated).JSON(t, &out)
	return out.Plan
}

func activate(t *testing.T, api *twousers.API, u twousers.User, programID uint) {
	t.Helper()
	api.Do(u, http.MethodPost, fmt.Sprintf("/workout/programs/%d/activate", programID), nil).Status(t, http.StatusOK)
}

func todaysRoutines(t *testing.T, api *twousers.API, u twousers.User) []string {
	t.Helper()
	var out struct {
		Day struct {
			Plans []planJSON `json:"workout_plans"`
		} `json:"day"`
	}
	api.Do(u, http.MethodGet, "/workout/logs/previous?date="+today(), nil).Status(t, http.StatusOK).JSON(t, &out)
	names := []string{}
	for _, p := range out.Day.Plans {
		names = append(names, p.Name)
	}
	return names
}

func expectToday(t *testing.T, api *twousers.API, u twousers.User, want ...string) {
	t.Helper()
	if got := todaysRoutines(t, api, u); !slices.Equal(got, want) {
		t.Fatalf("today's routines: got %q, want %q", got, want)
	}
}

func TestActivateProgram_movesUnstartedToday(t *testing.T) {
	h, api := workoutAPI(t)
	first := newProgram(t, api, h.Alice, "First")
	old := routineIn(t, api, h.Alice, first, "Old", true)
	addPlanBlock(t, api, h.Alice, old.ID, map[string]any{"type": "lifts", "label": "Old lifts"})
	second := newProgram(t, api, h.Alice, "Second")
	for _, name := range []string{"Upper", "Core"} {
		p := routineIn(t, api, h.Alice, second, name, true)
		addPlanBlock(t, api, h.Alice, p.ID, map[string]any{"type": "lifts", "label": name})
	}
	restToday := newProgram(t, api, h.Alice, "Rest today")
	routineIn(t, api, h.Alice, restToday, "Unscheduled", false)

	activate(t, api, h.Alice, second)
	expectToday(t, api, h.Alice, "Upper", "Core")

	activate(t, api, h.Alice, first)
	expectToday(t, api, h.Alice, "Old")
	if got := viewSummary(dayView(t, api, h.Alice)); got != "0:lifts/Old lifts " {
		t.Fatalf("blocks follow the routines: %q", got)
	}

	activate(t, api, h.Alice, restToday)
	expectToday(t, api, h.Alice)
	if got := viewSummary(dayView(t, api, h.Alice)); got != "" {
		t.Fatalf("a program with nothing due today leaves it empty: %q", got)
	}

	activate(t, api, h.Alice, second)
	expectToday(t, api, h.Alice, "Upper", "Core")
}

func TestActivateProgram_leavesStartedToday(t *testing.T) {
	start := map[string]func(t *testing.T, h *twousers.Harness, api *twousers.API, block logBlockJSON){
		"set logged": func(t *testing.T, h *twousers.Harness, api *twousers.API, _ logBlockJSON) {
			squat := createExercise(t, api, h.Alice, "Squat", nil)
			logSetIn(t, api, h.Alice, squat.ID, nil, aliceSet, http.StatusOK)
		},
		"exercise logged outside a block": func(t *testing.T, h *twousers.Harness, api *twousers.API, _ logBlockJSON) {
			squat := createExercise(t, api, h.Alice, "Squat", nil)
			logSetIn(t, api, h.Alice, squat.ID, nil, aliceSet, http.StatusOK)
			if err := h.Owner.Exec("UPDATE logged_exercises SET log_block_id = NULL").Error; err != nil {
				t.Fatal(err)
			}
		},
		"block marked done": func(t *testing.T, h *twousers.Harness, api *twousers.API, block logBlockJSON) {
			api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/workout/logs/blocks/%d", block.ID), map[string]any{"done": true}).Status(t, http.StatusOK)
		},
		"block added by hand": func(t *testing.T, h *twousers.Harness, api *twousers.API, _ logBlockJSON) {
			api.Do(h.Alice, http.MethodPost, "/workout/logs/blocks?date="+today(), map[string]any{"type": "cardio"}).Status(t, http.StatusCreated)
		},
	}
	for name, begin := range start {
		t.Run(name, func(t *testing.T) {
			h, api := workoutAPI(t)
			first := newProgram(t, api, h.Alice, "First")
			old := routineIn(t, api, h.Alice, first, "Old", true)
			addPlanBlock(t, api, h.Alice, old.ID, map[string]any{"type": "lifts"})
			second := newProgram(t, api, h.Alice, "Second")
			routineIn(t, api, h.Alice, second, "New", true)

			begin(t, h, api, dayView(t, api, h.Alice)[0])
			before := viewSummary(dayView(t, api, h.Alice))
			activate(t, api, h.Alice, second)

			expectToday(t, api, h.Alice, "Old")
			if got := viewSummary(dayView(t, api, h.Alice)); got != before {
				t.Fatalf("a started day changed: got %q, want %q", got, before)
			}
		})
	}
}

func TestActivateProgram_leavesHandPickedToday(t *testing.T) {
	h, api := workoutAPI(t)
	first := newProgram(t, api, h.Alice, "First")
	routineIn(t, api, h.Alice, first, "Legs", true)
	push := routineIn(t, api, h.Alice, first, "Push", false)
	second := newProgram(t, api, h.Alice, "Second")
	routineIn(t, api, h.Alice, second, "Pull", true)
	activate(t, api, h.Alice, first)
	expectToday(t, api, h.Alice, "Legs")

	api.Do(h.Alice, http.MethodPatch, "/workout/logs/switch-plan?date="+today(), map[string]any{"plan_id": push.ID}).Status(t, http.StatusOK)
	activate(t, api, h.Alice, second)
	expectToday(t, api, h.Alice, "Push")
}
