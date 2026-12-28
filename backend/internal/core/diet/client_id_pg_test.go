package diet_test

import (
	"net/http"
	"slices"
	"testing"

	"be-simpletracker/internal/database/twousers"
)

const (
	cidA = "6f1c2c1e-0000-4000-8000-0000000000a1"
	cidB = "6f1c2c1e-0000-4000-8000-0000000000b2"
	cidC = "6f1c2c1e-0000-4000-8000-0000000000c3"
)

type planEditor struct {
	t     *testing.T
	api   *twousers.API
	u     twousers.User
	saved uint
}

func newPlanEditor(t *testing.T, api *twousers.API, u twousers.User) planEditor {
	t.Helper()
	var saved struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, u, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Bowl", "items": []map[string]any{{"food_id": food(t, api, u, "Oats "+u.Username, nil), "amount": 1}},
	}, http.StatusCreated).JSON(t, &saved)
	return planEditor{t, api, u, saved.ID}
}

type plannedRow struct {
	ClientID string `json:"client_id"`
	Order    int    `json:"display_order"`
}

// send returns the day's planned meals after the request, by client_id.
func (e planEditor) send(method, path string, body map[string]any) []string {
	e.t.Helper()
	body["date"] = otherDay
	var got struct {
		Day struct {
			Planned []plannedRow `json:"plannedMeals"`
		} `json:"day"`
	}
	do(e.t, e.api, e.u, method, path, body, http.StatusOK).JSON(e.t, &got)
	p := got.Day.Planned
	slices.SortFunc(p, func(a, b plannedRow) int { return a.Order - b.Order })
	ids := []string{}
	for _, m := range p {
		ids = append(ids, m.ClientID)
	}
	return ids
}

func (e planEditor) add(clientID string) []string {
	e.t.Helper()
	return e.send(http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": e.saved, "client_id": clientID})
}

func (e planEditor) remove(clientID string) []string {
	e.t.Helper()
	return e.send(http.MethodDelete, "/diet/meals/planned", map[string]any{"client_id": clientID})
}

func (e planEditor) reorder(clientIDs ...string) []string {
	e.t.Helper()
	refs := []map[string]any{}
	for _, id := range clientIDs {
		refs = append(refs, map[string]any{"client_id": id})
	}
	return e.send(http.MethodPost, "/diet/meals/planned/reorder", map[string]any{"planned_meals": refs})
}

func expectIDs(t *testing.T, step string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s: planned %v, want %v", step, got, want)
	}
}

func TestPlanned_deleteByClientID(t *testing.T) {
	h, api := dietAPI(t)
	alice, bob := newPlanEditor(t, api, h.Alice), newPlanEditor(t, api, h.Bob)

	alice.add(cidA)
	expectIDs(t, "after the create", alice.remove(cidA))
	expectIDs(t, "again", alice.remove(cidA))
	expectIDs(t, "the create retried", alice.add(cidA))

	expectIDs(t, "before the create", alice.remove(cidB))
	expectIDs(t, "again before the create", alice.remove(cidB))
	expectIDs(t, "the create arriving late", alice.add(cidB))

	expectIDs(t, "bob's own", bob.add(cidB), cidB)
	alice.remove(cidB)
	expectIDs(t, "bob's after alice deleted hers", bob.reorder(cidB), cidB)

	alice.add(cidC)
	do(t, api, h.Alice, http.MethodDelete, "/diet/meals/planned", map[string]any{"client_id": cidC, "date": "2026-03-09"}, http.StatusNotFound)
	expectIDs(t, "deleted from the wrong day", alice.reorder(cidC), cidC)
	do(t, api, h.Alice, http.MethodDelete, "/diet/meals/planned", map[string]any{"client_id": "nope", "date": otherDay}, http.StatusBadRequest)
	do(t, api, h.Alice, http.MethodDelete, "/diet/meals/planned", map[string]any{"date": otherDay}, http.StatusBadRequest)
}

func TestPlanned_reorderByClientID(t *testing.T) {
	h, api := dietAPI(t)
	e := newPlanEditor(t, api, h.Alice)
	e.add(cidA)
	e.add(cidB)
	expectIDs(t, "after the creates", e.reorder(cidB, cidA), cidB, cidA)
	expectIDs(t, "again", e.reorder(cidB, cidA), cidB, cidA)
	expectIDs(t, "before a create", e.reorder(cidC, cidA, cidB), cidA, cidB)
	expectIDs(t, "that create", e.add(cidC), cidA, cidB, cidC)
	e.remove(cidA)
	expectIDs(t, "naming a deleted meal", e.reorder(cidC, cidA, cidB), cidC, cidB)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/reorder",
		map[string]any{"planned_meals": []map[string]any{{"client_id": cidB}}, "date": otherDay}, http.StatusBadRequest)
}
