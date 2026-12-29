package timetrack

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/database/twousers"
)

// Two-user tests (Postgres only, TEST_DATABASE_URL): Alice's time, Bob's token.

type body = map[string]any

type blockJSON struct {
	ID             uint   `json:"id"`
	Kind           string `json:"kind"`
	StartsAt       string `json:"starts_at"`
	EndsAt         string `json:"ends_at"`
	PlannedBlockID *uint  `json:"planned_block_id"`
}

func timeAPI(t *testing.T) (*twousers.Harness, *twousers.API) {
	h := twousers.New(t)
	return h, h.RouterAt("/time", Register)
}

func addCategory(t *testing.T, api *twousers.API, u twousers.User, name string) uint {
	t.Helper()
	var out struct{ Category struct{ ID uint } }
	api.Do(u, http.MethodPost, "/categories", body{"name": name, "color": 1}).Status(t, http.StatusOK).JSON(t, &out)
	return out.Category.ID
}

func block(kind Kind, category uint, start, end string) body {
	return body{"kind": kind, "category_id": category, "starts_at": start, "ends_at": end}
}

func addBlock(t *testing.T, api *twousers.API, u twousers.User, in body) blockJSON {
	t.Helper()
	var out struct{ Block blockJSON }
	api.Do(u, http.MethodPost, "/blocks", in).Status(t, http.StatusOK).JSON(t, &out)
	return out.Block
}

func blocksOn(t *testing.T, api *twousers.API, u twousers.User, day string) []blockJSON {
	t.Helper()
	var out struct{ Blocks []blockJSON }
	api.Do(u, http.MethodGet, "/blocks?from="+day+"&to="+day, nil).Status(t, http.StatusOK).JSON(t, &out)
	return out.Blocks
}

func TestBlocks_aLayerNeverOverlaps(t *testing.T) {
	h, api := timeAPI(t)
	work := addCategory(t, api, h.Alice, "Work")
	first := addBlock(t, api, h.Alice, block(Actual, work, "2026-01-15T09:00", "2026-01-15T11:00"))

	api.Do(h.Alice, http.MethodPost, "/blocks", block(Actual, work, "2026-01-15T10:45", "2026-01-15T12:00")).Status(t, http.StatusConflict)
	next := addBlock(t, api, h.Alice, block(Actual, work, "2026-01-15T11:00", "2026-01-15T12:00"))
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-15T09:30", "2026-01-15T11:30"))

	path := fmt.Sprintf("/blocks/%d", next.ID)
	api.Do(h.Alice, http.MethodPut, path, block(Actual, work, "2026-01-15T10:00", "2026-01-15T12:00")).Status(t, http.StatusConflict)
	api.Do(h.Alice, http.MethodPut, path, block(Actual, work, "2026-01-15T11:15", "2026-01-15T12:15")).Status(t, http.StatusOK)

	bobs := addCategory(t, api, h.Bob, "Work")
	addBlock(t, api, h.Bob, block(Actual, bobs, first.StartsAt, first.EndsAt))
}

func TestBlocks_theDatabaseRefusesAnOverlap(t *testing.T) {
	h, api := timeAPI(t)
	work := addCategory(t, api, h.Alice, "Work")
	addBlock(t, api, h.Alice, block(Actual, work, "2026-01-15T09:00", "2026-01-15T11:00"))

	err := h.Owner.Exec(`INSERT INTO time_blocks (created_at, updated_at, user_id, kind, category_id, starts_at, ends_at)
		VALUES (now(), now(), ?, 'actual', ?, '2026-01-15 10:00', '2026-01-15 12:00')`, h.Alice.ID, work).Error
	if blockError(err) != ErrOverlap {
		t.Fatalf("overlapping insert = %v, want the exclusion constraint", err)
	}
}

