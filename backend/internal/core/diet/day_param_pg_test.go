package diet_test

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/database/twousers"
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

type refusal struct {
	method, path string
	body         map[string]any
	want         string
}

// checkRefused sends each request and checks its 400 message.
func checkRefused(t *testing.T, api *twousers.API, u twousers.User, cases []refusal) {
	t.Helper()
	for _, c := range cases {
		var body any
		if c.body != nil {
			body = c.body
		}
		var got struct{ Error string }
		do(t, api, u, c.method, c.path, body, http.StatusBadRequest).JSON(t, &got)
		if got.Error != c.want {
			t.Errorf("%s %s %v: %q, want %q", c.method, c.path, c.body, got.Error, c.want)
		}
	}
}

const (
	dateRequired  = "date is required (YYYY-MM-DD)"
	dateMalformed = "date must be YYYY-MM-DD"
)

func TestDiet_queriesNameTheirDays(t *testing.T) {
	h, api := dietAPI(t)
	today := testutil.Today().String()
	var one dayResponse
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?date="+otherDay, nil, http.StatusOK).JSON(t, &one)
	if one.Day.Date != otherDay {
		t.Errorf("day %q, want %q", one.Day.Date, otherDay)
	}
	var many struct{ Days []dayResponse }
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/days?date="+otherDay+"&date="+today+"&date="+otherDay, nil, http.StatusOK).JSON(t, &many)
	var dates []string
	for _, d := range many.Days {
		dates = append(dates, d.Day.Date)
	}
	if want := []string{otherDay, today, otherDay}; !slices.Equal(dates, want) {
		t.Errorf("days %v, want %v", dates, want)
	}

	const count, month, monthRequired = "date must be given 1 to 31 times", "month must be YYYY-MM", "month is required (YYYY-MM)"
	get := func(path, want string) refusal { return refusal{http.MethodGet, path, nil, want} }
	checkRefused(t, api, h.Alice, []refusal{
		get("/diet/logs/today", dateRequired),
		get("/diet/logs/today?offset=0", dateRequired),
		get("/diet/logs/today?date=yesterday", dateMalformed),
		get("/diet/logs/days", count),
		get("/diet/logs/days?offset=0", count),
		get("/diet/logs/days?date="+today+strings.Repeat("&date="+today, 31), count),
		get("/diet/logs/days?date=", dateRequired),
		get("/diet/logs/days?date="+today+"&date=2026-02-30", dateMalformed),
		get("/diet/logs/month", monthRequired),
		get("/diet/logs/month?monthoffset=0", monthRequired),
		get("/diet/logs/month?month=2026-3-1", month),
		get("/diet/logs/month-planned-summary?monthoffset=0", monthRequired),
		get("/diet/logs/month-planned-summary?month=2026-13", month),
	})
}

func TestDiet_monthByName(t *testing.T) {
	h, api := dietAPI(t)
	for month, want := range map[string]string{"2026-02": "2026-02-28", "2028-02": "2028-02-29"} {
		var got struct{ Range struct{ Start, End string } }
		do(t, api, h.Alice, http.MethodGet, "/diet/logs/month?month="+month, nil, http.StatusOK).JSON(t, &got)
		if got.Range.Start != month+"-01" || got.Range.End != want {
			t.Errorf("month %s: %+v, want it to end %s", month, got.Range, want)
		}
	}
	var got struct {
		Counts []int `json:"meal_counts"`
	}
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/month-planned-summary?month=2026-02", nil, http.StatusOK).JSON(t, &got)
	if len(got.Counts) != 28 {
		t.Errorf("February has %d days", len(got.Counts))
	}
}

