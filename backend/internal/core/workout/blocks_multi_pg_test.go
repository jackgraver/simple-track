package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/database/twousers"
)

type multiDayJSON struct {
	Day struct {
		WorkoutPlan  *struct{ Name string }  `json:"workout_plan"`
		WorkoutPlans []struct{ Name string } `json:"workout_plans"`
	} `json:"day"`
	Blocks []logBlockJSON `json:"blocks"`
}

func planNames(d multiDayJSON) string {
	s := ""
	for i, p := range d.Day.WorkoutPlans {
		if i > 0 {
			s += "+"
		}
		s += p.Name
	}
	return s
}

func setDayPlans(t *testing.T, api *twousers.API, u twousers.User, ids []uint, want int) multiDayJSON {
	t.Helper()
	var out multiDayJSON
	api.Do(u, http.MethodPatch, "/workout/logs/switch-plan?date="+today(), map[string]any{"plan_ids": ids}).Status(t, want).JSON(t, fresh(&out))
	return out
}

func TestLogBlocks_sharedDayRunsEveryRoutine(t *testing.T) {
	h, api := workoutAPI(t)
	bench := createExercise(t, api, h.Alice, "Bench", nil)
	plank := createExercise(t, api, h.Alice, "Plank", nil)
	push := todaysPlan(t, api, h.Alice, "Push")
	addPlanBlock(t, api, h.Alice, push.ID, map[string]any{"type": "mobility", "mobility_items": []string{"Arm circles"}})
	_, pushLifts := addPlanBlock(t, api, h.Alice, push.ID, map[string]any{"type": "lifts"})
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/workout/plans/%d/blocks/%d/exercises", push.ID, pushLifts.ID), map[string]any{"exercise_id": bench.ID}).Status(t, http.StatusOK)
	core := todaysPlan(t, api, h.Alice, "Core")
	_, coreLifts := addPlanBlock(t, api, h.Alice, core.ID, map[string]any{"type": "lifts", "label": "Core"})
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/workout/plans/%d/blocks/%d/exercises", core.ID, coreLifts.ID), map[string]any{"exercise_id": plank.ID}).Status(t, http.StatusOK)

	var day multiDayJSON
	api.Do(h.Alice, http.MethodGet, "/workout/logs/previous?date="+today(), nil).Status(t, http.StatusOK).JSON(t, &day)
	if got := viewSummary(day.Blocks); got != "0:mobility/ 1:lifts/+Bench 2:lifts/Core+Plank " {
		t.Fatalf("both routines' blocks, in program order: %q", got)
	}
	if planNames(day) != "Push+Core" || day.Day.WorkoutPlan == nil || day.Day.WorkoutPlan.Name != "Push" {
		t.Fatalf("day routines: %q, first %+v", planNames(day), day.Day.WorkoutPlan)
	}

	addPlanBlock(t, api, h.Alice, core.ID, map[string]any{"type": "cardio", "cardio_type": "Bike"})
	if got := viewSummary(dayView(t, api, h.Alice)); got != "0:mobility/ 1:lifts/+Bench 2:lifts/Core+Plank 3:cardio/ " {
		t.Fatalf("an unstarted shared day follows its routines: %q", got)
	}

	logSetIn(t, api, h.Alice, bench.ID, nil, aliceSet, http.StatusOK)
	day = setDayPlans(t, api, h.Alice, []uint{core.ID}, http.StatusOK)
	if got := viewSummary(day.Blocks); got != fmt.Sprintf("0:lifts/+#%d(1) 1:lifts/Core+Plank 2:cardio/ ", bench.ID) {
		t.Fatalf("dropping Push keeps its started block and Core's blocks: %q", got)
	}
	if planNames(day) != "Core" {
		t.Fatalf("routines after dropping Push: %q", planNames(day))
	}

	day = setDayPlans(t, api, h.Alice, []uint{core.ID, push.ID, core.ID}, http.StatusOK)
	if got := viewSummary(day.Blocks); got != "0:lifts/+Bench(1) 1:lifts/Core+Plank 2:cardio/ 3:mobility/ " {
		t.Fatalf("adding Push back appends only its missing blocks: %q", got)
	}
	if planNames(day) != "Core+Push" {
		t.Fatalf("a routine listed twice is on the day once: %q", planNames(day))
	}

	day = setDayPlans(t, api, h.Alice, []uint{}, http.StatusOK)
	if got := viewSummary(day.Blocks); got != fmt.Sprintf("0:lifts/+#%d(1) ", bench.ID) || planNames(day) != "" || day.Day.WorkoutPlan != nil {
		t.Fatalf("a rest day keeps only started blocks: %q, routines %q", got, planNames(day))
	}
}

