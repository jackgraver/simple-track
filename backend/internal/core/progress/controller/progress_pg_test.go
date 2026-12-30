package controller

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/progress/service"
	"be-simpletracker/internal/database/twousers"

	"github.com/gin-gonic/gin"
)

func progressAPI(t *testing.T) (*twousers.Harness, *twousers.API) {
	h := twousers.New(t)
	clock.Set(time.Date(2026, 12, 7, 15, 0, 0, 0, time.Local)) // a Monday
	t.Cleanup(clock.Reset)
	return h, h.Router(func(g *gin.RouterGroup) { RegisterRoutes(g.Group("/progress")) })
}

func TestSettings_defaultsThenSavedPerUser(t *testing.T) {
	h, api := progressAPI(t)
	var out struct{ Settings models.Settings }
	api.Do(h.Alice, http.MethodGet, "/progress/settings", nil).Status(t, http.StatusOK).JSON(t, &out)
	if out.Settings.WeekStartsOn != 1 || out.Settings.Timezone != time.Local.String() || out.Settings.Saved {
		t.Fatalf("defaults: %+v", out.Settings)
	}
	api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 5, "timezone": "America/Toronto"}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 5, "timezone": "America/Toronto"}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodGet, "/progress/settings", nil).Status(t, http.StatusOK).JSON(t, &out)
	if out.Settings.WeekStartsOn != 5 || out.Settings.Timezone != "America/Toronto" || !out.Settings.Saved {
		t.Fatalf("saved: %+v", out.Settings)
	}
	api.Do(h.Bob, http.MethodGet, "/progress/settings", nil).Status(t, http.StatusOK).JSON(t, &out)
	if out.Settings.WeekStartsOn != 1 {
		t.Fatalf("Bob sees Alice's settings: %+v", out.Settings)
	}
	api.Do(h.Bob, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 7, "timezone": "UTC"}).Status(t, http.StatusBadRequest)
	api.Do(h.Bob, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 1, "timezone": "Mars/Olympus"}).Status(t, http.StatusBadRequest)
}

func TestMacroRanges_savedPerUserAndKeptByWeekSettings(t *testing.T) {
	h, api := progressAPI(t)
	week := map[string]any{"week_starts_on": 5, "timezone": "America/Toronto"}
	ranges := map[string]any{"protein_min_g": 140, "fat_min_g": 50, "fat_max_g": 80}
	api.Do(h.Alice, http.MethodPut, "/progress/macro-ranges", ranges).Status(t, http.StatusConflict)

	for _, u := range []twousers.User{h.Alice, h.Bob} {
		api.Do(u, http.MethodPut, "/progress/settings", week).Status(t, http.StatusOK)
	}
	api.Do(h.Alice, http.MethodPut, "/progress/macro-ranges", ranges).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPut, "/progress/settings", week).Status(t, http.StatusOK)

	var out struct{ Settings models.Settings }
	api.Do(h.Alice, http.MethodGet, "/progress/settings", nil).Status(t, http.StatusOK).JSON(t, &out)
	r := out.Settings.MacroRanges
	if r.ProteinMinG == nil || *r.ProteinMinG != 140 || r.ProteinMaxG != nil || r.FatMinG == nil || *r.FatMinG != 50 || r.FatMaxG == nil || *r.FatMaxG != 80 {
		t.Fatalf("saved: %+v", r)
	}
	var bob struct{ Settings models.Settings }
	api.Do(h.Bob, http.MethodGet, "/progress/settings", nil).Status(t, http.StatusOK).JSON(t, &bob)
	if bob.Settings.MacroRanges != (models.MacroRanges{}) {
		t.Fatalf("Bob has Alice's ranges: %+v", bob.Settings.MacroRanges)
	}

	for _, bad := range []map[string]any{{"fat_min_g": 90, "fat_max_g": 80}, {"protein_min_g": -1}, {"protein_max_g": 1001}, {"fat_min_g": 50.5}} {
		api.Do(h.Alice, http.MethodPut, "/progress/macro-ranges", bad).Status(t, http.StatusBadRequest)
	}
	api.Do(h.Alice, http.MethodPut, "/progress/macro-ranges", map[string]any{}).Status(t, http.StatusOK)
	var cleared struct{ Settings models.Settings }
	api.Do(h.Alice, http.MethodGet, "/progress/settings", nil).Status(t, http.StatusOK).JSON(t, &cleared)
	if cleared.Settings.MacroRanges != (models.MacroRanges{}) {
		t.Fatalf("cleared: %+v", cleared.Settings.MacroRanges)
	}
}

