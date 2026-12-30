package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/database/twousers"
)

type planBlockJSON struct {
	ID            uint           `json:"id"`
	Position      int            `json:"position"`
	Type          string         `json:"type"`
	Label         string         `json:"label"`
	MobilityItems []string       `json:"mobility_items"`
	CardioType    *string        `json:"cardio_type"`
	CardioMinutes *int           `json:"cardio_minutes"`
	Exercises     []exerciseJSON `json:"exercises"`
}

type blockPlanJSON struct {
	ID        uint            `json:"ID"`
	Blocks    []planBlockJSON `json:"blocks"`
	Exercises []exerciseJSON  `json:"exercises"`
}

func addPlanBlock(t *testing.T, api *twousers.API, u twousers.User, planID uint, body map[string]any) (blockPlanJSON, planBlockJSON) {
	t.Helper()
	var out struct {
		Plan  blockPlanJSON `json:"plan"`
		Block planBlockJSON `json:"block"`
	}
	api.Do(u, http.MethodPost, fmt.Sprintf("/workout/plans/%d/blocks", planID), body).Status(t, http.StatusCreated).JSON(t, fresh(&out))
	return out.Plan, out.Block
}

func fresh[T any](p *T) *T {
	var zero T
	*p = zero
	return p
}

func blockSummary(p blockPlanJSON) string {
	s := ""
	for _, b := range p.Blocks {
		s += fmt.Sprintf("%d:%s/%s", b.Position, b.Type, b.Label)
		for _, e := range b.Exercises {
			s += fmt.Sprintf("+%s", e.Name)
		}
		s += " "
	}
	return s
}

