package progress_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress"
	"be-simpletracker/internal/core/progress/controller"
	"be-simpletracker/internal/core/progress/service"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

func snapshotCount(t *testing.T, h *twousers.Harness, userID uint) int {
	t.Helper()
	var n int
	if err := h.Owner.Raw("SELECT count(*) FROM week_snapshots WHERE user_id = ?", userID).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCloseAllDueWeeks(t *testing.T) {
	h := twousers.New(t)
	t.Cleanup(clock.Reset)
	api := h.Router(func(g *gin.RouterGroup) { controller.RegisterRoutes(g.Group("/progress")) })
	// Friday-start weeks in America/Edmonton (UTC-7 in winter). Monday 2026-12-07, 09:00 local.
	clock.Set(time.Date(2026, 12, 7, 16, 0, 0, 0, time.UTC))

	for _, u := range []twousers.User{h.Alice, h.Bob} {
		api.Do(u, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 5, "timezone": "America/Edmonton"}).Status(t, http.StatusOK)
	}
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "started_on": "2026-11-13", "target_rate_lbs": -0.5}).Status(t, http.StatusOK)
	api.Do(h.Bob, http.MethodPost, "/progress/phases", map[string]any{"kind": "gain", "started_on": "2026-11-27", "target_rate_lbs": 0.25}).Status(t, http.StatusOK)
	for i, w := range []float64{184, 183.8} {
		row := weight.BodyWeightLog{Owner: database.Owner{UserID: h.Alice.ID}, Date: clock.DayOf(time.Date(2026, 11, 14+i, 0, 0, 0, 0, time.UTC)), WeightLbs: w}
		if err := h.Owner.Omit(clause.Associations).Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}

	// Weeks: 11-13..11-19 and 11-20..11-26 closed; 11-27..12-03 closed (grace ended 12-05 00:00);
	// 12-04..12-10 is live. Alice has 3 closed weeks, Bob 1.
	ctx := context.Background()
	if n := progress.CloseAllDueWeeks(ctx, h.App); n != 4 {
		t.Fatalf("closed %d, want 4", n)
	}
	if a, b := snapshotCount(t, h, h.Alice.ID), snapshotCount(t, h, h.Bob.ID); a != 3 || b != 1 {
		t.Fatalf("snapshots alice=%d bob=%d", a, b)
	}
	if n := progress.CloseAllDueWeeks(ctx, h.App); n != 0 {
		t.Fatalf("second run closed %d", n)
	}

	var before, after struct{ Week service.WeekView }
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-11-13", nil).Status(t, http.StatusOK).JSON(t, &before)
	if before.Week.Status != "closed" || before.Week.Summary.Weight.WeighIns != 2 {
		t.Fatalf("closed week: %+v", before.Week)
	}
	row := weight.BodyWeightLog{Owner: database.Owner{UserID: h.Alice.ID}, Date: clock.DayOf(time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)), WeightLbs: 190}
	if err := h.Owner.Omit(clause.Associations).Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-11-13", nil).Status(t, http.StatusOK).JSON(t, &after)
	if after.Week.Summary.Weight.WeighIns != 2 {
		t.Fatalf("edit after close changed the snapshot: %+v", after.Week.Summary.Weight)
	}

	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-11-13", map[string]any{"diet_rating": 3}).Status(t, http.StatusConflict)
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-04", map[string]any{"diet_rating": 3}).Status(t, http.StatusOK)

	// Inside the grace period (Sat 2026-12-12 12:00 local) the week ending 12-10 is still closing.
	clock.Set(time.Date(2026, 12, 12, 19, 0, 0, 0, time.UTC))
	if n := progress.CloseAllDueWeeks(ctx, h.App); n != 2 {
		t.Fatalf("closed %d, want 2 (the 12-04 week of Alice and Bob)", n)
	}
	var closing struct{ Week service.WeekView }
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-12-04", nil).Status(t, http.StatusOK).JSON(t, &closing)
	if closing.Week.Status != "closed" {
		t.Fatalf("status %q", closing.Week.Status)
	}
}

func TestCloseAllDueWeeks_graceStaysUnsnapshotted(t *testing.T) {
	h := twousers.New(t)
	t.Cleanup(clock.Reset)
	api := h.Router(func(g *gin.RouterGroup) { controller.RegisterRoutes(g.Group("/progress")) })
	edmonton, err := time.LoadLocation("America/Edmonton")
	if err != nil {
		t.Fatal(err)
	}
	clock.Set(time.Date(2026, 12, 11, 20, 0, 0, 0, time.UTC))
	api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 5, "timezone": "America/Edmonton"}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "started_on": "2026-12-04", "target_rate_lbs": -0.5}).Status(t, http.StatusOK)

	progress.CloseAllDueWeeks(context.Background(), h.App)
	if n := snapshotCount(t, h, h.Alice.ID); n != 0 {
		t.Fatalf("week in grace period was snapshotted (%d)", n)
	}
	var w struct{ Week service.WeekView }
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-12-04", nil).Status(t, http.StatusOK).JSON(t, &w)
	if w.Week.Status != "closing" || !w.Week.ClosesAt.Equal(time.Date(2026, 12, 12, 4, 0, 0, 0, edmonton)) {
		t.Fatalf("week: %+v", w.Week)
	}
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-04", map[string]any{"diet_rating": 4}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-12-11", nil).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-12-18", nil).Status(t, http.StatusBadRequest)

	clock.Set(time.Date(2026, 12, 12, 4, 1, 0, 0, edmonton))
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-12-04", nil).Status(t, http.StatusOK).JSON(t, &w)
	if w.Week.Status != "closed" || w.Week.Summary.Week.Diet.Rating == nil || *w.Week.Summary.Week.Diet.Rating != 4 {
		t.Fatalf("closed: %+v", w.Week)
	}
	var rating *int
	if err := h.Owner.Raw("SELECT diet_rating FROM week_snapshots WHERE user_id = ?", h.Alice.ID).Scan(&rating).Error; err != nil || rating == nil || *rating != 4 {
		t.Fatalf("snapshot rating %v %v", rating, err)
	}
}
