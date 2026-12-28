package diet_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"be-simpletracker/internal/core/diet/testutil"
)

const otherDay = "2026-03-08"

type dayResponse struct {
	Day struct {
		Date string `json:"date"`
		Plan struct {
			EffectiveFrom string `json:"effective_from"`
		} `json:"plan"`
		Planned []struct {
			ID      uint `json:"ID"`
			Skipped bool `json:"skipped"`
		} `json:"plannedMeals"`
	} `json:"day"`
}

func TestDiet_queryNamesDayByDateOrOffset(t *testing.T) {
	h, api := dietAPI(t)
	today, past := testutil.Day(0).String(), testutil.Day(3).String()
	for query, want := range map[string]string{
		"date=" + otherDay:               otherDay,
		"date=" + otherDay + "&offset=3": otherDay,
		"offset=3":                       past,
		"":                               today,
	} {
		var got dayResponse
		do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?"+query, nil, http.StatusOK).JSON(t, &got)
		if got.Day.Date != want {
			t.Errorf("today?%s: day %q, want %q", query, got.Day.Date, want)
		}
	}
	for query, want := range map[string][]string{
		"date=" + otherDay + "&date=" + today + "&date=" + otherDay: {otherDay, today, otherDay},
		"offset=1&offset=2&date=" + otherDay:                        {otherDay},
		"offset=3&offset=0":                                         {past, today},
	} {
		var got struct{ Days []dayResponse }
		do(t, api, h.Alice, http.MethodGet, "/diet/logs/days?"+query, nil, http.StatusOK).JSON(t, &got)
		var dates []string
		for _, d := range got.Days {
			dates = append(dates, d.Day.Date)
		}
		if !slices.Equal(dates, want) {
			t.Errorf("days?%s: %v, want %v", query, dates, want)
		}
	}
	for _, path := range []string{
		"/diet/logs/today?date=yesterday", "/diet/logs/days?date=2026-02-30", "/diet/logs/days?date=",
		"/diet/logs/days?date=" + today + strings.Repeat("&date="+today, 31),
		"/diet/logs/month-planned-summary?month=2026-13", "/diet/logs/month?month=2026-3-1", "/diet/logs/month?monthoffset=x",
	} {
		do(t, api, h.Alice, http.MethodGet, path, nil, http.StatusBadRequest)
	}
}

func TestDiet_monthByNameOrOffset(t *testing.T) {
	h, api := dietAPI(t)
	thisMonth := testutil.Today().String()[:7]
	for query, want := range map[string]string{
		"month=2026-02":               "2026-02-01 2026-02-28",
		"month=2028-02&monthoffset=4": "2028-02-01 2028-02-29",
		"monthoffset=0":               thisMonth,
		"":                            thisMonth,
	} {
		var got struct{ Range struct{ Start, End string } }
		do(t, api, h.Alice, http.MethodGet, "/diet/logs/month?"+query, nil, http.StatusOK).JSON(t, &got)
		if r := got.Range.Start + " " + got.Range.End; !strings.HasPrefix(r, want) {
			t.Errorf("month?%s: %s, want %s", query, r, want)
		}
	}
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?date=2026-02-28", nil, http.StatusOK)
	var got struct {
		Counts []int `json:"meal_counts"`
	}
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/month-planned-summary?month=2026-02&monthoffset=0", nil, http.StatusOK).JSON(t, &got)
	if len(got.Counts) != 28 {
		t.Errorf("February has %d days", len(got.Counts))
	}
}