func TestPlanBlocks_editAndUndo(t *testing.T) {
	h, api := workoutAPI(t)
	squat := createExercise(t, api, h.Alice, "Squat", nil)
	bench := createExercise(t, api, h.Alice, "Bench", nil)
	plank := createExercise(t, api, h.Alice, "Plank", nil)
	plan := newPlan(t, api, h.Alice, "Blocks")
	base := fmt.Sprintf("/workout/plans/%d", plan.ID)

	var created struct{ Plan blockPlanJSON }
	api.Do(h.Alice, http.MethodPatch, base, map[string]any{"name": "Blocks"}).Status(t, http.StatusOK).JSON(t, &created)
	if created.Plan.Blocks == nil || len(created.Plan.Blocks) != 0 {
		t.Fatalf("a new plan starts with blocks: [], got %+v", created.Plan.Blocks)
	}

	_, mob := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility", "mobility_items": []string{" Leg swings ", "leg swings", "", "Hip circles"}})
	_, upper := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Upper"})
	_, core := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Core"})
	p, cardio := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "cardio", "cardio_type": "Bike", "cardio_minutes": 20})
	if got := blockSummary(p); got != "0:mobility/ 1:lifts/Upper 2:lifts/Core 3:cardio/ " {
		t.Fatalf("blocks: %s", got)
	}
	if got := p.Blocks[0].MobilityItems; len(got) != 2 || got[0] != "Leg swings" || got[1] != "Hip circles" {
		t.Fatalf("mobility items not normalized: %q", got)
	}
	if *cardio.CardioType != "Bike" || *cardio.CardioMinutes != 20 {
		t.Fatalf("cardio block: %+v", cardio)
	}

	for _, bad := range []map[string]any{
		{"type": "circuit"},
		{"type": "lifts", "mobility_items": []string{"x"}},
		{"type": "mobility", "cardio_type": "Run"},
		{"type": "cardio", "cardio_minutes": -5},
		{"type": "cardio", "exercise_ids": []uint{squat.ID}},
	} {
		api.Do(h.Alice, http.MethodPost, base+"/blocks", bad).Status(t, http.StatusBadRequest)
	}

	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, upper.ID), map[string]any{"exercise_id": bench.ID}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, upper.ID), map[string]any{"exercise_id": squat.ID}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, core.ID), map[string]any{"exercise_id": plank.ID}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, core.ID), map[string]any{"exercise_id": bench.ID}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, mob.ID), map[string]any{"exercise_id": plank.ID}).Status(t, http.StatusBadRequest)

	var out struct{ Plan blockPlanJSON }
	api.Do(h.Alice, http.MethodPut, fmt.Sprintf("%s/blocks/%d/exercises/reorder", base, upper.ID), map[string]any{"exercise_ids": []uint{squat.ID, bench.ID}}).
		Status(t, http.StatusOK).JSON(t, fresh(&out))
	if got := blockSummary(out.Plan); got != "0:mobility/ 1:lifts/Upper+Squat+Bench 2:lifts/Core+Plank 3:cardio/ " {
		t.Fatalf("after exercise reorder: %s", got)
	}
	names := ""
	for _, e := range out.Plan.Exercises {
		names += e.Name + " "
	}
	if names != "Squat Bench Plank " {
		t.Fatalf("flat exercises follow block order: %q", names)
	}

	api.Do(h.Alice, http.MethodPut, base+"/blocks/reorder", map[string]any{"block_ids": []uint{cardio.ID, core.ID, upper.ID, mob.ID}}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if got := blockSummary(out.Plan); got != "0:cardio/ 1:lifts/Core+Plank 2:lifts/Upper+Squat+Bench 3:mobility/ " {
		t.Fatalf("after block reorder: %s", got)
	}
	api.Do(h.Alice, http.MethodPut, base+"/blocks/reorder", map[string]any{"block_ids": []uint{cardio.ID, core.ID}}).Status(t, http.StatusBadRequest)

	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("%s/blocks/%d", base, cardio.ID), map[string]any{"cardio_minutes": 0, "label": "Finisher"}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if b := out.Plan.Blocks[0]; b.Label != "Finisher" || b.CardioMinutes != nil || b.CardioType == nil || *b.CardioType != "Bike" {
		t.Fatalf("cardio patch: %+v", b)
	}
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("%s/blocks/%d", base, core.ID), map[string]any{"cardio_type": "Run"}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("%s/blocks/%d", base, mob.ID), map[string]any{"mobility_items": []string{"Cat-cow"}}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if got := out.Plan.Blocks[3].MobilityItems; len(got) != 1 || got[0] != "Cat-cow" {
		t.Fatalf("mobility patch: %q", got)
	}

	var deleted struct {
		Plan  blockPlanJSON `json:"plan"`
		Block planBlockJSON `json:"block"`
	}
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("%s/blocks/%d", base, upper.ID), nil).Status(t, http.StatusOK).JSON(t, &deleted)
	if got := blockSummary(deleted.Plan); got != "0:cardio/Finisher 1:lifts/Core+Plank 2:mobility/ " {
		t.Fatalf("after delete: %s", got)
	}
	undo := map[string]any{"type": deleted.Block.Type, "label": deleted.Block.Label, "position": deleted.Block.Position}
	ids := []uint{}
	for _, e := range deleted.Block.Exercises {
		ids = append(ids, e.ID)
	}
	undo["exercise_ids"] = ids
	p, _ = addPlanBlock(t, api, h.Alice, plan.ID, undo)
	if got := blockSummary(p); got != "0:cardio/Finisher 1:lifts/Core+Plank 2:lifts/Upper+Squat+Bench 3:mobility/ " {
		t.Fatalf("after undo: %s", got)
	}

	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("%s/blocks/%d/exercises/%d", base, core.ID, plank.ID), nil).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("%s/blocks/%d/exercises/%d", base, core.ID, plank.ID), nil).Status(t, http.StatusNotFound)

	for _, id := range []uint{plan.ID, plan.ID + 1000} {
		b := fmt.Sprintf("/workout/plans/%d/blocks", id)
		api.Do(h.Bob, http.MethodPost, b, map[string]any{"type": "lifts"}).NotFound(t)
		api.Do(h.Bob, http.MethodPut, b+"/reorder", map[string]any{"block_ids": []uint{core.ID}}).NotFound(t)
		api.Do(h.Bob, http.MethodPatch, fmt.Sprintf("%s/%d", b, core.ID), map[string]any{"label": "mine"}).NotFound(t)
		api.Do(h.Bob, http.MethodDelete, fmt.Sprintf("%s/%d", b, core.ID), nil).NotFound(t)
		api.Do(h.Bob, http.MethodPost, fmt.Sprintf("%s/%d/exercises", b, core.ID), map[string]any{"exercise_id": squat.ID}).NotFound(t)
		api.Do(h.Bob, http.MethodDelete, fmt.Sprintf("%s/%d/exercises/%d", b, core.ID, squat.ID), nil).NotFound(t)
		api.Do(h.Bob, http.MethodPut, fmt.Sprintf("%s/%d/exercises/reorder", b, core.ID), map[string]any{"exercise_ids": []uint{}}).NotFound(t)
	}
}