func TestLogBlocks_setDayPlansRefusesOthersRoutines(t *testing.T) {
	h, api := workoutAPI(t)
	mine := todaysPlan(t, api, h.Alice, "Mine")
	theirs := newPlan(t, api, h.Bob, "Theirs")
	setDayPlans(t, api, h.Alice, []uint{mine.ID, theirs.ID}, http.StatusNotFound)
	var day multiDayJSON
	api.Do(h.Alice, http.MethodGet, "/workout/logs/previous?date="+today(), nil).Status(t, http.StatusOK).JSON(t, &day)
	if planNames(day) != "Mine" {
		t.Fatalf("a refused request changes nothing: %q", planNames(day))
	}
}

func TestLogBlocks_switchPreviewMatchesTheSwitchAndKeepsNothing(t *testing.T) {
	h, api := workoutAPI(t)
	bench := createExercise(t, api, h.Alice, "Bench", nil)
	push := todaysPlan(t, api, h.Alice, "Push")
	_, lifts := addPlanBlock(t, api, h.Alice, push.ID, map[string]any{"type": "lifts"})
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/workout/plans/%d/blocks/%d/exercises", push.ID, lifts.ID), map[string]any{"exercise_id": bench.ID}).Status(t, http.StatusOK)
	addPlanBlock(t, api, h.Alice, push.ID, map[string]any{"type": "mobility", "mobility_items": []string{"Arm circles"}})
	core := newPlan(t, api, h.Alice, "Core")
	addPlanBlock(t, api, h.Alice, core.ID, map[string]any{"type": "cardio", "cardio_type": "Bike"})
	theirs := newPlan(t, api, h.Bob, "Theirs")
	logSetIn(t, api, h.Alice, bench.ID, nil, aliceSet, http.StatusOK)

	before := viewSummary(dayView(t, api, h.Alice))
	preview := func(want int, options ...string) []multiDayJSON {
		t.Helper()
		var out struct {
			Previews []*struct {
				Day multiDayJSON `json:"day"`
			} `json:"previews"`
		}
		q := "/workout/logs/switch-preview?date=" + today()
		for _, o := range options {
			q += "&plans=" + o
		}
		api.Do(h.Alice, http.MethodGet, q, nil).Status(t, want).JSON(t, fresh(&out))
		if got := viewSummary(dayView(t, api, h.Alice)); got != before {
			t.Fatalf("a preview changed the day: %q, was %q", got, before)
		}
		days := make([]multiDayJSON, len(out.Previews))
		for i, p := range out.Previews {
			if p != nil {
				days[i] = p.Day
			}
		}
		return days
	}
	both := fmt.Sprintf("%d,%d", push.ID, core.ID)
	// Bob's plan can't be previewed; the ones after it still are.
	got := preview(http.StatusOK, fmt.Sprint(core.ID), fmt.Sprint(theirs.ID), "", both)
	if len(got) != 4 || len(got[1].Blocks) != 0 || planNames(got[1]) != "" {
		t.Fatalf("want four answers with nothing for the second, got %d: %+v", len(got), got)
	}
	preview(http.StatusBadRequest, "x")
	preview(http.StatusBadRequest)

	for _, c := range []struct {
		preview multiDayJSON
		ids     []uint
	}{{got[0], []uint{core.ID}}, {got[2], []uint{}}, {got[3], []uint{push.ID, core.ID}}} {
		real := setDayPlans(t, api, h.Alice, c.ids, http.StatusOK)
		if viewSummary(c.preview.Blocks) != viewSummary(real.Blocks) || planNames(c.preview) != planNames(real) {
			t.Fatalf("preview %q (%s), switch gave %q (%s)", viewSummary(c.preview.Blocks), planNames(c.preview), viewSummary(real.Blocks), planNames(real))
		}
	}
}