func TestPhases_startingANewPhaseEndsTheActiveOne(t *testing.T) {
	h, api := progressAPI(t)
	var p struct{ Phase models.Phase }
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{
		"kind": "gain", "started_on": "2026-09-01", "target_rate_lbs": 0.25, "reason": "start of year",
	}).Status(t, http.StatusOK).JSON(t, &p)
	gain := p.Phase
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{
		"kind": "cut", "target_rate_lbs": -1, "target_weight_lbs": 180,
	}).Status(t, http.StatusOK).JSON(t, &p)
	if p.Phase.StartedOn.String() != "2026-12-07" || p.Phase.EndedOn != nil {
		t.Fatalf("new cut: %+v", p.Phase)
	}

	var list struct{ Phases []models.Phase }
	api.Do(h.Alice, http.MethodGet, "/progress/phases", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Phases) != 2 || list.Phases[1].ID != gain.ID || list.Phases[1].EndedOn == nil ||
		list.Phases[1].EndedOn.String() != "2026-12-06" {
		t.Fatalf("phases: %+v", list.Phases)
	}

	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "target_rate_lbs": 0.5}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "maintain", "started_on": "2026-10-01", "target_rate_lbs": 0}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/progress/phases/%d/end", p.Phase.ID), map[string]any{"ended_on": "2026-12-01"}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/progress/phases/%d/end", p.Phase.ID), map[string]any{"reason": "hit target"}).
		Status(t, http.StatusOK).JSON(t, &p)
	if p.Phase.EndedOn == nil || p.Phase.EndedOn.String() != "2026-12-07" || p.Phase.EndReason != "hit target" {
		t.Fatalf("ended: %+v", p.Phase)
	}

	api.Do(h.Bob, http.MethodGet, "/progress/phases", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Phases) != 0 {
		t.Fatalf("Bob sees %d phases", len(list.Phases))
	}
	api.Do(h.Bob, http.MethodPatch, fmt.Sprintf("/progress/phases/%d", gain.ID), map[string]any{"note": "x"}).NotFound(t)
	api.Do(h.Bob, http.MethodDelete, fmt.Sprintf("/progress/phases/%d", gain.ID), nil).NotFound(t)
}

func TestPhases_strengthGoal(t *testing.T) {
	h, api := progressAPI(t)
	var p struct{ Phase models.Phase }
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{
		"kind": "cut", "target_rate_lbs": -1, "strength_goal": "accept_loss",
	}).Status(t, http.StatusOK).JSON(t, &p)
	if p.Phase.StrengthGoal == nil || *p.Phase.StrengthGoal != models.StrengthAcceptLoss {
		t.Fatalf("strength goal: %+v", p.Phase.StrengthGoal)
	}
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{
		"kind": "cut", "target_rate_lbs": -1, "strength_goal": "smash it",
	}).Status(t, http.StatusBadRequest)
	if err := h.Owner.Exec(`UPDATE phases SET strength_goal = 'smash it' WHERE id = ?`, p.Phase.ID).Error; err == nil {
		t.Fatal("the database accepted an unknown strength goal")
	}
}