func TestBlocks_sleepIsInBothDaysItTouches(t *testing.T) {
	h, api := timeAPI(t)
	sleep := addCategory(t, api, h.Alice, "Sleep")
	addBlock(t, api, h.Alice, block(Actual, sleep, "2026-01-14T23:00", "2026-01-15T07:00"))

	for day, want := range map[string]int{"2026-01-13": 0, "2026-01-14": 1, "2026-01-15": 1, "2026-01-16": 0} {
		got := blocksOn(t, api, h.Alice, day)
		if len(got) != want {
			t.Errorf("%s has %d blocks, want %d", day, len(got), want)
		}
		if len(got) == 1 && (got[0].StartsAt != "2026-01-14T23:00" || got[0].EndsAt != "2026-01-15T07:00") {
			t.Errorf("%s: %+v, want the times as they were sent", day, got[0])
		}
	}
}

func TestBlocks_deletingThePlanKeepsTheLog(t *testing.T) {
	h, api := timeAPI(t)
	gym := addCategory(t, api, h.Alice, "Gym")
	plan := addBlock(t, api, h.Alice, block(Planned, gym, "2026-01-15T12:00", "2026-01-15T13:00"))
	in := block(Actual, gym, "2026-01-15T12:15", "2026-01-15T13:00")
	in["planned_block_id"] = plan.ID
	log := addBlock(t, api, h.Alice, in)
	if log.PlannedBlockID == nil || *log.PlannedBlockID != plan.ID {
		t.Fatalf("logged %+v, want it linked to plan %d", log, plan.ID)
	}

	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/blocks/%d", plan.ID), nil).Status(t, http.StatusNoContent)
	got := blocksOn(t, api, h.Alice, "2026-01-15")
	if len(got) != 1 || got[0].ID != log.ID || got[0].PlannedBlockID != nil {
		t.Fatalf("after deleting the plan: %+v, want only the unlinked log", got)
	}
}

func TestBlocks_badInput(t *testing.T) {
	h, api := timeAPI(t)
	work := addCategory(t, api, h.Alice, "Work")
	log := addBlock(t, api, h.Alice, block(Actual, work, "2026-01-15T06:00", "2026-01-15T07:00"))
	linked := func(kind Kind, to uint) body {
		in := block(kind, work, "2026-01-15T09:00", "2026-01-15T10:00")
		in["planned_block_id"] = to
		return in
	}
	for name, in := range map[string]body{
		"unknown kind":       block("maybe", work, "2026-01-15T09:00", "2026-01-15T10:00"),
		"ends first":         block(Actual, work, "2026-01-15T10:00", "2026-01-15T09:00"),
		"over a day":         block(Actual, work, "2026-01-15T10:00", "2026-01-16T10:15"),
		"no times":           {"kind": Actual, "category_id": work},
		"a zone":             block(Actual, work, "2026-01-15T09:00:00Z", "2026-01-15T10:00:00Z"),
		"no category":        block(Actual, 0, "2026-01-15T09:00", "2026-01-15T10:00"),
		"plan with a link":   linked(Planned, log.ID),
		"link to a log":      linked(Actual, log.ID),
		"link to a gone row": linked(Actual, 99999),
	} {
		t.Run(name, func(t *testing.T) {
			api.Do(h.Alice, http.MethodPost, "/blocks", in).Status(t, http.StatusBadRequest)
		})
	}
	api.Do(h.Alice, http.MethodGet, "/blocks?from=2026-01-15", nil).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodGet, "/blocks?from=2026-01-15&to=2026-01-14", nil).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodGet, "/blocks?from=2026-01-15&to=2027-01-15", nil).Status(t, http.StatusBadRequest)
}