func TestPlanBlocks_capAndLegacyAdd(t *testing.T) {
	h, api := workoutAPI(t)
	squat := createExercise(t, api, h.Alice, "Squat", nil)
	plan := newPlan(t, api, h.Alice, "Capped")
	base := fmt.Sprintf("/workout/plans/%d", plan.ID)

	_, cardio := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "cardio"})
	var out struct{ Plan blockPlanJSON }
	api.Do(h.Alice, http.MethodPost, base+"/exercises/add", map[string]any{"exercise_id": squat.ID}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if got := blockSummary(out.Plan); got != "0:cardio/ 1:lifts/+Squat " {
		t.Fatalf("legacy add makes a lifts block: %s", got)
	}
	for i := len(out.Plan.Blocks); i < 30; i++ {
		addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility"})
	}
	api.Do(h.Alice, http.MethodPost, base+"/blocks", map[string]any{"type": "lifts"}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("%s/blocks/%d", base, cardio.ID), nil).Status(t, http.StatusOK)
	_, b := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "position": 0})
	if b.Position != 0 {
		t.Fatalf("position 0: %+v", b)
	}
}

type logBlockJSON struct {
	ID                 uint     `json:"id"`
	PlanBlockID        *uint    `json:"plan_block_id"`
	Position           int      `json:"position"`
	Type               string   `json:"type"`
	Label              string   `json:"label"`
	MobilityItems      []string `json:"mobility_items"`
	MobilityChecked    []string `json:"mobility_checked"`
	DoneAt             *string  `json:"done_at"`
	SkippedAt          *string  `json:"skipped_at"`
	SkippedExerciseIDs []uint   `json:"skipped_exercise_ids"`
	Exercises          []struct {
		Planned *exerciseJSON `json:"planned"`
		Logged  *loggedJSON   `json:"logged"`
	} `json:"exercises"`
	PlannedCardio *struct {
		Type    string `json:"type"`
		Minutes int    `json:"minutes"`
	} `json:"planned_cardio"`
	Cardio *struct {
		Type    string `json:"type"`
		Minutes int    `json:"minutes"`
	} `json:"cardio"`
}

func dayView(t *testing.T, api *twousers.API, u twousers.User) []logBlockJSON {
	t.Helper()
	var out struct {
		Blocks []logBlockJSON `json:"blocks"`
	}
	api.Do(u, http.MethodGet, "/workout/logs/previous?date="+today(), nil).Status(t, http.StatusOK).JSON(t, fresh(&out))
	return out.Blocks
}

func viewSummary(blocks []logBlockJSON) string {
	s := ""
	for _, b := range blocks {
		s += fmt.Sprintf("%d:%s/%s", b.Position, b.Type, b.Label)
		for _, g := range b.Exercises {
			switch {
			case g.Planned != nil && g.Logged != nil:
				s += fmt.Sprintf("+%s(%d)", g.Planned.Name, len(g.Logged.Sets))
			case g.Planned != nil:
				s += "+" + g.Planned.Name
			case g.Logged != nil:
				s += fmt.Sprintf("+#%d(%d)", g.Logged.ExerciseID, len(g.Logged.Sets))
			}
		}
		if b.DoneAt != nil {
			s += "!"
		}
		s += " "
	}
	return s
}

func logSetIn(t *testing.T, api *twousers.API, u twousers.User, exerciseID uint, block *uint, clientID string, want int) loggedJSON {
	t.Helper()
	body := map[string]any{"client_id": clientID, "date": today(), "exercise_id": exerciseID, "reps": 5, "weight": 100}
	if block != nil {
		body["log_block_id"] = *block
	}
	var out struct {
		Exercise loggedJSON `json:"exercise"`
	}
	api.Do(u, http.MethodPost, "/workout/sets", body).Status(t, want).JSON(t, fresh(&out))
	return out.Exercise
}

