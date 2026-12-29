package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/workout/testutil"
)

func TestDeleteProgram(t *testing.T) {
	h, api := workoutAPI(t)
	main := newProgram(t, api, h.Alice, "Main")
	routineIn(t, api, h.Alice, main, "Push", true)
	old := newProgram(t, api, h.Alice, "Old")
	legs := routineIn(t, api, h.Alice, old, "Legs", false)
	arms := routineIn(t, api, h.Alice, old, "Arms", false)
	path := func(id uint) string { return fmt.Sprintf("/workout/programs/%d", id) }

	past := testutil.Day(3).String()
	api.Do(h.Alice, http.MethodPatch, "/workout/logs/switch-plan?date="+past, map[string]any{"plan_id": legs.ID}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/workout/plans/%d", arms.ID), nil).Status(t, http.StatusNoContent)

	api.Do(h.Bob, http.MethodDelete, path(old), nil).NotFound(t)
	api.Do(h.Alice, http.MethodDelete, path(old+1000), nil).NotFound(t)
	api.Do(h.Alice, http.MethodDelete, path(main), nil).Status(t, http.StatusConflict)
	if got := programs(t, api, h.Alice); len(got) != 2 || len(got[0].Plans) != 1 || len(got[1].Plans) != 1 {
		t.Fatalf("a refused delete changed something: %+v", got)
	}

	api.Do(h.Alice, http.MethodDelete, path(old), nil).Status(t, http.StatusNoContent)
	if got := programs(t, api, h.Alice); len(got) != 1 || got[0].ID != main || len(got[0].Plans) != 1 {
		t.Fatalf("only the main program is left: %+v", got)
	}
	var all struct{ Plans []planJSON }
	api.Do(h.Alice, http.MethodGet, "/workout/plans/all", nil).Status(t, http.StatusOK).JSON(t, &all)
	if len(all.Plans) != 1 || all.Plans[0].Name != "Push" {
		t.Fatalf("the program's routines are still listed: %+v", all.Plans)
	}
	api.Do(h.Alice, http.MethodDelete, path(old), nil).NotFound(t)
	for _, id := range []uint{legs.ID, arms.ID} {
		api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/workout/plans/%d/restore", id), nil).NotFound(t)
	}

	var log struct {
		Day struct {
			Plans []planJSON `json:"workout_plans"`
		} `json:"day"`
	}
	api.Do(h.Alice, http.MethodGet, "/workout/logs/previous?date="+past, nil).Status(t, http.StatusOK).JSON(t, &log)
	if len(log.Day.Plans) != 1 || log.Day.Plans[0].Name != "Legs" {
		t.Fatalf("a past log lost its routine: %+v", log.Day.Plans)
	}
}
