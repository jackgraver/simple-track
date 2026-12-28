package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/workout/testutil"
)

func TestDayEndpoints_dateWinsOverOffset(t *testing.T) {
	h, api := workoutAPI(t)
	bench := createExercise(t, api, h.Alice, "Bench", nil)
	const date = "2026-03-08"

	dayOf := func(path, query string) string {
		t.Helper()
		var out struct {
			Date string `json:"date"`
			Day  struct {
				Date string `json:"date"`
			} `json:"day"`
		}
		api.Do(h.Alice, http.MethodGet, path+"?"+query, nil).Status(t, http.StatusOK).JSON(t, &out)
		return out.Date + out.Day.Date
	}
	for _, path := range []string{"/workout/logs/today", "/workout/logs/previous"} {
		for query, want := range map[string]string{
			"date=" + date:               date,
			"offset=3&date=" + date:      date,
			"offset=3":                   testutil.Day(3).String(),
			"":                           testutil.Day(0).String(),
			"date=" + today() + "&foo=1": today(),
		} {
			if got := dayOf(path, query); got != want {
				t.Errorf("%s?%s: day %q, want %q", path, query, got, want)
			}
		}
		api.Do(h.Alice, http.MethodGet, path+"?date=yesterday", nil).Status(t, http.StatusBadRequest)
	}

	onDate := "?offset=0&date=" + date
	exercise := map[string]any{"exercise_id": bench.ID}
	api.Do(h.Alice, http.MethodPost, "/workout/logs/blocks"+onDate, map[string]any{"type": "cardio"}).Status(t, http.StatusCreated)
	api.Do(h.Alice, http.MethodPatch, "/workout/logs/switch-plan"+onDate, map[string]any{"plan_ids": []uint{}}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/workout/exercises/add"+onDate, exercise).Status(t, http.StatusOK)

	count := func(q string) (n int) {
		t.Helper()
		if err := h.Owner.Raw(fmt.Sprintf(q, h.Alice.ID)).Scan(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	const logged = `SELECT count(*) FROM logged_exercises e JOIN workout_logs l ON l.id = e.workout_log_id
		WHERE l.user_id = %d AND l.date = '` + date + `'`
	if n := count(logged); n != 1 {
		t.Fatalf("%d exercises logged on %s, want 1", n, date)
	}
	api.Do(h.Alice, http.MethodDelete, "/workout/exercises/remove?offset=0", exercise).Status(t, http.StatusNotFound)
	api.Do(h.Alice, http.MethodDelete, "/workout/exercises/remove"+onDate, exercise).Status(t, http.StatusOK)
	if n := count(logged); n != 0 {
		t.Fatalf("%d exercises left on %s, want 0", n, date)
	}
}

func TestGymDatesAreCalendarDays(t *testing.T) {
	h, api := workoutAPI(t)
	bench := createExercise(t, api, h.Alice, "Bench", nil)
	past := testutil.Day(7).String()
	logSetOn(t, api, h.Alice, bench.ID, past)

	var progression struct {
		Progression []struct {
			Date string `json:"date"`
		} `json:"progression"`
	}
	api.Do(h.Alice, http.MethodGet, fmt.Sprintf("/workout/exercises/progression/%d", bench.ID), nil).Status(t, http.StatusOK).JSON(t, &progression)
	if p := progression.Progression; len(p) != 1 || p[0].Date != past {
		t.Errorf("progression = %+v, want one set on %s", p, past)
	}
	var activity struct {
		ActiveDates []string `json:"active_dates"`
		Range       struct{ Start, End string }
	}
	api.Do(h.Alice, http.MethodGet, "/workout/logs/activity?mode=rolling&weeks=2", nil).Status(t, http.StatusOK).JSON(t, &activity)
	if a := activity; len(a.ActiveDates) != 1 || a.ActiveDates[0] != past || a.Range.Start != testutil.Day(13).String() || a.Range.End != today() {
		t.Errorf("activity = %+v, want %s active in the two weeks to today", a, past)
	}
}