func todaysPlan(t *testing.T, api *twousers.API, u twousers.User, name string) planJSON {
	t.Helper()
	plan := newPlan(t, api, u, name)
	dow := int(testutil.Day(0).Weekday())
	api.Do(u, http.MethodPost, fmt.Sprintf("/workout/plans/%d/assign-day", plan.ID), map[string]any{"day_of_week": dow}).Status(t, http.StatusOK)
	return plan
}

func TestLogBlocks_logBlockByBlock(t *testing.T) {
	h, api := workoutAPI(t)
	squat := createExercise(t, api, h.Alice, "Squat", nil)
	plank := createExercise(t, api, h.Alice, "Plank", nil)
	plan := todaysPlan(t, api, h.Alice, "Today")
	base := fmt.Sprintf("/workout/plans/%d", plan.ID)

	if got := viewSummary(dayView(t, api, h.Alice)); got != "" {
		t.Fatalf("an empty plan gives an empty day: %q", got)
	}

	_, mob := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility", "mobility_items": []string{"Leg swings", "Hip circles"}})
	_, upper := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Upper"})
	_, core := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Core"})
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "cardio", "cardio_type": "Bike", "cardio_minutes": 20})
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, upper.ID), map[string]any{"exercise_id": squat.ID}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, core.ID), map[string]any{"exercise_id": plank.ID}).Status(t, http.StatusOK)

	blocks := dayView(t, api, h.Alice)
	if got := viewSummary(blocks); got != "0:mobility/ 1:lifts/Upper+Squat 2:lifts/Core+Plank 3:cardio/ " {
		t.Fatalf("an unstarted day follows the plan: %q", got)
	}
	if blocks[3].PlannedCardio == nil || blocks[3].PlannedCardio.Type != "Bike" || blocks[3].PlannedCardio.Minutes != 20 {
		t.Fatalf("planned cardio: %+v", blocks[3].PlannedCardio)
	}
	logMob, logUpper, logCore, logCardio := blocks[0].ID, blocks[1].ID, blocks[2].ID, blocks[3].ID
	if blocks[0].PlanBlockID == nil || *blocks[0].PlanBlockID != mob.ID {
		t.Fatalf("log block points at its plan block: %+v", blocks[0])
	}

	var mobOut struct{ Block logBlockJSON }
	api.Do(h.Alice, http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/mobility", logMob), map[string]any{"checked": []string{"Hip circles", "Not listed"}}).
		Status(t, http.StatusOK).JSON(t, fresh(&mobOut))
	if got := mobOut.Block.MobilityChecked; len(got) != 1 || got[0] != "Hip circles" {
		t.Fatalf("checked: %q", got)
	}
	api.Do(h.Alice, http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/mobility", logUpper), map[string]any{"checked": []string{}}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/workout/logs/blocks/%d", logMob), map[string]any{"done": true}).Status(t, http.StatusOK)

	logSetIn(t, api, h.Alice, squat.ID, nil, "0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4b01", http.StatusOK)
	logSetIn(t, api, h.Alice, plank.ID, nil, "0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4b02", http.StatusOK)
	inCore := logSetIn(t, api, h.Alice, squat.ID, &logCore, "0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4b03", http.StatusOK)
	logSetIn(t, api, h.Alice, squat.ID, nil, "0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4b04", http.StatusOK)
	logSetIn(t, api, h.Alice, squat.ID, &logCardio, "0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4b05", http.StatusBadRequest)
	logSetIn(t, api, h.Alice, squat.ID, &logUpper, "0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4b03", http.StatusConflict)

	blocks = dayView(t, api, h.Alice)
	want := fmt.Sprintf("0:mobility/! 1:lifts/Upper+Squat(2) 2:lifts/Core+Plank(1)+#%d(1) 3:cardio/ ", squat.ID)
	if got := viewSummary(blocks); got != want {
		t.Fatalf("same exercise in two blocks stays apart:\n got %q\nwant %q", got, want)
	}

	var cardioOut struct {
		Cardio struct {
			Type    string `json:"type"`
			Minutes int    `json:"minutes"`
		}
	}
	api.Do(h.Alice, http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/cardio", logCardio), map[string]any{"minutes": 18}).Status(t, http.StatusOK).JSON(t, fresh(&cardioOut))
	if cardioOut.Cardio.Type != "Bike" || cardioOut.Cardio.Minutes != 18 {
		t.Fatalf("cardio takes the plan block's type: %+v", cardioOut.Cardio)
	}
	api.Do(h.Alice, http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/cardio", logUpper), map[string]any{"minutes": 18}).Status(t, http.StatusBadRequest)

	var added struct{ Block logBlockJSON }
	api.Do(h.Alice, http.MethodPost, "/workout/logs/blocks?date="+today(), map[string]any{"type": "cardio", "label": "Extra"}).Status(t, http.StatusCreated).JSON(t, &added)
	if added.Block.PlanBlockID != nil || added.Block.Position != 4 {
		t.Fatalf("an added block is the day's only: %+v", added.Block)
	}
	api.Do(h.Alice, http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/cardio", added.Block.ID), map[string]any{"minutes": 10}).Status(t, http.StatusOK).JSON(t, fresh(&cardioOut))
	if cardioOut.Cardio.Type != "Cardio" {
		t.Fatalf("unplanned cardio defaults its type: %+v", cardioOut.Cardio)
	}
	var planOut struct{ Plan blockPlanJSON }
	api.Do(h.Alice, http.MethodPatch, base, map[string]any{"name": "Today"}).Status(t, http.StatusOK).JSON(t, &planOut)
	if len(planOut.Plan.Blocks) != 4 {
		t.Fatalf("adding a block to the day changed the plan: %s", blockSummary(planOut.Plan))
	}

	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility", "label": "Later"})
	if got := len(dayView(t, api, h.Alice)); got != 5 {
		t.Fatalf("a started day keeps its own blocks when the plan changes: %d", got)
	}

	var ex struct{ Exercise loggedJSON }
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/workout/logs/blocks/%d/exercises", logCore), map[string]any{"exercise_id": squat.ID}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/workout/logs/blocks/%d/exercises", logUpper), map[string]any{"exercise_id": plank.ID}).Status(t, http.StatusOK).JSON(t, &ex)
	if len(ex.Exercise.Sets) != 0 {
		t.Fatalf("added exercise: %+v", ex.Exercise)
	}
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/workout/logs/blocks/%d/exercises/%d", logCore, squat.ID), nil).Status(t, http.StatusOK)
	if n := count(t, h, "SELECT count(*) FROM logged_sets WHERE logged_exercise_id = ?", inCore.ID); n != 0 {
		t.Fatalf("removed exercise kept %d sets", n)
	}

	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/workout/logs/blocks/%d", logUpper), nil).Status(t, http.StatusNoContent)
	blocks = dayView(t, api, h.Alice)
	if got := viewSummary(blocks); got != "0:mobility/! 1:lifts/Core+Plank(1) 2:cardio/ 3:cardio/Extra " {
		t.Fatalf("after deleting a block: %q", got)
	}
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/workout/logs/blocks/%d", logMob), map[string]any{"done": false, "label": "Warmup"}).Status(t, http.StatusOK).JSON(t, fresh(&mobOut))
	if mobOut.Block.DoneAt != nil || mobOut.Block.Label != "Warmup" {
		t.Fatalf("undone: %+v", mobOut.Block)
	}

	for _, id := range []uint{logCore, logCore + 1000} {
		b := fmt.Sprintf("/workout/logs/blocks/%d", id)
		api.Do(h.Bob, http.MethodPatch, b, map[string]any{"done": true}).NotFound(t)
		api.Do(h.Bob, http.MethodDelete, b, nil).NotFound(t)
		api.Do(h.Bob, http.MethodPut, b+"/cardio", map[string]any{"minutes": 5}).NotFound(t)
		api.Do(h.Bob, http.MethodPut, b+"/mobility", map[string]any{"checked": []string{}}).NotFound(t)
		api.Do(h.Bob, http.MethodPost, b+"/exercises", map[string]any{"exercise_id": squat.ID}).NotFound(t)
		api.Do(h.Bob, http.MethodDelete, fmt.Sprintf("%s/exercises/%d", b, plank.ID), nil).NotFound(t)
	}
	logSetIn(t, api, h.Bob, squat.ID, &logCore, bobSet, http.StatusNotFound)
}

