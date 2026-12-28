package workout_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/userday"
)

type notDueJSON struct {
	PlanID     uint   `json:"plan_id"`
	BlockID    uint   `json:"block_id"`
	BlockType  string `json:"block_type"`
	ExerciseID uint   `json:"exercise_id"`
	Name       string `json:"name"`
	NextIn     int    `json:"next_in"`
}

type frequencyDay struct {
	Blocks []logBlockJSON `json:"blocks"`
	NotDue []notDueJSON   `json:"not_due"`
}

func viewOn(t *testing.T, api *twousers.API, u twousers.User, date string) frequencyDay {
	t.Helper()
	var out frequencyDay
	api.Do(u, http.MethodGet, "/workout/logs/previous?date="+date, nil).Status(t, http.StatusOK).JSON(t, fresh(&out))
	return out
}

func notDueSummary(items []notDueJSON) string {
	parts := []string{}
	for _, it := range items {
		what := it.Name
		if it.BlockID != 0 {
			what = it.BlockType + "/" + it.Name
		}
		parts = append(parts, fmt.Sprintf("%s in %d", what, it.NextIn))
	}
	return strings.Join(parts, ", ")
}

func logSetInBlockOn(t *testing.T, api *twousers.API, u twousers.User, date string, exerciseID, logBlockID uint, clientID string) {
	t.Helper()
	body := map[string]any{"client_id": clientID, "date": date, "exercise_id": exerciseID, "reps": 5, "weight": 100, "log_block_id": logBlockID}
	api.Do(u, http.MethodPost, "/workout/sets", body).Status(t, http.StatusOK)
}

func blockOfType(t *testing.T, day frequencyDay, typ string) logBlockJSON {
	t.Helper()
	for _, b := range day.Blocks {
		if b.Type == typ {
			return b
		}
	}
	t.Fatalf("no %s block in %s", typ, viewSummary(day.Blocks))
	return logBlockJSON{}
}

func TestPlanItemFrequency_countsTrainedSessions(t *testing.T) {
	h, api := workoutAPI(t)
	squat := createExercise(t, api, h.Alice, "Squat", nil)
	maxTest := createExercise(t, api, h.Alice, "Max test", nil)
	plan := newPlan(t, api, h.Alice, "Daily")
	base := fmt.Sprintf("/workout/plans/%d", plan.ID)
	for dow := 0; dow < 7; dow++ {
		api.Do(h.Alice, http.MethodPost, base+"/assign-day", map[string]any{"day_of_week": dow}).Status(t, http.StatusOK)
	}
	addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "mobility", "label": "Hips", "mobility_items": []string{"Cat-cow"},
		"frequency": map[string]any{"every_n": 2, "every_offset": 1}})
	_, main := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Main"})
	for _, ex := range []exerciseJSON{squat, maxTest} {
		api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, main.ID), map[string]any{"exercise_id": ex.ID}).Status(t, http.StatusOK)
	}
	freqPath := fmt.Sprintf("%s/blocks/%d/exercises/%d", base, main.ID, maxTest.ID)
	api.Do(h.Alice, http.MethodPatch, freqPath, map[string]any{"frequency": map[string]any{"every_n": 3, "every_offset": 3}}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, freqPath, map[string]any{"frequency": map[string]any{"every_n": 3, "every_offset": 0}}).Status(t, http.StatusOK)

	day := func(n int) string { return userday.ServerMidnight(20 - n).Format("2006-01-02") }
	expect := func(n int, blocks, notDue string) frequencyDay {
		t.Helper()
		v := viewOn(t, api, h.Alice, day(n))
		if got := viewSummary(v.Blocks); got != blocks {
			t.Fatalf("day %d blocks: %q, want %q", n, got, blocks)
		}
		if got := notDueSummary(v.NotDue); got != notDue {
			t.Fatalf("day %d not due: %q, want %q", n, got, notDue)
		}
		return v
	}

	v := expect(1, "1:lifts/Main+Squat+Max test ", "mobility/Hips in 1")
	logSetInBlockOn(t, api, h.Alice, day(1), squat.ID, blockOfType(t, v, "lifts").ID, clientID(9001))

	expect(2, "0:mobility/Hips 1:lifts/Main+Squat ", "Max test in 2")
	v = expect(3, "0:mobility/Hips 1:lifts/Main+Squat ", "Max test in 2")
	api.Do(h.Alice, http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/mobility", blockOfType(t, v, "mobility").ID),
		map[string]any{"checked": []string{"Cat-cow"}}).Status(t, http.StatusOK)

	v = expect(4, "1:lifts/Main+Squat ", "mobility/Hips in 1, Max test in 1")
	logSetInBlockOn(t, api, h.Alice, day(4), maxTest.ID, blockOfType(t, v, "lifts").ID, clientID(9002))
	expect(4, "1:lifts/Main+Squat+Max test(1) ", "mobility/Hips in 1")

	expect(5, "0:mobility/Hips 1:lifts/Main+Squat+Max test ", "")

	v = viewOn(t, api, h.Alice, day(2))
	logSetInBlockOn(t, api, h.Alice, day(2), squat.ID, blockOfType(t, v, "lifts").ID, clientID(9003))
	expect(5, "1:lifts/Main+Squat ", "mobility/Hips in 1, Max test in 2")
}