func TestDiet_bodyNamesDayByDateOrOffset(t *testing.T) {
	h, api := dietAPI(t)
	oats := food(t, api, h.Alice, "Oats", nil)
	var saved struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Bowl", "items": []map[string]any{{"food_id": oats, "amount": 1}},
	}, http.StatusCreated).JSON(t, &saved)

	for _, c := range []struct {
		name string
		day  map[string]any
		want string
	}{
		{"date wins", map[string]any{"date": otherDay, "offset": 5}, otherDay},
		{"offset", map[string]any{"offset": 5}, testutil.Day(5).String()},
	} {
		t.Run(c.name, func(t *testing.T) {
			send := func(method, path string, body map[string]any) (got dayResponse) {
				t.Helper()
				for k, v := range c.day {
					body[k] = v
				}
				do(t, api, h.Alice, method, path, body, http.StatusOK).JSON(t, &got)
				if got.Day.Date != c.want {
					t.Fatalf("%s %s: day %s, want %s", method, path, got.Day.Date, c.want)
				}
				return got
			}
			send(http.MethodPost, "/diet/meals/quick-log", map[string]any{"name": "Snack", "calories": 100})
			send(http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved.ID})
			p := send(http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved.ID}).Day.Planned
			p = send(http.MethodPost, "/diet/meals/planned/reorder", map[string]any{"planned_meal_ids": []uint{p[1].ID, p[0].ID}}).Day.Planned
			if p = send(http.MethodPost, "/diet/meals/planned/skip", map[string]any{"planned_meal_id": p[0].ID, "skipped": true}).Day.Planned; !p[0].Skipped {
				t.Fatalf("planned %+v, want the first skipped", p)
			}
			if p = send(http.MethodDelete, "/diet/meals/planned", map[string]any{"planned_meal_id": p[0].ID}).Day.Planned; len(p) != 1 {
				t.Fatalf("%d planned after the delete, want 1", len(p))
			}

			logged := func() (n int) {
				h.Owner.Raw(`SELECT count(*) FROM day_logs l JOIN days d ON d.id = l.day_id WHERE d.user_id = ? AND d.date = ?`, h.Alice.ID, c.want).Scan(&n)
				return n
			}
			before := logged()
			body := map[string]any{"meal": mealBody("Lunch", oats, nil), "log": true}
			for k, v := range c.day {
				body[k] = v
			}
			do(t, api, h.Alice, http.MethodPost, "/diet/meals/meal/new", body, http.StatusCreated)
			if n := logged(); n != before+1 {
				t.Fatalf("%d logs on %s, want %d", n, c.want, before+1)
			}
		})
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/quick-log", map[string]any{"name": "Snack", "date": "2026-02-30"}, http.StatusBadRequest)
}

func TestDiet_copyByDateOrOffset(t *testing.T) {
	h, api := dietAPI(t)
	oats := food(t, api, h.Alice, "Oats", nil)
	var saved struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Bowl", "items": []map[string]any{{"food_id": oats, "amount": 1}},
	}, http.StatusCreated).JSON(t, &saved)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved.ID, "date": otherDay}, http.StatusOK)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved.ID, "offset": 7}, http.StatusOK)

	for i, c := range []struct {
		path string
		body map[string]any
		want []string
	}{
		{"copy", map[string]any{"mode": "skip", "pairs": []map[string]any{{"from_date": otherDay, "to_date": "2026-03-09", "from": 1, "to": 2}}}, []string{"2026-03-09"}},
		{"copy", map[string]any{"mode": "skip", "pairs": []map[string]any{{"from": 7, "to": 6}}}, []string{testutil.Day(6).String()}},
		{"copy-day", map[string]any{"from_date": otherDay, "to_dates": []string{"2026-03-10", "2026-03-11"}, "from_offset": 1, "to_offsets": []int{2}}, []string{"2026-03-10", "2026-03-11"}},
		{"copy-day", map[string]any{"from_offset": 7, "to_offsets": []int{5, 4}}, []string{testutil.Day(5).String(), testutil.Day(4).String()}},
	} {
		if err := h.Owner.Exec(`UPDATE planned_meals SET created_at = 'epoch'`).Error; err != nil {
			t.Fatal(err)
		}
		do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/"+c.path, c.body, http.StatusOK)
		var got []string
		h.Owner.Raw(`SELECT d.date::text FROM planned_meals p JOIN days d ON d.id = p.day_id WHERE p.created_at > 'epoch' ORDER BY p.id`).Scan(&got)
		if !slices.Equal(got, c.want) {
			t.Errorf("case %d (%s): copied to %v, want %v", i, c.path, got, c.want)
		}
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/copy-day", map[string]any{"from_date": otherDay}, http.StatusBadRequest)
}

func TestDiet_planStartIsADate(t *testing.T) {
	h, api := dietAPI(t)
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today", nil, http.StatusOK)
	var plans struct {
		Plans []struct {
			ID            uint    `json:"ID"`
			EffectiveFrom *string `json:"effective_from"`
		} `json:"plans"`
	}
	do(t, api, h.Alice, http.MethodGet, "/diet/plans/plan/all", nil, http.StatusOK).JSON(t, &plans)
	if len(plans.Plans) != 1 || plans.Plans[0].EffectiveFrom != nil {
		t.Fatalf("plans %+v, want the undated default", plans.Plans)
	}
	do(t, api, h.Alice, http.MethodPut, fmt.Sprintf("/diet/plans/plan/%d", plans.Plans[0].ID), map[string]any{"calories": 2100}, http.StatusOK)
	var got dayResponse
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today", nil, http.StatusOK).JSON(t, &got)
	if today := testutil.Today().String(); got.Day.Plan.EffectiveFrom != today {
		t.Errorf("today's plan starts %q, want %s", got.Day.Plan.EffectiveFrom, today)
	}
}
