package missed

import (
	"net/http"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/userday"

	"github.com/gin-gonic/gin"
)

// Yesterday's gaps are per user: Alice logging doesn't hide Bob's missing entries.
func TestMissed_isPerUser(t *testing.T) {
	h := twousers.New(t)
	api := h.RouterAt("/tracking", func(g *gin.RouterGroup) {
		Register(g.Group("/missed"))
		weight.Register(g.Group("/weight"))
		steps.Register(g.Group("/steps"))
	})
	yesterday := userday.ServerMidnight(1).Format("2006-01-02")
	api.Do(h.Alice, http.MethodPost, "/weight", map[string]any{"date": yesterday, "weight_lbs": 180}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/steps", map[string]any{"date": yesterday, "steps": 5000}).Status(t, http.StatusOK)

	missed := func(u twousers.User) (weight, steps bool) {
		var out struct{ Weight, Steps bool }
		api.Do(u, http.MethodGet, "/missed", nil).Status(t, http.StatusOK).JSON(t, &out)
		return out.Weight, out.Steps
	}
	if w, s := missed(h.Alice); w || s {
		t.Fatalf("Alice logged both but missed = weight %v steps %v", w, s)
	}
	if w, s := missed(h.Bob); !w || !s {
		t.Fatalf("Bob logged nothing but missed = weight %v steps %v, want both", w, s)
	}
}

// Days go in and out as YYYY-MM-DD. Tabs on an older build may leave the date out: it's the user's
// today, here still Jan 15 although it is Jan 16 in UTC.
func TestTrackingDays_areDatesInAZoneBehindUTC(t *testing.T) {
	zone, err := time.LoadLocation("America/Edmonton")
	if err != nil {
		t.Skip("no tz database")
	}
	prev := time.Local
	time.Local = zone
	t.Cleanup(func() { time.Local = prev; clock.Reset() })
	h := twousers.New(t)
	clock.Set(time.Date(2026, 1, 16, 5, 30, 0, 0, time.UTC))
	api := h.RouterAt("/tracking", func(g *gin.RouterGroup) {
		Register(g.Group("/missed"))
		weight.Register(g.Group("/weight"))
		steps.Register(g.Group("/steps"))
	})

	for path, body := range map[string]map[string]any{"/weight": {"weight_lbs": 180}, "/steps": {"steps": 5000}} {
		var saved struct{ Log struct{ Date string } }
		api.Do(h.Alice, http.MethodPost, path, body).Status(t, http.StatusOK).JSON(t, &saved)
		if saved.Log.Date != "2026-01-15" {
			t.Errorf("POST %s without a date saved %q, want 2026-01-15", path, saved.Log.Date)
		}
		body["date"] = "2026-01-15" // the same day named outright is the same row
		api.Do(h.Alice, http.MethodPost, path, body).Status(t, http.StatusOK)
		body["date"] = "2026-01-10"
		api.Do(h.Alice, http.MethodPost, path, body).Status(t, http.StatusOK)
		body["date"] = "2026-01-15T07:00:00Z"
		api.Do(h.Alice, http.MethodPost, path, body).Status(t, http.StatusBadRequest)

		var list struct{ Logs []struct{ Date string } }
		api.Do(h.Alice, http.MethodGet, path, nil).Status(t, http.StatusOK).JSON(t, &list)
		if len(list.Logs) != 2 || list.Logs[0].Date != "2026-01-15" || list.Logs[1].Date != "2026-01-10" {
			t.Errorf("GET %s = %+v, want 2026-01-15 and 2026-01-10", path, list.Logs)
		}
	}
	var missed struct {
		Date          string
		Weight, Steps bool
	}
	api.Do(h.Alice, http.MethodGet, "/missed", nil).Status(t, http.StatusOK).JSON(t, &missed)
	if missed.Date != "2026-01-14" || !missed.Weight || !missed.Steps {
		t.Errorf("missed = %+v, want both on 2026-01-14", missed)
	}
}
