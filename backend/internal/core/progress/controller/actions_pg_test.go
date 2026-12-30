package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	diet "be-simpletracker/internal/core/diet"
	dietm "be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/progress/service"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
)

func on(y int, m time.Month, d int) clock.Day {
	return clock.DayOf(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

func seedPlan(t *testing.T, h *twousers.Harness, userID uint, from clock.Day, calories, protein, carbs, fat float32) dietm.Plan {
	t.Helper()
	p := dietm.Plan{Owner: database.Owner{UserID: userID}, Name: "Main", Calories: calories, Protein: protein, Fiber: 30, Carbs: carbs, Fat: fat, EffectiveFrom: &from}
	if err := h.Owner.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	return p
}

func dayPlanID(t *testing.T, h *twousers.Harness, u twousers.User, date clock.Day) uint {
	t.Helper()
	var id uint
	err := h.Run(u, func(ctx context.Context) error {
		day, err := diet.FindDayByDate(ctx, date)
		if err == nil {
			id = day.PlanID
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func act(t *testing.T, api *twousers.API, u twousers.User, kind string, params map[string]any, reason string, want int) service.ActionResult {
	t.Helper()
	var out service.ActionResult
	body := map[string]any{"kind": kind, "params": params, "reason": reason}
	api.Do(u, http.MethodPost, "/progress/actions", body).Status(t, want).JSON(t, &out)
	return out
}

func plansFrom(t *testing.T, h *twousers.Harness, userID uint) []dietm.Plan {
	t.Helper()
	var rows []dietm.Plan
	if err := h.Owner.Where("user_id = ?", userID).Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestActions_caloriesAddAVersionAndKeepPastDays(t *testing.T) {
	h, api := progressAPI(t)
	base := seedPlan(t, h, h.Alice.ID, on(2026, 11, 1), 2500, 180, 250, 70)
	past := on(2026, 12, 5)
	today := on(2026, 12, 7)
	if dayPlanID(t, h, h.Alice, past) != base.ID || dayPlanID(t, h, h.Alice, today) != base.ID {
		t.Fatal("days should start on the base plan")
	}

	res := act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": -150}, "weight flat 2 weeks", http.StatusOK)
	if res.Action.Summary != "Calories 2,500 → 2,350" || res.Change.Text != res.Action.Summary ||
		res.Change.Date.String() != "2026-12-07" || res.Change.Source != "action" || res.Change.Reason != "weight flat 2 weeks" {
		t.Fatalf("result: %+v", res)
	}
	plans := plansFrom(t, h, h.Alice.ID)
	if len(plans) != 2 {
		t.Fatalf("plans: %d", len(plans))
	}
	next := plans[1]
	if next.Calories != 2350 || next.Protein != 180 || next.Fiber != 30 || next.Carbs != 227 || next.Fat != 64 ||
		next.Reason != "weight flat 2 weeks" || next.EffectiveFrom == nil || *next.EffectiveFrom != today {
		t.Fatalf("new version: %+v", next)
	}
	if got := dayPlanID(t, h, h.Alice, past); got != base.ID {
		t.Fatalf("past day moved to plan %d", got)
	}
	if got := dayPlanID(t, h, h.Alice, today); got != next.ID {
		t.Fatalf("today is on plan %d, want %d", got, next.ID)
	}
	if plansFrom(t, h, h.Alice.ID)[0].Calories != 2500 {
		t.Fatal("the base version was rewritten")
	}

	act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": 50}, "too hungry", http.StatusOK)
	plans = plansFrom(t, h, h.Alice.ID)
	if len(plans) != 2 || plans[1].ID != next.ID || plans[1].Calories != 2400 || plans[1].Reason != "too hungry" {
		t.Fatalf("same-day update: %+v", plans)
	}
	if got := dayPlanID(t, h, h.Alice, past); got != base.ID {
		t.Fatalf("past day moved to plan %d", got)
	}
}

func TestActions_caloriesStopAtALaterVersion(t *testing.T) {
	h, api := progressAPI(t)
	base := seedPlan(t, h, h.Alice.ID, on(2026, 11, 1), 2500, 180, 250, 70)
	later := seedPlan(t, h, h.Alice.ID, on(2026, 12, 20), 2800, 180, 300, 80)
	soon, after := on(2026, 12, 10), on(2026, 12, 21)
	if dayPlanID(t, h, h.Alice, soon) != base.ID || dayPlanID(t, h, h.Alice, after) != later.ID {
		t.Fatal("days should start on their versions")
	}
	res := act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": -150}, "flat", http.StatusOK)
	if res.Action.Summary != "Calories 2,500 → 2,350" {
		t.Fatalf("result: %+v", res)
	}
	if got := dayPlanID(t, h, h.Alice, soon); got == base.ID || got == later.ID {
		t.Fatalf("a day before the later version stayed on plan %d", got)
	}
	if got := dayPlanID(t, h, h.Alice, after); got != later.ID {
		t.Fatalf("a day under the later version moved to plan %d", got)
	}
}

func TestActions_caloriesRejections(t *testing.T) {
	h, api := progressAPI(t)
	seedPlan(t, h, h.Alice.ID, on(2026, 11, 1), 2500, 180, 250, 70)
	act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": 0}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": 5000}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": 1.5}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "calories", map[string]any{}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": 100, "extra": 1}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "mystery", nil, "", http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, "/progress/actions", map[string]any{"kind": "calories", "params": map[string]any{"delta_kcal": -100}, "week_start": "2026-12-03"}).
		Status(t, http.StatusBadRequest)
	act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": -1800}, "", http.StatusConflict)
	if n := len(plansFrom(t, h, h.Alice.ID)); n != 1 {
		t.Fatalf("a refused action left %d plans", n)
	}
	var actions int64
	h.Owner.Raw("SELECT count(*) FROM progress_actions").Scan(&actions)
	if actions != 0 {
		t.Fatalf("refused actions were recorded: %d", actions)
	}
}

func TestCaloriePreview_matchesWhatTheActionApplies(t *testing.T) {
	ranges := map[string]any{"protein_min_g": 140, "protein_max_g": 170, "fat_min_g": 50, "fat_max_g": 80}
	for name, tc := range map[string]struct {
		ranges  map[string]any
		p, c, f float32
	}{
		"without ranges": {nil, 160, 73, 63},
		"with ranges":    {ranges, 160, 51, 73},
	} {
		t.Run(name, func(t *testing.T) {
			h, api := progressAPI(t)
			seedPlan(t, h, h.Alice.ID, on(2026, 11, 1), 1702, 160, 90, 78)
			if tc.ranges != nil {
				api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 1, "timezone": "UTC"}).Status(t, http.StatusOK)
				api.Do(h.Alice, http.MethodPut, "/progress/macro-ranges", tc.ranges).Status(t, http.StatusOK)
			}
			var out struct{ Preview service.CaloriePreview }
			api.Do(h.Alice, http.MethodGet, "/progress/calorie-preview?delta_kcal=-200", nil).Status(t, http.StatusOK).JSON(t, &out)
			if n := len(plansFrom(t, h, h.Alice.ID)); n != 1 {
				t.Fatalf("the preview left %d plans", n)
			}
			if b := out.Preview.Before; b.Calories != 1702 || b.Protein != 160 || b.Carbs != 90 || b.Fat != 78 {
				t.Fatalf("before: %+v", b)
			}

			act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": -200}, "", http.StatusOK)
			got, after := plansFrom(t, h, h.Alice.ID)[1], out.Preview.After
			if got.Calories != 1502 || got.Protein != tc.p || got.Carbs != tc.c || got.Fat != tc.f {
				t.Fatalf("applied: %+v", got)
			}
			if float32(after.Calories) != got.Calories || float32(after.Protein) != got.Protein ||
				float32(after.Carbs) != got.Carbs || float32(after.Fat) != got.Fat || float32(after.Fiber) != got.Fiber {
				t.Fatalf("preview %+v, applied %+v", after, got)
			}
		})
	}
}

func TestCaloriePreview_refusesLikeTheAction(t *testing.T) {
	h, api := progressAPI(t)
	seedPlan(t, h, h.Alice.ID, on(2026, 11, 1), 2500, 180, 250, 70)
	for q, want := range map[string]int{
		"": http.StatusBadRequest, "?delta_kcal=0": http.StatusBadRequest, "?delta_kcal=1.5": http.StatusBadRequest,
		"?delta_kcal=5000": http.StatusBadRequest, "?delta_kcal=-1800": http.StatusConflict,
	} {
		api.Do(h.Alice, http.MethodGet, "/progress/calorie-preview"+q, nil).Status(t, want)
	}
}

func TestActions_habitTargetsKeepTheOthers(t *testing.T) {
	h, api := progressAPI(t)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{"effective_from": "2026-11-01", "steps_per_day": 8000, "cardio_minutes_per_week": 90, "sessions_per_week": 4}).
		Status(t, http.StatusOK)

	res := act(t, api, h.Alice, "steps_target", map[string]any{"steps_per_day": 10000}, "plateau", http.StatusOK)
	if res.Action.Summary != "Steps target 8,000 → 10,000/day" {
		t.Fatalf("summary: %q", res.Action.Summary)
	}
	res = act(t, api, h.Alice, "cardio_target", map[string]any{"minutes_per_week": 150}, "more burn", http.StatusOK)
	if res.Action.Summary != "Cardio target 90 → 150 min/week" {
		t.Fatalf("summary: %q", res.Action.Summary)
	}
	var list struct{ Targets []models.HabitTarget }
	api.Do(h.Alice, http.MethodGet, "/progress/habit-targets", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Targets) != 2 {
		t.Fatalf("versions: %+v", list.Targets)
	}
	cur, old := list.Targets[0], list.Targets[1]
	if cur.EffectiveFrom.String() != "2026-12-07" || *cur.StepsPerDay != 10000 || *cur.CardioMinutesPerWeek != 150 || *cur.SessionsPerWeek != 4 || cur.Reason != "more burn" {
		t.Fatalf("current: %+v", cur)
	}
	if *old.StepsPerDay != 8000 || *old.CardioMinutesPerWeek != 90 {
		t.Fatalf("old version changed: %+v", old)
	}

	act(t, api, h.Alice, "steps_target", map[string]any{"steps_per_day": 10000}, "", http.StatusConflict)
	act(t, api, h.Alice, "steps_target", map[string]any{"steps_per_day": 0}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "steps_target", map[string]any{"steps_per_day": 500000}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "cardio_target", map[string]any{"steps_per_day": 5}, "", http.StatusBadRequest)

	res = act(t, api, h.Bob, "steps_target", map[string]any{"steps_per_day": 6000}, "", http.StatusOK)
	if res.Action.Summary != "Steps target set to 6,000/day" {
		t.Fatalf("Bob's first target: %q", res.Action.Summary)
	}
	api.Do(h.Alice, http.MethodGet, "/progress/habit-targets", nil).Status(t, http.StatusOK).JSON(t, &list)
	if *list.Targets[0].StepsPerDay != 10000 {
		t.Fatalf("Bob changed Alice's targets: %+v", list.Targets)
	}
}

func TestActions_phases(t *testing.T) {
	h, api := progressAPI(t)
	act(t, api, h.Alice, "end_phase", nil, "", http.StatusConflict)
	act(t, api, h.Alice, "start_phase", map[string]any{"kind": "sprint"}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "start_phase", map[string]any{"kind": "cut", "target_rate_lbs": 1}, "", http.StatusBadRequest)
	act(t, api, h.Alice, "start_phase", map[string]any{}, "", http.StatusBadRequest)

	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "gain", "started_on": "2026-11-01", "target_rate_lbs": 0.25}).
		Status(t, http.StatusOK)
	res := act(t, api, h.Alice, "start_phase", map[string]any{"kind": "cut"}, "cutting season", http.StatusOK)
	if res.Action.Summary != "Started cut (-0.75 lb/week)" {
		t.Fatalf("summary: %q", res.Action.Summary)
	}
	act(t, api, h.Alice, "start_phase", map[string]any{"kind": "maintain"}, "", http.StatusConflict)

	var list struct{ Phases []models.Phase }
	api.Do(h.Alice, http.MethodGet, "/progress/phases", nil).Status(t, http.StatusOK).JSON(t, &list)
	cut, gain := list.Phases[0], list.Phases[1]
	if cut.Kind != "cut" || cut.TargetRateLbs != -0.75 || cut.StartedOn.String() != "2026-12-07" || cut.Reason != "cutting season" ||
		gain.EndedOn == nil || gain.EndedOn.String() != "2026-12-06" {
		t.Fatalf("phases: %+v", list.Phases)
	}

	act(t, api, h.Bob, "end_phase", nil, "", http.StatusConflict)

	res = act(t, api, h.Alice, "end_phase", nil, "hit goal weight", http.StatusOK)
	if res.Action.Summary != "Ended cut" {
		t.Fatalf("summary: %q", res.Action.Summary)
	}
	api.Do(h.Alice, http.MethodGet, "/progress/phases", nil).Status(t, http.StatusOK).JSON(t, &list)
	if list.Phases[0].EndedOn == nil || list.Phases[0].EndedOn.String() != "2026-12-07" || list.Phases[0].EndReason != "hit goal weight" {
		t.Fatalf("ended: %+v", list.Phases[0])
	}
	act(t, api, h.Alice, "end_phase", nil, "", http.StatusConflict)

	act(t, api, h.Bob, "start_phase", map[string]any{"kind": "gain"}, "", http.StatusOK)
	api.Do(h.Bob, http.MethodGet, "/progress/phases", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Phases) != 1 || list.Phases[0].TargetRateLbs != 0.25 {
		t.Fatalf("Bob's phases: %+v", list.Phases)
	}
}

