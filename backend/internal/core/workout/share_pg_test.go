package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"
)

// Gym shared with a grant (simple-track-173.5): Bob acts on Alice's gym with X-Owner.

func TestGymShared(t *testing.T) {
	h, api := workoutAPI(t)
	A, B := h.Alice, h.Bob
	view := map[sharing.Node]sharing.Access{sharing.Gym: sharing.Read}
	log := map[sharing.Node]sharing.Access{sharing.Gym: sharing.Write, sharing.GymPlans: sharing.Read}
	manage := map[sharing.Node]sharing.Access{sharing.Gym: sharing.Write}
	grant := func(grants map[sharing.Node]sharing.Access) { h.Share(A, B, sharing.Gym, grants) }
	refused := func(rec *twousers.Response, need string) {
		t.Helper()
		var body struct{ Code, Node, Access string }
		rec.JSON(t, &body)
		if rec.Code != http.StatusForbidden || body.Code != auth.NotSharedCode || body.Node+":"+body.Access != need {
			t.Fatalf("%d %s, want 403 not_shared needing %s", rec.Code, rec.Body, need)
		}
	}
	viewFor := func(u twousers.User) []logBlockJSON {
		t.Helper()
		var out struct {
			Blocks []logBlockJSON `json:"blocks"`
		}
		api.DoFor(u, A, http.MethodGet, "/workout/logs/previous?date="+today(), nil).Status(t, http.StatusOK).JSON(t, fresh(&out))
		return out.Blocks
	}
	set := func(clientID string) map[string]any {
		return map[string]any{"client_id": clientID, "date": today(), "exercise_id": 0, "reps": 5, "weight": 100}
	}

	squat := createExercise(t, api, A, "Squat", nil)
	plan := todaysPlan(t, api, A, "Legs")
	_, block := addPlanBlock(t, api, A, plan.ID, map[string]any{"type": "lifts", "label": "Main"})
	api.Do(A, http.MethodPost, fmt.Sprintf("/workout/plans/%d/blocks/%d/exercises", plan.ID, block.ID), map[string]any{"exercise_id": squat.ID}).
		Status(t, http.StatusOK)
	body := set(aliceSet)
	body["exercise_id"] = squat.ID

	refused(api.DoFor(B, A, http.MethodGet, "/workout/logs/previous?date="+today(), nil), "gym:read")

	// View. Alice hasn't opened today: Bob's read creates her log and copies her routine's blocks.
	grant(view)
	if got := viewSummary(viewFor(B)); got != "0:lifts/Main+Squat " {
		t.Fatalf("bob's view of alice's day: %q", got)
	}
	if n := count(t, h, `SELECT count(*) FROM workout_logs WHERE user_id = ?`, A.ID); n != 1 {
		t.Fatalf("alice has %d workout logs, want the one bob's read opened", n)
	}
	if got := viewSummary(dayView(t, api, A)); got != "0:lifts/Main+Squat " {
		t.Fatalf("alice's own view: %q", got)
	}
	var progs struct{ Programs []programJSON }
	api.DoFor(B, A, http.MethodGet, "/workout/programs", nil).Status(t, http.StatusOK).JSON(t, &progs)
	if len(progs.Programs) != 1 || len(progs.Programs[0].Plans) != 1 {
		t.Fatalf("bob sees alice's programs %+v", progs.Programs)
	}
	refused(api.DoFor(B, A, http.MethodPost, "/workout/sets", body), "gym:write")

	// Alice changes the routine: Bob's view doesn't re-copy her blocks; her own does.
	api.Do(A, http.MethodPatch, fmt.Sprintf("/workout/plans/%d/blocks/%d", plan.ID, block.ID), map[string]any{"label": "Heavy"}).Status(t, http.StatusOK)
	if got := viewSummary(viewFor(B)); got != "0:lifts/Main+Squat " {
		t.Fatalf("bob's view synced alice's log: %q", got)
	}
	if got := viewSummary(dayView(t, api, A)); got != "0:lifts/Heavy+Squat " {
		t.Fatalf("alice's own view after the change: %q", got)
	}

	// Log: Bob's sets and cardio land in Alice's log, marked as his.
	grant(log)
	blocks := viewFor(B)
	body["log_block_id"] = blocks[0].ID
	api.DoFor(B, A, http.MethodPost, "/workout/sets", body).Status(t, http.StatusOK)
	var added struct {
		Block struct {
			ID uint `json:"id"`
		} `json:"block"`
	}
	api.DoFor(B, A, http.MethodPost, "/workout/logs/blocks?date="+today(), map[string]any{"type": "cardio"}).Status(t, http.StatusCreated).JSON(t, &added)
	api.DoFor(B, A, http.MethodPut, fmt.Sprintf("/workout/logs/blocks/%d/cardio", added.Block.ID), map[string]any{"type": "Bike", "minutes": 20}).
		Status(t, http.StatusOK)
	for _, tbl := range []string{"logged_exercises", "logged_sets", "cardios"} {
		if n := count(t, h, `SELECT count(*) FROM `+tbl+` WHERE user_id = ? AND logged_by = ?`, A.ID, B.ID); n != 1 {
			t.Fatalf("%s: %d of alice's rows logged by bob, want 1", tbl, n)
		}
	}
	var prog struct {
		Progression []struct {
			Weight float32 `json:"weight"`
		} `json:"progression"`
	}
	api.DoFor(B, A, http.MethodGet, fmt.Sprintf("/workout/exercises/progression/%d", squat.ID), nil).Status(t, http.StatusOK).JSON(t, &prog)
	if len(prog.Progression) != 1 || prog.Progression[0].Weight != 100 {
		t.Fatalf("bob's view of alice's squat progression: %+v", prog.Progression)
	}

	progBody := map[string]any{"name": "Arms"}
	path := fmt.Sprintf("/workout/programs/%d/plans", progs.Programs[0].ID)
	refused(api.DoFor(B, A, http.MethodPost, path, progBody), "gym.plans:write")

	// Row-level security holds on its own: with the app's checks skipped, a log grant still can't
	// write Alice's programs.
	ctx, end := h.Ctx(B)
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	if err := database.From(ctx).Create(&models.WorkoutProgram{Name: "Sneaky"}).Error; err == nil {
		t.Fatal("bob wrote alice's program with a log grant")
	}
	_ = end(false)

	// Manage.
	grant(manage)
	api.DoFor(B, A, http.MethodPost, path, progBody).Status(t, http.StatusCreated)
	if got := programs(t, api, A); len(got[0].Plans) != 2 {
		t.Fatalf("alice's routines %+v, want bob's arms added", got[0].Plans)
	}

	// Revoked: refused, and row-level security shows Bob nothing of Alice's. (Gym is core, so
	// there's no feature to turn off.)
	h.Owner.Exec(`DELETE FROM access_grants`)
	refused(api.DoFor(B, A, http.MethodGet, "/workout/logs/previous?date="+today(), nil), "gym:read")
	ctx, end = h.Ctx(B)
	defer func() { _ = end(false) }()
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	var visible int64
	database.From(ctx).Raw(`SELECT (SELECT count(*) FROM workout_logs WHERE user_id = @a) + (SELECT count(*) FROM logged_sets WHERE user_id = @a)
		+ (SELECT count(*) FROM workout_plans WHERE user_id = @a) + (SELECT count(*) FROM exercise_settings WHERE user_id = @a)`,
		map[string]any{"a": A.ID}).Scan(&visible)
	if visible != 0 {
		t.Fatalf("bob still sees %d of alice's gym rows after the revoke", visible)
	}
}