func TestLogBlocks_switchPlanKeepsStartedBlocks(t *testing.T) {
	h, api := workoutAPI(t)
	squat := createExercise(t, api, h.Alice, "Squat", nil)
	first := todaysPlan(t, api, h.Alice, "First")
	addPlanBlock(t, api, h.Alice, first.ID, map[string]any{"type": "mobility", "mobility_items": []string{"Cat-cow"}})
	_, lifts := addPlanBlock(t, api, h.Alice, first.ID, map[string]any{"type": "lifts"})
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/workout/plans/%d/blocks/%d/exercises", first.ID, lifts.ID), map[string]any{"exercise_id": squat.ID}).Status(t, http.StatusOK)
	second := newPlan(t, api, h.Alice, "Second")
	addPlanBlock(t, api, h.Alice, second.ID, map[string]any{"type": "cardio", "cardio_type": "Row"})

	dayView(t, api, h.Alice)
	logSetIn(t, api, h.Alice, squat.ID, nil, aliceSet, http.StatusOK)

	var out struct {
		Blocks []logBlockJSON `json:"blocks"`
	}
	api.Do(h.Alice, http.MethodPatch, "/workout/logs/switch-plan?date="+today(), map[string]any{"plan_id": second.ID}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if got := viewSummary(out.Blocks); got != "0:lifts/+#"+fmt.Sprint(squat.ID)+"(1) 1:cardio/ " {
		t.Fatalf("switch keeps the started lifts block, drops the untouched warmup: %q", got)
	}
	api.Do(h.Alice, http.MethodPatch, "/workout/logs/switch-plan?date="+today(), map[string]any{"plan_id": first.ID}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if got := viewSummary(out.Blocks); got != "0:lifts/+Squat(1) 1:mobility/ " {
		t.Fatalf("switching back reuses the started lifts block instead of adding a second one: %q", got)
	}
	api.Do(h.Alice, http.MethodPatch, "/workout/logs/switch-plan?date="+today(), map[string]any{"plan_id": nil}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if len(out.Blocks) != 1 {
		t.Fatalf("no plan keeps only started blocks: %q", viewSummary(out.Blocks))
	}
}

func TestLogBlocks_unstartedDayFollowsDeletedPlanBlock(t *testing.T) {
	h, api := workoutAPI(t)
	plan := todaysPlan(t, api, h.Alice, "Today")
	_, warmup := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility", "mobility_items": []string{"Cat-cow"}})
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Main"})

	if got := viewSummary(dayView(t, api, h.Alice)); got != "0:mobility/ 1:lifts/Main " {
		t.Fatalf("day copies the plan: %q", got)
	}
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/workout/plans/%d/blocks/%d", plan.ID, warmup.ID), nil).Status(t, http.StatusOK)
	if got := viewSummary(dayView(t, api, h.Alice)); got != "0:lifts/Main " {
		t.Fatalf("an unstarted day drops a deleted plan block: %q", got)
	}
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "cardio", "cardio_type": "Bike"})
	if got := viewSummary(dayView(t, api, h.Alice)); got != "0:lifts/Main 1:cardio/ " {
		t.Fatalf("and keeps following the plan: %q", got)
	}
}

func TestLogBlocks_editedUntouchedBlockSurvivesReload(t *testing.T) {
	h, api := workoutAPI(t)
	plan := todaysPlan(t, api, h.Alice, "Today")
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility", "mobility_items": []string{"A", "B"}})
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts"})

	mob := dayView(t, api, h.Alice)[0]
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/workout/logs/blocks/%d", mob.ID), map[string]any{"mobility_items": []string{"A", "B", "C"}}).Status(t, http.StatusOK)
	got := dayView(t, api, h.Alice)
	if got[0].ID != mob.ID || len(got[0].MobilityItems) != 3 {
		t.Fatalf("a log-only edit is kept on reload: %+v", got[0])
	}
}

func TestLogBlocks_pastDayKeepsItsBlocks(t *testing.T) {
	h, api := workoutAPI(t)
	plan := todaysPlan(t, api, h.Alice, "Today")
	_, warmup := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility", "mobility_items": []string{"Cat-cow"}})
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Main"})

	past := testutil.Day(7).String()
	pastView := func() string {
		var out struct {
			Blocks []logBlockJSON `json:"blocks"`
		}
		api.Do(h.Alice, http.MethodGet, "/workout/logs/previous?date="+past, nil).Status(t, http.StatusOK).JSON(t, fresh(&out))
		return viewSummary(out.Blocks)
	}
	if got := pastView(); got != "0:mobility/ 1:lifts/Main " {
		t.Fatalf("the past day copies the plan: %q", got)
	}
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "cardio", "cardio_type": "Bike"})
	if got := pastView(); got != "0:mobility/ 1:lifts/Main " {
		t.Fatalf("a past day doesn't follow later plan edits: %q", got)
	}
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/workout/plans/%d/blocks/%d", plan.ID, warmup.ID), nil).Status(t, http.StatusOK)
	if got := pastView(); got != "0:mobility/ 1:lifts/Main " {
		t.Fatalf("deleting a plan block leaves past days alone: %q", got)
	}
	if got := viewSummary(dayView(t, api, h.Alice)); got != "0:lifts/Main 1:cardio/ " {
		t.Fatalf("today still follows the plan: %q", got)
	}
}