func TestPhases_databaseAllowsOneActivePhase(t *testing.T) {
	h, _ := progressAPI(t)
	insert := fmt.Sprintf(`INSERT INTO phases (user_id, kind, started_on, target_rate_lbs) VALUES (%d, 'maintain', '2026-01-0%%d', 0)`, h.Alice.ID)
	if err := h.Owner.Exec(fmt.Sprintf(insert, 1)).Error; err != nil {
		t.Fatal(err)
	}
	if err := h.Owner.Exec(fmt.Sprintf(insert, 2)).Error; err == nil {
		t.Fatal("a second active phase was accepted")
	}
}

func TestLiftGoals_crudAndOwnership(t *testing.T) {
	h, api := progressAPI(t)
	var exerciseID uint
	if err := h.Owner.Raw(`INSERT INTO exercises (name, created_by) VALUES ('Bench Press', ?) RETURNING id`, h.Admin.ID).Scan(&exerciseID).Error; err != nil {
		t.Fatal(err)
	}
	var g struct{ Goal service.LiftGoalView }
	api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 225, "reps": 2}).
		Status(t, http.StatusOK).JSON(t, &g)
	if g.Goal.ExerciseName != "Bench Press" || g.Goal.WeightLbs != 225 || g.Goal.Reps != 2 {
		t.Fatalf("goal: %+v", g.Goal)
	}
	api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 235, "reps": 1}).
		Status(t, http.StatusConflict)
	api.Do(h.Bob, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 135, "reps": 5}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID + 999, "weight_lbs": 135, "reps": 5}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/progress/goals/%d", g.Goal.ID), map[string]any{"reps": 13}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/progress/goals/%d", g.Goal.ID), map[string]any{"weight_lbs": 230}).
		Status(t, http.StatusOK).JSON(t, &g)
	if g.Goal.WeightLbs != 230 || g.Goal.Reps != 2 {
		t.Fatalf("patched: %+v", g.Goal)
	}
	api.Do(h.Bob, http.MethodDelete, fmt.Sprintf("/progress/goals/%d", g.Goal.ID), nil).NotFound(t)
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/progress/goals/%d", g.Goal.ID), nil).Status(t, http.StatusOK)
	// A deleted goal frees the exercise for a new one.
	api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 235, "reps": 1}).
		Status(t, http.StatusOK)
	var list struct{ Goals []service.LiftGoalView }
	api.Do(h.Bob, http.MethodGet, "/progress/goals", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Goals) != 1 || list.Goals[0].WeightLbs != 135 {
		t.Fatalf("Bob's goals: %+v", list.Goals)
	}
}

func TestLiftGoals_reorder(t *testing.T) {
	h, api := progressAPI(t)
	ids := make([]uint, 3)
	for i, name := range []string{"Squat", "Bench", "Deadlift"} {
		var exerciseID uint
		if err := h.Owner.Raw(`INSERT INTO exercises (name, created_by) VALUES (?, ?) RETURNING id`, name, h.Admin.ID).Scan(&exerciseID).Error; err != nil {
			t.Fatal(err)
		}
		var g struct{ Goal service.LiftGoalView }
		api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 135, "reps": 5}).
			Status(t, http.StatusOK).JSON(t, &g)
		ids[i] = g.Goal.ID
	}
	api.Do(h.Alice, http.MethodPut, "/progress/goals/order", map[string]any{"ids": []uint{ids[2], ids[0]}}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPut, "/progress/goals/order", map[string]any{"ids": []uint{ids[2], ids[0], ids[0]}}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Bob, http.MethodPut, "/progress/goals/order", map[string]any{"ids": []uint{ids[2], ids[0], ids[1]}}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPut, "/progress/goals/order", map[string]any{"ids": []uint{ids[2], ids[0], ids[1]}}).
		Status(t, http.StatusOK)
	var list struct{ Goals []service.LiftGoalView }
	api.Do(h.Alice, http.MethodGet, "/progress/goals", nil).Status(t, http.StatusOK).JSON(t, &list)
	got := []string{}
	for _, g := range list.Goals {
		got = append(got, g.ExerciseName)
	}
	if fmt.Sprint(got) != "[Deadlift Squat Bench]" {
		t.Fatalf("order: %v", got)
	}
}