func TestTime_eachUserSeesOnlyTheirOwn(t *testing.T) {
	h, api := timeAPI(t)
	alices := addCategory(t, api, h.Alice, "Work")
	bobs := addCategory(t, api, h.Bob, "Work")
	plan := addBlock(t, api, h.Alice, block(Planned, alices, "2026-01-15T09:00", "2026-01-15T10:00"))

	if got := blocksOn(t, api, h.Bob, "2026-01-15"); len(got) != 0 {
		t.Fatalf("Bob sees %+v, want none", got)
	}
	path := fmt.Sprintf("/blocks/%d", plan.ID)
	mine := block(Planned, bobs, "2026-01-15T09:00", "2026-01-15T10:00")
	api.Do(h.Bob, http.MethodPut, path, mine).NotFound(t)
	api.Do(h.Bob, http.MethodDelete, path, nil).NotFound(t)
	api.Do(h.Bob, http.MethodPatch, fmt.Sprintf("/categories/%d", alices), body{"name": "Mine"}).NotFound(t)
	api.Do(h.Bob, http.MethodPost, "/blocks", block(Actual, alices, "2026-01-15T09:00", "2026-01-15T10:00")).Status(t, http.StatusBadRequest)
	link := block(Actual, bobs, "2026-01-15T09:00", "2026-01-15T10:00")
	link["planned_block_id"] = plan.ID
	api.Do(h.Bob, http.MethodPost, "/blocks", link).Status(t, http.StatusBadRequest)
}

func TestCategories_renameArchiveAndDuplicates(t *testing.T) {
	h, api := timeAPI(t)
	work := addCategory(t, api, h.Alice, "Work")
	addCategory(t, api, h.Alice, "Gym")
	path := fmt.Sprintf("/categories/%d", work)

	api.Do(h.Alice, http.MethodPost, "/categories", body{"name": " work "}).Status(t, http.StatusConflict)
	api.Do(h.Alice, http.MethodPatch, path, body{"name": "gym"}).Status(t, http.StatusConflict)
	api.Do(h.Alice, http.MethodPatch, path, body{"name": ""}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, path, body{"color": 6}).Status(t, http.StatusBadRequest)

	var out struct{ Category Category }
	api.Do(h.Alice, http.MethodPatch, path, body{"archived": true}).Status(t, http.StatusOK).JSON(t, &out)
	if out.Category.Name != "Work" || out.Category.Color != 1 || !out.Category.Archived {
		t.Fatalf("archived = %+v, want only archived changed", out.Category)
	}
}

func copyDays(t *testing.T, api *twousers.API, u twousers.User, pairs ...string) (ids []uint, skipped int) {
	t.Helper()
	in := []body{}
	for i := 0; i < len(pairs); i += 2 {
		in = append(in, body{"from": pairs[i], "to": pairs[i+1]})
	}
	var out CopyResult
	api.Do(u, http.MethodPost, "/plan/copy", body{"pairs": in}).Status(t, http.StatusOK).JSON(t, &out)
	return out.CreatedIDs, out.Skipped
}

func times(blocks []blockJSON) []string {
	out := []string{}
	for _, b := range blocks {
		out = append(out, b.StartsAt+" "+b.EndsAt)
	}
	return out
}

func TestCopyPlan_fitsAroundWhatIsThereAndCanBeUndone(t *testing.T) {
	h, api := timeAPI(t)
	work := addCategory(t, api, h.Alice, "Work")
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-14T23:00", "2026-01-15T07:00")) // the 14th's
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-15T09:00", "2026-01-15T10:00"))
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-15T14:00", "2026-01-15T15:00"))
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-15T23:00", "2026-01-16T07:00"))
	addBlock(t, api, h.Alice, block(Actual, work, "2026-01-15T11:00", "2026-01-15T12:00"))
	kept := addBlock(t, api, h.Alice, block(Planned, work, "2026-01-20T09:30", "2026-01-20T09:45"))

	ids, skipped := copyDays(t, api, h.Alice, "2026-01-15", "2026-01-20")
	if len(ids) != 2 || skipped != 1 {
		t.Fatalf("copied %v, skipped %d, want 2 and 1", ids, skipped)
	}
	want := []string{"2026-01-20T09:30 2026-01-20T09:45", "2026-01-20T14:00 2026-01-20T15:00", "2026-01-20T23:00 2026-01-21T07:00"}
	if got := times(blocksOn(t, api, h.Alice, "2026-01-20")); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("the 20th = %v, want %v", got, want)
	}

	undo := body{"created_ids": ids}
	api.Do(h.Bob, http.MethodPost, "/plan/copy/undo", undo).Status(t, http.StatusNoContent)
	if got := blocksOn(t, api, h.Alice, "2026-01-20"); len(got) != 3 {
		t.Fatalf("Bob's undo left Alice %+v", got)
	}
	api.Do(h.Alice, http.MethodPost, "/plan/copy/undo", undo).Status(t, http.StatusNoContent)
	if got := blocksOn(t, api, h.Alice, "2026-01-20"); len(got) != 1 || got[0].ID != kept.ID {
		t.Fatalf("after undo: %+v, want only the block that was there", got)
	}
}