func TestActions_filledIntoTheClosedWeekSnapshot(t *testing.T) {
	h, api := progressAPI(t)
	week := "2026-11-30"
	steps := func(n int, weekStart any, reason string) {
		body := map[string]any{"kind": "steps_target", "params": map[string]any{"steps_per_day": n}, "reason": reason, "week_start": weekStart}
		api.Do(h.Alice, http.MethodPost, "/progress/actions", body).Status(t, http.StatusOK)
	}
	clock.Set(time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC))
	for _, u := range []twousers.User{h.Alice, h.Bob} {
		api.Do(u, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 1, "timezone": "UTC"}).Status(t, http.StatusOK)
		api.Do(u, http.MethodPost, "/progress/phases", map[string]any{"kind": "maintain", "started_on": "2026-11-01", "target_rate_lbs": 0}).Status(t, http.StatusOK)
	}
	steps(8000, nil, "unattributed, in the week")
	clock.Set(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC))
	steps(9000, week, "prompted by the week")
	steps(9500, "2026-11-23", "prompted by an earlier week")
	api.Do(h.Bob, http.MethodPost, "/progress/actions", map[string]any{"kind": "steps_target", "params": map[string]any{"steps_per_day": 5000}, "week_start": week}).
		Status(t, http.StatusOK)
	clock.Set(time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC))
	api.Do(h.Alice, http.MethodPost, "/progress/actions", map[string]any{"kind": "cardio_target", "params": map[string]any{"minutes_per_week": 60}, "week_start": "2026-12-07"}).
		Status(t, http.StatusBadRequest)

	clock.Set(time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC))
	var out struct{ Week service.WeekView }
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/"+week, nil).Status(t, http.StatusOK).JSON(t, &out)
	if out.Week.Status != "closed" {
		t.Fatalf("week: %+v", out.Week)
	}
	var snap []models.Action
	var raw []byte
	if err := h.Owner.Raw("SELECT actions FROM week_snapshots WHERE user_id = ? AND week_start = ?", h.Alice.ID, week).Row().Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap) != 2 || snap[0].Reason != "unattributed, in the week" || snap[1].Reason != "prompted by the week" ||
		snap[1].Summary != "Steps target 8,000 → 9,000/day" || snap[1].WeekStart == nil || snap[1].WeekStart.String() != week {
		t.Fatalf("snapshot actions: %+v", snap)
	}

	var bobRaw []byte
	api.Do(h.Bob, http.MethodGet, "/progress/weeks/"+week, nil).Status(t, http.StatusOK)
	if err := h.Owner.Raw("SELECT actions FROM week_snapshots WHERE user_id = ? AND week_start = ?", h.Bob.ID, week).Row().Scan(&bobRaw); err != nil {
		t.Fatal(err)
	}
	var bobSnap []models.Action
	if err := json.Unmarshal(bobRaw, &bobSnap); err != nil || len(bobSnap) != 1 || bobSnap[0].Summary != "Steps target set to 5,000/day" {
		t.Fatalf("Bob's snapshot actions: %+v %v", bobSnap, err)
	}
}