func TestLiftGoals_carryLoadTypeAndOwnBaseWeight(t *testing.T) {
	h, api := progressAPI(t)
	var exerciseID uint
	if err := h.Owner.Raw(`INSERT INTO exercises (name, created_by, load_type) VALUES ('Smith Incline', ?, 'plate_loaded_without_bar') RETURNING id`, h.Admin.ID).Scan(&exerciseID).Error; err != nil {
		t.Fatal(err)
	}
	if err := h.Owner.Exec(`INSERT INTO exercise_settings (user_id, exercise_id, base_weight) VALUES (?, ?, 15)`, h.Bob.ID, exerciseID).Error; err != nil {
		t.Fatal(err)
	}
	var g struct{ Goal service.LiftGoalView }
	api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 90, "reps": 6}).
		Status(t, http.StatusOK).JSON(t, &g)
	if g.Goal.LoadType != "plate_loaded_without_bar" || g.Goal.BaseWeight != nil {
		t.Fatalf("Alice has no base weight of her own: %+v", g.Goal)
	}
	api.Do(h.Bob, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 105, "reps": 6}).
		Status(t, http.StatusOK)
	var list struct{ Goals []service.LiftGoalView }
	api.Do(h.Bob, http.MethodGet, "/progress/goals", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Goals) != 1 || list.Goals[0].BaseWeight == nil || *list.Goals[0].BaseWeight != 15 {
		t.Fatalf("Bob's goal carries his base weight: %+v", list.Goals)
	}
}

func TestHabitTargets_versionedBySameDayReplace(t *testing.T) {
	h, api := progressAPI(t)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{
		"effective_from": "2026-11-01", "steps_per_day": 8000, "sessions_per_week": 5,
	}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{"steps_per_day": 9000, "sessions_per_week": 5}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{"steps_per_day": 10000, "sessions_per_week": 5, "reason": "weight flat 2 wks"}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{"sessions_per_week": 20}).
		Status(t, http.StatusBadRequest)
	var list struct{ Targets []models.HabitTarget }
	api.Do(h.Alice, http.MethodGet, "/progress/habit-targets", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Targets) != 2 || list.Targets[0].EffectiveFrom.String() != "2026-12-07" ||
		*list.Targets[0].StepsPerDay != 10000 || list.Targets[0].Reason != "weight flat 2 wks" ||
		list.Targets[0].CardioMinutesPerWeek != nil {
		t.Fatalf("targets: %+v", list.Targets)
	}
	api.Do(h.Bob, http.MethodGet, "/progress/habit-targets", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Targets) != 0 {
		t.Fatalf("Bob sees %d targets", len(list.Targets))
	}
}

func TestWeekNotes_mustStartAWeek(t *testing.T) {
	h, api := progressAPI(t)
	api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 5, "timezone": "UTC"}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-11-30", map[string]any{"diet_rating": 3}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-04", map[string]any{"diet_rating": 6}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-11", map[string]any{"diet_rating": 3}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-04", map[string]any{"diet_rating": 2}).Status(t, http.StatusOK)
	var n struct{ Note *models.WeekNote }
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-04", map[string]any{"diet_rating": 4, "note": " travel "}).
		Status(t, http.StatusOK).JSON(t, &n)
	if n.Note == nil || *n.Note.DietRating != 4 || n.Note.Note != "travel" || n.Note.WeekStart.String() != "2026-12-04" {
		t.Fatalf("note: %+v", n.Note)
	}
	var list struct{ Notes []models.WeekNote }
	api.Do(h.Alice, http.MethodGet, "/progress/week-notes?from=2026-11-01&to=2026-12-31", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Notes) != 1 {
		t.Fatalf("notes: %+v", list.Notes)
	}
	api.Do(h.Bob, http.MethodGet, "/progress/week-notes/2026-12-04", nil).Status(t, http.StatusOK).JSON(t, &n)
	if n.Note != nil {
		t.Fatalf("Bob sees Alice's note: %+v", n.Note)
	}
}