func TestCopyPlan_readsEverySourceFirst(t *testing.T) {
	h, api := timeAPI(t)
	work := addCategory(t, api, h.Alice, "Work")
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-15T09:00", "2026-01-15T10:00"))
	ids, _ := copyDays(t, api, h.Alice, "2026-01-15", "2026-01-16", "2026-01-16", "2026-01-17")
	if len(ids) != 1 || len(blocksOn(t, api, h.Alice, "2026-01-17")) != 0 {
		t.Fatalf("copied %v, want the 17th to get what the 16th had before", ids)
	}
	if ids, _ := copyDays(t, api, h.Bob, "2026-01-15", "2026-01-16"); len(ids) != 0 {
		t.Fatalf("Bob copied Alice's plan: %v", ids)
	}
	for name, pairs := range map[string][]body{
		"none":        {},
		"onto itself": {{"from": "2026-01-15", "to": "2026-01-15"}},
		"twice":       {{"from": "2026-01-15", "to": "2026-01-18"}, {"from": "2026-01-16", "to": "2026-01-18"}},
		"no day":      {{"from": "2026-01-15"}},
	} {
		t.Run(name, func(t *testing.T) {
			api.Do(h.Alice, http.MethodPost, "/plan/copy", body{"pairs": pairs}).Status(t, http.StatusBadRequest)
		})
	}
}

func TestRepeatBlock_fillsAroundWhatIsThere(t *testing.T) {
	h, api := timeAPI(t)
	work := addCategory(t, api, h.Alice, "Work")
	source := addBlock(t, api, h.Alice, block(Planned, work, "2026-01-12T09:00", "2026-01-12T17:00"))
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-13T12:00", "2026-01-13T13:00")) // in the middle
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-14T08:00", "2026-01-14T18:00")) // all of it
	addBlock(t, api, h.Alice, block(Planned, work, "2026-01-15T09:10", "2026-01-15T10:00")) // leaves 10 minutes before
	log := addBlock(t, api, h.Alice, block(Actual, work, "2026-01-11T09:00", "2026-01-11T17:00"))

	path := fmt.Sprintf("/blocks/%d/repeat", source.ID)
	var out struct{ Blocks []blockJSON }
	api.Do(h.Alice, http.MethodPost, path, body{"by_days": []int{-1, 1, 2, 3}}).Status(t, http.StatusOK).JSON(t, &out)
	want := []string{
		"2026-01-11T09:00 2026-01-11T17:00",
		"2026-01-13T09:00 2026-01-13T12:00", "2026-01-13T13:00 2026-01-13T17:00",
		"2026-01-15T10:00 2026-01-15T17:00",
	}
	if got := times(out.Blocks); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("repeated on %v, want %v", got, want)
	}

	api.Do(h.Bob, http.MethodPost, path, body{"by_days": []int{5}}).NotFound(t)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/blocks/%d/repeat", log.ID), body{"by_days": []int{5}}).NotFound(t)
	for _, bad := range [][]int{{}, {0}, {1, 1}, {400}} {
		api.Do(h.Alice, http.MethodPost, path, body{"by_days": bad}).Status(t, http.StatusBadRequest)
	}
}
