package usda

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be-simpletracker/internal/upstream"
)

// Trimmed from a real answer: Foundation foods have Atwater energy and their own sugar id.
const chicken = `{"foods":[
	{"fdcId":2759004,"description":"Lunchmeat, chicken breast, sliced","foodNutrients":[
		{"nutrientId":1063,"value":1.14},{"nutrientId":1004,"value":2.46},{"nutrientId":1003,"value":16.4},{"nutrientId":1005,"value":3.1},{"nutrientId":2047,"value":100}]},
	{"fdcId":2727569,"description":"Chicken, breast, meat and skin, raw","foodNutrients":[
		{"nutrientId":1005,"value":-0.428},{"nutrientId":2047,"value":127},{"nutrientId":2048,"value":133}]},
	{"fdcId":171515,"description":"Chicken breast tenders","foodNutrients":[
		{"nutrientId":1079,"value":1.1},{"nutrientId":2000,"value":0.37},{"nutrientId":1008,"value":263}]}]}`

func TestSearch(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body searchRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Query != "chicken breast" || !body.RequireAllWords {
			t.Errorf("request %+v, %v", body, err)
		}
		if r.Header.Get("X-Api-Key") != "k" || r.URL.RawQuery != "" {
			t.Errorf("the key belongs in the header, not the URL: %s", r.URL)
		}
		io.WriteString(w, chicken)
	}))
	defer srv.Close()
	s := NewService(srv.URL, "k")

	foods, err := s.Search(context.Background(), " Chicken  breast ")
	if err != nil || len(foods) != 3 {
		t.Fatalf("foods = %+v, %v", foods, err)
	}
	want := Food{FdcID: 2759004, Name: "Lunchmeat, chicken breast, sliced", ServingType: "g", ServingAmount: 100,
		Calories: 100, Protein: 16.4, Fat: 2.46, Carbs: 3.1, Sugar: 1.14}
	if foods[0] != want {
		t.Errorf("got %+v, want %+v", foods[0], want)
	}
	if foods[1].Calories != 133 || foods[1].Carbs != 0 {
		t.Errorf("got %+v, want 133 kcal (specific factors) and no negative carbs", foods[1])
	}
	if foods[2].Calories != 263 || foods[2].Sugar != 0.37 || foods[2].Fiber != 1.1 {
		t.Errorf("got %+v", foods[2])
	}
	if _, err := s.Search(context.Background(), "chicken breast"); err != nil || calls != 1 {
		t.Errorf("err = %v, %d calls; the repeat should come from the cache", err, calls)
	}
}

func TestSearchWithoutKeyOrQuery(t *testing.T) {
	s := NewService("http://unused.invalid", "")
	if _, err := s.Search(context.Background(), "chicken"); !errors.Is(err, upstream.ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
	if foods, err := s.Search(context.Background(), " c "); err != nil || foods == nil || len(foods) != 0 {
		t.Errorf("one letter: %v, %v; want no results", foods, err)
	}
}

func TestErrorsHaveNoKey(t *testing.T) {
	srv := httptest.NewServer(nil)
	srv.Close()
	_, err := NewService(srv.URL, "secretkey123").Search(context.Background(), "chicken")
	if !errors.Is(err, upstream.ErrFailed) || strings.Contains(upstream.Detail(err), "secretkey123") {
		t.Fatalf("err = %s", upstream.Detail(err))
	}
}