func TestPlanItemFrequency_survivesBlockUndo(t *testing.T) {
	h, api := workoutAPI(t)
	maxTest := createExercise(t, api, h.Alice, "Max test", nil)
	plan := newPlan(t, api, h.Alice, "Undo")
	base := fmt.Sprintf("/workout/plans/%d", plan.ID)
	_, main := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Main", "frequency": map[string]any{"every_n": 4, "every_offset": 2}})
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, main.ID), map[string]any{"exercise_id": maxTest.ID}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("%s/blocks/%d/exercises/%d", base, main.ID, maxTest.ID),
		map[string]any{"frequency": map[string]any{"every_n": 3, "every_offset": 1}}).Status(t, http.StatusOK)

	type frequencyJSON struct {
		EveryN      int `json:"every_n"`
		EveryOffset int `json:"every_offset"`
	}
	var deleted struct {
		Block struct {
			Frequency frequencyJSON `json:"frequency"`
			Exercises []struct {
				ID        uint           `json:"ID"`
				Frequency *frequencyJSON `json:"frequency"`
			} `json:"exercises"`
		} `json:"block"`
	}
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("%s/blocks/%d", base, main.ID), nil).Status(t, http.StatusOK).JSON(t, &deleted)
	if deleted.Block.Frequency != (frequencyJSON{4, 2}) || len(deleted.Block.Exercises) != 1 ||
		deleted.Block.Exercises[0].Frequency == nil || *deleted.Block.Exercises[0].Frequency != (frequencyJSON{3, 1}) {
		t.Fatalf("the deleted block carries its frequencies: %+v", deleted.Block)
	}

	var restored struct {
		Plan struct {
			Blocks []struct {
				Frequency frequencyJSON `json:"frequency"`
				Exercises []struct {
					Frequency *frequencyJSON `json:"frequency"`
				} `json:"exercises"`
			} `json:"blocks"`
		} `json:"plan"`
	}
	api.Do(h.Alice, http.MethodPost, base+"/blocks", map[string]any{
		"type": "lifts", "label": "Main", "position": 0, "exercise_ids": []uint{maxTest.ID},
		"frequency":          deleted.Block.Frequency,
		"exercise_frequency": map[string]any{fmt.Sprint(maxTest.ID): deleted.Block.Exercises[0].Frequency},
	}).Status(t, http.StatusCreated).JSON(t, &restored)
	b := restored.Plan.Blocks
	if len(b) != 1 || b[0].Frequency != (frequencyJSON{4, 2}) || len(b[0].Exercises) != 1 || *b[0].Exercises[0].Frequency != (frequencyJSON{3, 1}) {
		t.Fatalf("undo restores both frequencies: %+v", b)
	}
}