func TestPhases_startAfterEndingTheSameDay(t *testing.T) {
	h, api := progressAPI(t)
	var p struct{ Phase models.Phase }
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "started_on": "2026-10-01", "target_rate_lbs": -1}).
		Status(t, http.StatusOK).JSON(t, &p)
	cut := p.Phase
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/progress/phases/%d/end", cut.ID), map[string]any{"reason": "done"}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "maintain", "target_rate_lbs": 0}).Status(t, http.StatusOK)
	var list struct{ Phases []models.Phase }
	api.Do(h.Alice, http.MethodGet, "/progress/phases", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Phases) != 2 || list.Phases[1].EndedOn.String() != "2026-12-06" || list.Phases[1].EndReason != "done" {
		t.Fatalf("phases: %+v", list.Phases)
	}
}

func TestOwnership_bobCannotChangeAlicesRows(t *testing.T) {
	h, api := progressAPI(t)
	var exerciseID uint
	if err := h.Owner.Raw(`INSERT INTO exercises (name, created_by) VALUES ('Bench Press', ?) RETURNING id`, h.Admin.ID).Scan(&exerciseID).Error; err != nil {
		t.Fatal(err)
	}
	var p struct{ Phase models.Phase }
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "started_on": "2026-11-01", "target_rate_lbs": -1}).
		Status(t, http.StatusOK).JSON(t, &p)
	var g struct{ Goal service.LiftGoalView }
	api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": exerciseID, "weight_lbs": 225, "reps": 2}).
		Status(t, http.StatusOK).JSON(t, &g)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{"steps_per_day": 9000}).Status(t, http.StatusOK)
	var targets struct{ Targets []models.HabitTarget }
	api.Do(h.Alice, http.MethodGet, "/progress/habit-targets", nil).Status(t, http.StatusOK).JSON(t, &targets)
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-07", map[string]any{"diet_rating": 4}).Status(t, http.StatusOK)

	api.Do(h.Bob, http.MethodPatch, fmt.Sprintf("/progress/goals/%d", g.Goal.ID), map[string]any{"weight_lbs": 100}).NotFound(t)
	api.Do(h.Bob, http.MethodPost, fmt.Sprintf("/progress/phases/%d/end", p.Phase.ID), map[string]any{"reason": "x"}).NotFound(t)
	api.Do(h.Bob, http.MethodDelete, fmt.Sprintf("/progress/habit-targets/%d", targets.Targets[0].ID), nil).NotFound(t)
	api.Do(h.Bob, http.MethodPut, "/progress/week-notes/2026-12-07", map[string]any{"diet_rating": 1}).Status(t, http.StatusOK)

	var goals struct{ Goals []service.LiftGoalView }
	api.Do(h.Alice, http.MethodGet, "/progress/goals", nil).Status(t, http.StatusOK).JSON(t, &goals)
	var phases struct{ Phases []models.Phase }
	api.Do(h.Alice, http.MethodGet, "/progress/phases", nil).Status(t, http.StatusOK).JSON(t, &phases)
	api.Do(h.Alice, http.MethodGet, "/progress/habit-targets", nil).Status(t, http.StatusOK).JSON(t, &targets)
	var n struct{ Note *models.WeekNote }
	api.Do(h.Alice, http.MethodGet, "/progress/week-notes/2026-12-07", nil).Status(t, http.StatusOK).JSON(t, &n)
	if len(goals.Goals) != 1 || goals.Goals[0].WeightLbs != 225 || len(phases.Phases) != 1 || phases.Phases[0].EndedOn != nil ||
		len(targets.Targets) != 1 || n.Note == nil || *n.Note.DietRating != 4 {
		t.Fatalf("Alice's rows changed: goals %+v phases %+v targets %+v note %+v", goals.Goals, phases.Phases, targets.Targets, n.Note)
	}
}