func TestLogBlocks_minutesOnlyCardioIsPlanned(t *testing.T) {
	h, api := workoutAPI(t)
	plan := todaysPlan(t, api, h.Alice, "Today")
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "cardio", "cardio_minutes": 30})
	b := dayView(t, api, h.Alice)[0]
	if b.PlannedCardio == nil || b.PlannedCardio.Minutes != 30 || b.PlannedCardio.Type != "Cardio" {
		t.Fatalf("planned cardio: %+v", b.PlannedCardio)
	}
}

func TestLogBlocks_skipMarks(t *testing.T) {
	h, api := workoutAPI(t)
	squat := createExercise(t, api, h.Alice, "Squat", nil)
	bench := createExercise(t, api, h.Alice, "Bench", nil)
	plan := todaysPlan(t, api, h.Alice, "Today")
	base := fmt.Sprintf("/workout/plans/%d", plan.ID)
	_, lifts := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts"})
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "cardio", "cardio_type": "Bike", "cardio_minutes": 20})
	for _, ex := range []uint{squat.ID, bench.ID} {
		api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, lifts.ID), map[string]any{"exercise_id": ex}).Status(t, http.StatusOK)
	}
	blocks := dayView(t, api, h.Alice)
	logLifts, logCardio := fmt.Sprintf("/workout/logs/blocks/%d", blocks[0].ID), fmt.Sprintf("/workout/logs/blocks/%d", blocks[1].ID)

	var out struct{ Block logBlockJSON }
	api.Do(h.Alice, http.MethodPatch, logLifts, map[string]any{"skipped_exercise_ids": []uint{bench.ID, bench.ID, 0}}).
		Status(t, http.StatusOK).JSON(t, fresh(&out))
	if got := out.Block.SkippedExerciseIDs; len(got) != 1 || got[0] != bench.ID {
		t.Fatalf("skipped exercises are deduped: %v", got)
	}
	api.Do(h.Alice, http.MethodPatch, logCardio, map[string]any{"skipped_exercise_ids": []uint{squat.ID}}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, logCardio, map[string]any{"skipped": true}).Status(t, http.StatusOK).JSON(t, fresh(&out))
	if out.Block.SkippedAt == nil || out.Block.DoneAt != nil {
		t.Fatalf("skipping a block stamps skipped_at only: %+v", out.Block)
	}
	first := dayView(t, api, h.Alice)[1].SkippedAt
	api.Do(h.Alice, http.MethodPatch, logCardio, map[string]any{"skipped": true}).Status(t, http.StatusOK)
	if again := dayView(t, api, h.Alice)[1].SkippedAt; again == nil || *again != *first {
		t.Fatalf("skipping again keeps the first time: %v vs %v", again, *first)
	}
	api.Do(h.Bob, http.MethodPatch, logCardio, map[string]any{"skipped": false}).NotFound(t)

	blocks = dayView(t, api, h.Alice)
	if len(blocks[0].SkippedExerciseIDs) != 1 || blocks[1].SkippedAt == nil {
		t.Fatalf("marks are in the day view: %+v / %+v", blocks[0], blocks[1])
	}
	api.Do(h.Alice, http.MethodPatch, logCardio, map[string]any{"skipped": false}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPatch, logLifts, map[string]any{"skipped_exercise_ids": []uint{}}).Status(t, http.StatusOK)
	blocks = dayView(t, api, h.Alice)
	if blocks[0].SkippedExerciseIDs != nil || blocks[1].SkippedAt != nil {
		t.Fatalf("marks clear: %+v / %+v", blocks[0], blocks[1])
	}
}