func TestPlanItemFrequency_weeksAndMonths(t *testing.T) {
	h, api := workoutAPI(t)
	squat := createExercise(t, api, h.Alice, "Squat", nil)
	deload := createExercise(t, api, h.Alice, "Deload", nil)
	maxTest := createExercise(t, api, h.Alice, "Max test", nil)
	plan := newPlan(t, api, h.Alice, "Daily")
	base := fmt.Sprintf("/workout/plans/%d", plan.ID)
	for dow := 0; dow < 7; dow++ {
		api.Do(h.Alice, http.MethodPost, base+"/assign-day", map[string]any{"day_of_week": dow}).Status(t, http.StatusOK)
	}
	_, main := addPlanBlock(t, api, h.Alice, plan.ID, map[string]any{"type": "lifts", "label": "Main"})
	for _, ex := range []exerciseJSON{squat, deload, maxTest} {
		api.Do(h.Alice, http.MethodPost, fmt.Sprintf("%s/blocks/%d/exercises", base, main.ID), map[string]any{"exercise_id": ex.ID}).Status(t, http.StatusOK)
	}
	freq := func(ex exerciseJSON, f map[string]any, status int) {
		t.Helper()
		api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("%s/blocks/%d/exercises/%d", base, main.ID, ex.ID), map[string]any{"frequency": f}).Status(t, status)
	}
	freq(deload, map[string]any{"every_n": 2, "every_offset": 0, "every_unit": "fortnight"}, http.StatusBadRequest)
	// The week of Sunday 2026-01-04 is week 2922 since the epoch, so offset 0 of 2 puts Deload on it.
	freq(deload, map[string]any{"every_n": 2, "every_offset": 0, "every_unit": "week"}, http.StatusOK)
	freq(maxTest, map[string]any{"every_n": 1, "every_offset": 0, "every_unit": "month"}, http.StatusOK)

	type nextJSON struct {
		Name   string `json:"name"`
		Unit   string `json:"every_unit"`
		NextOn string `json:"next_on"`
	}
	expect := func(date, blocks, notDue string) frequencyDay {
		t.Helper()
		v := viewOn(t, api, h.Alice, date)
		if got := viewSummary(v.Blocks); got != blocks {
			t.Fatalf("%s blocks: %q, want %q", date, got, blocks)
		}
		var raw struct {
			NotDue []nextJSON `json:"not_due"`
		}
		api.Do(h.Alice, http.MethodGet, "/workout/logs/previous?date="+date, nil).Status(t, http.StatusOK).JSON(t, &raw)
		parts := []string{}
		for _, it := range raw.NotDue {
			parts = append(parts, it.Name+" "+it.Unit+" "+it.NextOn)
		}
		if got := strings.Join(parts, ", "); got != notDue {
			t.Fatalf("%s not due: %q, want %q", date, got, notDue)
		}
		return v
	}
	sessions := func(date string, want string) {
		t.Helper()
		var info struct {
			NextSession int     `json:"next_session"`
			LastOn      *string `json:"last_on"`
		}
		api.Do(h.Alice, http.MethodGet, base+"/sessions?date="+date, nil).Status(t, http.StatusOK).JSON(t, fresh(&info))
		last := "none"
		if info.LastOn != nil {
			last = *info.LastOn
		}
		if got := fmt.Sprintf("%d %s", info.NextSession, last); got != want {
			t.Fatalf("sessions as of %s: %q, want %q", date, got, want)
		}
	}

	sessions("2026-01-06", "1 none")
	v := expect("2026-01-06", "0:lifts/Main+Squat+Deload+Max test ", "")
	logSetInBlockOn(t, api, h.Alice, "2026-01-06", squat.ID, blockOfType(t, v, "lifts").ID, clientID(9101))
	sessions("2026-01-06", "2 2026-01-06")
	sessions("2026-01-08", "2 2026-01-06")

	expect("2026-01-06", "0:lifts/Main+Squat(1)+Deload+Max test ", "")
	expect("2026-01-08", "0:lifts/Main+Squat ", "Deload week 2026-01-18, Max test month 2026-02-01")
	expect("2026-01-13", "0:lifts/Main+Squat ", "Deload week 2026-01-18, Max test month 2026-02-01")
	expect("2026-01-19", "0:lifts/Main+Squat+Deload ", "Max test month 2026-02-01")
	expect("2026-02-02", "0:lifts/Main+Squat+Deload+Max test ", "")
	expect("2026-02-09", "0:lifts/Main+Squat+Max test ", "Deload week 2026-02-15")

	var bobs struct {
		NextSession int `json:"next_session"`
	}
	api.Do(h.Bob, http.MethodGet, base+"/sessions?date=2026-01-08", nil).Status(t, http.StatusOK).JSON(t, &bobs)
	if bobs.NextSession != 1 {
		t.Fatalf("another user's plan reads as never trained, got next session %d", bobs.NextSession)
	}
	api.Do(h.Alice, http.MethodGet, base+"/sessions?date=soon", nil).Status(t, http.StatusBadRequest)
}
