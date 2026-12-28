package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/workout/testutil"
)

func TestDayEndpoints_requireADate(t *testing.T) {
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
			"date=" + today() + "&foo=1": today(),
		} {
			if got := dayOf(path, query); got != want {
				t.Errorf("%s?%s: day %q, want %q", path, query, got, want)
			}
		}
	}
	badDay := func(method, path string, body any) {
		t.Helper()
		for query, want := range map[string]string{
			"":               "date is required (YYYY-MM-DD)",
			"?offset=0":      "date is required (YYYY-MM-DD)",
			"?date=tomorrow": "date must be YYYY-MM-DD",
		} {
			var out struct{ Error string }
			api.Do(h.Alice, method, path+query, body).Status(t, http.StatusBadRequest).JSON(t, &out)
			if out.Error != want {
				t.Errorf("%s %s%s: error %q, want %q", method, path, query, out.Error, want)
			}
		}
	}
	badDay(http.MethodGet, "/workout/logs/today", nil)
	badDay(http.MethodGet, "/workout/logs/previous", nil)
	badDay(http.MethodPatch, "/workout/logs/switch-plan", map[string]any{"plan_ids": []uint{}})
	badDay(http.MethodPost, "/workout/logs/blocks", map[string]any{"type": "cardio"})
	badDay(http.MethodPost, "/workout/exercises/add", map[string]any{"exercise_id": bench.ID})
	badDay(http.MethodDelete, "/workout/exercises/remove", map[string]any{"exercise_id": bench.ID})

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
	api.Do(h.Alice, http.MethodDelete, "/workout/exercises/remove?date="+today(), exercise).Status(t, http.StatusNotFound)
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