func TestDiet_bodiesNameTheirDay(t *testing.T) {
	h, api := dietAPI(t)
	oats := food(t, api, h.Alice, "Oats", nil)
	saved := savedBowl(t, api, h.Alice, oats)
	send := func(method, path string, body map[string]any) (got dayResponse) {
		t.Helper()
		body["date"] = otherDay
		do(t, api, h.Alice, method, path, body, http.StatusOK).JSON(t, &got)
		if got.Day.Date != otherDay {
			t.Fatalf("%s %s: day %s, want %s", method, path, got.Day.Date, otherDay)
		}
		return got
	}
	send(http.MethodPost, "/diet/meals/quick-log", map[string]any{"name": "Snack", "calories": 100})
	send(http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved})
	p := send(http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved}).Day.Planned
	p = send(http.MethodPost, "/diet/meals/planned/reorder", map[string]any{"planned_meal_ids": []uint{p[1].ID, p[0].ID}}).Day.Planned
	if p = send(http.MethodPost, "/diet/meals/planned/skip", map[string]any{"planned_meal_id": p[0].ID, "skipped": true}).Day.Planned; !p[0].Skipped {
		t.Fatalf("planned %+v, want the first skipped", p)
	}
	if p = send(http.MethodDelete, "/diet/meals/planned", map[string]any{"planned_meal_id": p[0].ID}).Day.Planned; len(p) != 1 {
		t.Fatalf("%d planned after the delete, want 1", len(p))
	}
	newMeal := func(name string, more map[string]any) map[string]any {
		body := map[string]any{"meal": mealBody(name, oats, nil)}
		maps.Copy(body, more)
		return body
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/meal/new", newMeal("Lunch", map[string]any{"log": true, "date": otherDay}), http.StatusCreated)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/meal/new", newMeal("Template", nil), http.StatusCreated)

	rows := func() (n int) {
		h.Owner.Raw(`SELECT (SELECT count(*) FROM days) + (SELECT count(*) FROM meals) + (SELECT count(*) FROM day_logs) + (SELECT count(*) FROM planned_meals)`).Scan(&n)
		return n
	}
	var logged int
	h.Owner.Raw(`SELECT count(*) FROM day_logs l JOIN days d ON d.id = l.day_id WHERE d.user_id = ? AND d.date = ?`, h.Alice.ID, otherDay).Scan(&logged)
	if logged != 2 {
		t.Fatalf("%d meals logged on %s, want the snack and the lunch", logged, otherDay)
	}

	before := rows()
	for _, r := range []refusal{
		{http.MethodPost, "/diet/meals/quick-log", map[string]any{"name": "Snack"}, ""},
		{http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved}, ""},
		{http.MethodPost, "/diet/meals/planned/reorder", map[string]any{"planned_meal_ids": []uint{p[0].ID}}, ""},
		{http.MethodPost, "/diet/meals/planned/skip", map[string]any{"planned_meal_id": p[0].ID, "skipped": true}, ""},
		{http.MethodDelete, "/diet/meals/planned", map[string]any{"planned_meal_id": p[0].ID}, ""},
		{http.MethodPost, "/diet/meals/meal/new", newMeal("Dinner", map[string]any{"log": true}), ""},
	} {
		with := func(day map[string]any, want string) refusal {
			body := maps.Clone(r.body)
			maps.Copy(body, day)
			return refusal{r.method, r.path, body, want}
		}
		checkRefused(t, api, h.Alice, []refusal{
			with(nil, dateRequired),
			with(map[string]any{"offset": 0}, dateRequired),
			with(map[string]any{"date": nil}, dateRequired),
			with(map[string]any{"date": ""}, dateRequired),
			with(map[string]any{"date": "2026-02-30"}, dateMalformed),
		})
	}
	meal := mealBody("Dinner", oats, nil)
	checkRefused(t, api, h.Alice, []refusal{
		{http.MethodPost, "/diet/meals/meal/log-planned", map[string]any{"meal_id": 1}, "day_id is required"},
		{http.MethodPost, "/diet/meals/meal/logedited", map[string]any{"meal": meal}, "day_id is required"},
		{http.MethodPost, "/diet/meals/meal/editlogged", map[string]any{"meal": meal, "oldMealID": 1}, "day_id is required"},
		{http.MethodDelete, "/diet/meals/meal/logged", map[string]any{"meal_id": 1}, "day_id is required"},
	})
	if after := rows(); after != before {
		t.Errorf("refused requests left %d rows behind", after-before)
	}
}

func savedBowl(t *testing.T, api *twousers.API, u twousers.User, foodID uint) uint {
	t.Helper()
	var saved struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, u, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Bowl", "items": []map[string]any{{"food_id": foodID, "amount": 1}},
	}, http.StatusCreated).JSON(t, &saved)
	return saved.ID
}

func TestDiet_copiesNameTheirDays(t *testing.T) {
	h, api := dietAPI(t)
	saved := savedBowl(t, api, h.Alice, food(t, api, h.Alice, "Oats", nil))
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved, "date": otherDay}, http.StatusOK)

	pair := func(p map[string]any) map[string]any {
		return map[string]any{"mode": "skip", "pairs": []map[string]any{p}}
	}
	for _, c := range []struct {
		path string
		body map[string]any
		want []string
	}{
		{"copy", pair(map[string]any{"from_date": otherDay, "to_date": "2026-03-09"}), []string{"2026-03-09"}},
		{"copy-day", map[string]any{"from_date": otherDay, "to_dates": []string{"2026-03-10", "2026-03-11"}}, []string{"2026-03-10", "2026-03-11"}},
	} {
		if err := h.Owner.Exec(`UPDATE planned_meals SET created_at = 'epoch'`).Error; err != nil {
			t.Fatal(err)
		}
		do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/"+c.path, c.body, http.StatusOK)
		var got []string
		h.Owner.Raw(`SELECT d.date::text FROM planned_meals p JOIN days d ON d.id = p.day_id WHERE p.created_at > 'epoch' ORDER BY p.id`).Scan(&got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: copied to %v, want %v", c.path, got, c.want)
		}
	}

	refused := func(path string, body map[string]any, want string) refusal {
		return refusal{http.MethodPost, "/diet/meals/planned/" + path, body, want}
	}
	checkRefused(t, api, h.Alice, []refusal{
		refused("copy", pair(map[string]any{"from": 0, "to": 1}), "from_date is required (YYYY-MM-DD)"),
		refused("copy", pair(map[string]any{"from_date": otherDay}), "to_date is required (YYYY-MM-DD)"),
		refused("copy", pair(map[string]any{"from_date": otherDay, "to_date": "9 March"}), "to_date must be YYYY-MM-DD"),
		refused("copy-day", map[string]any{"from_date": otherDay}, "to_dates is required"),
		refused("copy-day", map[string]any{"from_offset": 0, "to_offsets": []int{1}}, "to_dates is required"),
		refused("copy-day", map[string]any{"to_dates": []string{otherDay}}, "from_date is required (YYYY-MM-DD)"),
		refused("copy-day", map[string]any{"from_date": otherDay, "to_dates": []string{""}}, "to_dates is required (YYYY-MM-DD)"),
		refused("copy-day", map[string]any{"from_date": otherDay, "to_dates": []string{"tomorrow"}}, "to_dates must be YYYY-MM-DD"),
	})
}

func TestDiet_planStartIsADate(t *testing.T) {
	h, api := dietAPI(t)
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil, http.StatusOK)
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
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil, http.StatusOK).JSON(t, &got)
	if today := testutil.Today().String(); got.Day.Plan.EffectiveFrom != today {
		t.Errorf("today's plan starts %q, want %s", got.Day.Plan.EffectiveFrom, today)
	}
}