func TestChanges_mergesAndDeduplicates(t *testing.T) {
	h, api := progressAPI(t)
	seedPlan(t, h, h.Alice.ID, on(2026, 11, 1), 2500, 180, 250, 70)
	seedPlan(t, h, h.Alice.ID, on(2026, 11, 15), 2600, 180, 270, 75)
	h.Owner.Exec("UPDATE plans SET reason = 'bulk' WHERE user_id = ? AND calories = 2600", h.Alice.ID)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{"effective_from": "2026-11-10", "steps_per_day": 8000, "reason": "baseline"}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "gain", "started_on": "2026-11-01", "target_rate_lbs": 0.25, "reason": "winter"}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "started_on": "2026-11-20", "target_rate_lbs": -0.5}).
		Status(t, http.StatusOK)

	act(t, api, h.Alice, "calories", map[string]any{"delta_kcal": -150}, "stalled", http.StatusOK)
	act(t, api, h.Alice, "steps_target", map[string]any{"steps_per_day": 10000}, "plateau", http.StatusOK)
	act(t, api, h.Alice, "cardio_target", map[string]any{"minutes_per_week": 60}, "burn", http.StatusOK)
	act(t, api, h.Alice, "end_phase", nil, "done", http.StatusOK)

	type item struct{ Date, Kind, Text, Reason, Source string }
	var out struct{ Changes []item }
	get := func(u twousers.User, query string, want int) []string {
		out.Changes = nil
		api.Do(u, http.MethodGet, "/progress/changes?"+query, nil).Status(t, want).JSON(t, &out)
		var lines []string
		for _, c := range out.Changes {
			lines = append(lines, fmt.Sprintf("%s %s %s | %s | %s", c.Date, c.Source, c.Text, c.Reason, c.Kind))
		}
		return lines
	}
	want := []string{
		"2026-12-07 action Ended cut | done | end_phase",
		"2026-12-07 action Cardio target set to 60 min/week | burn | cardio_target",
		"2026-12-07 action Steps target 8,000 → 10,000/day | plateau | steps_target",
		"2026-12-07 action Calories 2,600 → 2,450 | stalled | calories",
		"2026-11-20 phase Started cut (-0.5 lb/week) |  | phase_start",
		"2026-11-15 diet Calories 2,500 → 2,600, Carbs 250 → 270g, Fat 70 → 75g | bulk | diet_target",
		"2026-11-10 habits Steps target set to 8,000/day | baseline | habit_target",
		"2026-11-01 phase Started gain (+0.25 lb/week) | winter | phase_start",
	}
	if got := get(h.Alice, "from=2026-11-01&to=2026-12-31", http.StatusOK); !slices.Equal(got, want) {
		t.Fatalf("changes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := get(h.Alice, "from=2026-12-01&to=2026-12-07", http.StatusOK); !slices.Equal(got, want[:4]) {
		t.Fatalf("range: %v", got)
	}
	if got := get(h.Alice, "from=2026-11-12&to=2026-11-18", http.StatusOK); len(got) != 1 || got[0] != want[5] {
		t.Fatalf("narrow range: %v", got)
	}
	if got := get(h.Bob, "from=2026-11-01&to=2026-12-31", http.StatusOK); len(got) != 0 {
		t.Fatalf("Bob sees Alice's changes: %v", got)
	}
	get(h.Alice, "from=2026-12-01", http.StatusBadRequest)
	get(h.Alice, "from=2026-12-07&to=2026-12-01", http.StatusBadRequest)
}

