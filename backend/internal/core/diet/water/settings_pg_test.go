package water

import (
	"context"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"
)

type settingsJSON struct {
	GoalOz      *float64 `json:"goal_oz"`
	DisplayUnit *string  `json:"display_unit"`
	UserID      *uint    `json:"user_id"`
}

func (s settingsJSON) is(goalOz float64, unit string) bool {
	goal, u := 0.0, ""
	if s.GoalOz != nil {
		goal = *s.GoalOz
	}
	if s.DisplayUnit != nil {
		u = *s.DisplayUnit
	}
	return goal == goalOz && u == unit && s.UserID == nil
}

func settingsOf(t *testing.T, res *twousers.Response) settingsJSON {
	t.Helper()
	var out struct{ Settings settingsJSON }
	res.Status(t, http.StatusOK).JSON(t, &out)
	return out.Settings
}

func wantSettings(t *testing.T, res *twousers.Response, goalOz float64, unit string) {
	t.Helper()
	if got := settingsOf(t, res); !got.is(goalOz, unit) {
		t.Fatalf("settings %s, want goal %v unit %q", res.Body, goalOz, unit)
	}
}

func TestSettings_perUserAndPartialSaves(t *testing.T) {
	h, api := presetAPI(t)
	get := func(u twousers.User) *twousers.Response { return api.Do(u, http.MethodGet, "/water/settings", nil) }
	put := func(u twousers.User, body map[string]any) *twousers.Response {
		return api.Do(u, http.MethodPut, "/water/settings", body)
	}

	wantSettings(t, get(h.Alice), 0, "")
	wantSettings(t, put(h.Alice, map[string]any{"display_unit": "ml", "user_id": h.Bob.ID}), 0, "ml")
	wantSettings(t, put(h.Alice, map[string]any{"goal_oz": 100}), 100, "ml")
	wantSettings(t, get(h.Bob), 0, "")
	wantSettings(t, put(h.Bob, map[string]any{"goal_oz": 50}), 50, "")
	wantSettings(t, get(h.Alice), 100, "ml")

	for _, bad := range []map[string]any{{}, {"goal_oz": 0}, {"goal_oz": -3}, {"display_unit": "cups"}} {
		put(h.Alice, bad).Status(t, http.StatusBadRequest)
		api.Do(h.Alice, http.MethodPost, "/water/settings/import", bad).Status(t, http.StatusBadRequest)
	}
	wantSettings(t, get(h.Alice), 100, "ml")
	get(twousers.Anonymous).Status(t, http.StatusUnauthorized)
}

func TestSettings_importOnlyFillsWhatWasNeverChosen(t *testing.T) {
	h, api := presetAPI(t)
	imported := func(body map[string]any) *twousers.Response {
		return api.Do(h.Alice, http.MethodPost, "/water/settings/import", body)
	}
	wantSettings(t, imported(map[string]any{"goal_oz": 100}), 100, "")
	wantSettings(t, imported(map[string]any{"goal_oz": 80, "display_unit": "ml"}), 100, "ml")
	wantSettings(t, imported(map[string]any{"display_unit": "oz"}), 100, "ml")
	wantSettings(t, api.Do(h.Bob, http.MethodGet, "/water/settings", nil), 0, "")
}

func TestSettings_shared(t *testing.T) {
	h, api := presetAPI(t)
	A, B := h.Alice, h.Bob
	grant := func(grants map[sharing.Node]sharing.Access) { h.Share(A, B, sharing.Diet, grants) }
	asBob := func(method, path string, body any) *twousers.Response { return api.DoFor(B, A, method, path, body) }
	refused := func(res *twousers.Response) {
		t.Helper()
		var body struct{ Code string }
		res.Status(t, http.StatusForbidden).JSON(t, &body)
		if body.Code != auth.NotSharedCode {
			t.Fatalf("refused with %s, want %s", res.Body, auth.NotSharedCode)
		}
	}
	goal := func(oz float64) map[string]any { return map[string]any{"goal_oz": oz} }

	api.Do(A, http.MethodPut, "/water/settings", map[string]any{"goal_oz": 100, "display_unit": "ml"}).Status(t, http.StatusOK)
	refused(asBob(http.MethodGet, "/water/settings", nil))

	grant(map[sharing.Node]sharing.Access{sharing.Tracking: sharing.Write})
	refused(asBob(http.MethodGet, "/water/settings", nil))
	h.Owner.Exec(`DELETE FROM access_grants`)

	grant(map[sharing.Node]sharing.Access{sharing.Diet: sharing.Read})
	wantSettings(t, asBob(http.MethodGet, "/water/settings", nil), 100, "ml")
	refused(asBob(http.MethodPut, "/water/settings", goal(10)))

	grant(map[sharing.Node]sharing.Access{sharing.Diet: sharing.Write, sharing.DietPlans: sharing.Read})
	refused(asBob(http.MethodPut, "/water/settings", goal(10)))

	grant(map[sharing.Node]sharing.Access{sharing.Diet: sharing.Write})
	wantSettings(t, asBob(http.MethodPut, "/water/settings", goal(90)), 90, "ml")
	asBob(http.MethodPut, "/water/settings", map[string]any{"display_unit": "oz"}).Status(t, http.StatusBadRequest)
	if res := asBob(http.MethodPost, "/water/settings/import", goal(10)); res.Code < 400 {
		t.Fatalf("bob imported into alice's settings: %d %s", res.Code, res.Body)
	}
	wantSettings(t, api.Do(A, http.MethodGet, "/water/settings", nil), 90, "ml")
	wantSettings(t, api.Do(B, http.MethodGet, "/water/settings", nil), 0, "")
}

// With the app's own checks skipped, row-level security alone follows the diet grants.
func TestSettings_rlsBackstop(t *testing.T) {
	h, api := presetAPI(t)
	api.Do(h.Alice, http.MethodPut, "/water/settings", map[string]any{"goal_oz": 100}).Status(t, http.StatusOK)

	try := func(name string, wantVisible int, wantWrite bool) {
		t.Helper()
		err := h.Run(h.Bob, func(ctx context.Context) error {
			var rows []Settings
			if err := database.From(ctx).Find(&rows).Error; err != nil {
				return err
			}
			if len(rows) != wantVisible {
				t.Errorf("%s: bob sees %d of alice's rows, want %d", name, len(rows), wantVisible)
			}
			res := database.From(ctx).Exec("UPDATE water_settings SET goal_oz = 1 WHERE user_id = ?", h.Alice.ID)
			if (res.RowsAffected == 1) != wantWrite {
				t.Errorf("%s: bob's update touched %d rows, want write %v", name, res.RowsAffected, wantWrite)
			}
			return res.Error
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	share := func(grants map[sharing.Node]sharing.Access) { h.Share(h.Alice, h.Bob, sharing.Diet, grants) }

	try("no grant", 0, false)
	if err := h.Run(h.Bob, func(ctx context.Context) error {
		return database.From(ctx).Exec("INSERT INTO water_settings (user_id, goal_oz) VALUES (?, 1)", h.Admin.ID).Error
	}); err == nil {
		t.Fatal("bob inserted a row for someone else")
	}
	share(map[sharing.Node]sharing.Access{sharing.Diet: sharing.Read})
	try("read", 1, false)
	share(map[sharing.Node]sharing.Access{sharing.Diet: sharing.Write, sharing.DietPlans: sharing.Read})
	try("log", 1, false)
	share(map[sharing.Node]sharing.Access{sharing.Diet: sharing.Write})
	try("manage", 1, true)
	share(nil)
	try("revoked", 0, false)
}