func TestActions_justAfterMidnightBelongToTheDayBefore(t *testing.T) {
	for _, zone := range []string{"America/Edmonton", "Asia/Tokyo"} {
		t.Run(zone, func(t *testing.T) {
			h, api := progressAPI(t)
			loc, err := time.LoadLocation(zone)
			if err != nil {
				t.Fatal(err)
			}
			api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 1, "timezone": zone}).Status(t, http.StatusOK)
			api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "maintain", "started_on": "2026-11-01", "target_rate_lbs": 0}).
				Status(t, http.StatusOK)
			for _, a := range []struct {
				at     time.Time
				steps  int
				reason string
			}{
				{time.Date(2026, 11, 30, 3, 30, 0, 0, loc), 7000, "before the week"},
				{time.Date(2026, 11, 30, 4, 30, 0, 0, loc), 8000, "week's first hour"},
				{time.Date(2026, 12, 7, 3, 30, 0, 0, loc), 9000, "week's last hour"},
				{time.Date(2026, 12, 7, 4, 30, 0, 0, loc), 10000, "after the week"},
			} {
				clock.Set(a.at)
				act(t, api, h.Alice, "steps_target", map[string]any{"steps_per_day": a.steps}, a.reason, http.StatusOK)
			}

			var out struct{ Changes []service.ChangeItem }
			api.Do(h.Alice, http.MethodGet, "/progress/changes?from=2026-11-30&to=2026-12-06", nil).Status(t, http.StatusOK).JSON(t, &out)
			var got []string
			for _, c := range out.Changes {
				got = append(got, c.Date.String()+" "+c.Source+" "+c.Reason)
			}
			if want := []string{"2026-12-06 action week's last hour", "2026-11-30 action week's first hour"}; !slices.Equal(got, want) {
				t.Errorf("changes: %q, want %q", got, want)
			}

			clock.Set(time.Date(2026, 12, 14, 12, 0, 0, 0, loc))
			api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-11-30", nil).Status(t, http.StatusOK)
			var raw []byte
			if err := h.Owner.Raw("SELECT actions FROM week_snapshots WHERE user_id = ? AND week_start = ?", h.Alice.ID, "2026-11-30").Row().Scan(&raw); err != nil {
				t.Fatal(err)
			}
			var snap []models.Action
			if err := json.Unmarshal(raw, &snap); err != nil {
				t.Fatal(err)
			}
			if len(snap) != 2 || snap[0].Reason != "week's first hour" || snap[1].Reason != "week's last hour" {
				t.Errorf("snapshot actions: %+v", snap)
			}
		})
	}
}

func TestChanges_aStartPhaseActionHidesTheImpliedEnd(t *testing.T) {
	h, api := progressAPI(t)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "gain", "started_on": "2026-11-01", "target_rate_lbs": 0.25}).
		Status(t, http.StatusOK)
	act(t, api, h.Alice, "start_phase", map[string]any{"kind": "cut"}, "time to cut", http.StatusOK)
	var out struct{ Changes []service.ChangeItem }
	api.Do(h.Alice, http.MethodGet, "/progress/changes?from=2026-11-01&to=2026-12-31", nil).Status(t, http.StatusOK).JSON(t, &out)
	if len(out.Changes) != 2 || out.Changes[0].Source != "action" || out.Changes[0].Text != "Started cut (-0.75 lb/week)" ||
		out.Changes[1].Text != "Started gain (+0.25 lb/week)" {
		t.Fatalf("changes: %+v", out.Changes)
	}
}
