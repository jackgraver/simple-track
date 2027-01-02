package controller

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/service"
	workm "be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// maxWeekReads is what a live week needs, the signed-in user's lookup included. Production pays
// a few milliseconds per query, so join into an existing one before raising it.
const maxWeekReads = 13

func TestWeek_liveSummaryFromRawData(t *testing.T) {
	h, api := progressAPI(t)
	clock.Set(time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC))
	owner := database.Owner{UserID: h.Alice.ID}
	local := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.Local) }

	ex := workm.Exercise{Creator: database.Creator{CreatedBy: h.Admin.ID}, Name: "Bench Press", LoadType: workm.ExerciseLoadTypeFreeWeights, RepRollover: 12}
	if err := h.Owner.Omit(clause.Associations).Create(&ex).Error; err != nil {
		t.Fatal(err)
	}
	for i, w := range []float64{184, 183.8, 183.9, 183.5, 183.4} {
		row := weight.BodyWeightLog{Owner: owner, Date: clock.DayOf(local(2026, 12, 3+i)), WeightLbs: w}
		if err := h.Owner.Omit(clause.Associations).Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []struct {
		date   time.Time
		weight float32
	}{{local(2026, 11, 20), 195}, {local(2026, 12, 5), 205}} {
		log := workm.WorkoutLog{Owner: owner, Date: clock.DayOf(s.date)}
		le := workm.LoggedExercise{Owner: owner, ExerciseID: ex.ID}
		if err := h.Owner.Omit(clause.Associations).Create(&log).Error; err != nil {
			t.Fatal(err)
		}
		le.WorkoutLogID = log.ID
		if err := h.Owner.Omit(clause.Associations).Create(&le).Error; err != nil {
			t.Fatal(err)
		}
		set := workm.LoggedSet{Owner: owner, LoggedExerciseID: le.ID, Weight: s.weight, Reps: 5}
		if err := h.Owner.Omit(clause.Associations).Create(&set).Error; err != nil {
			t.Fatal(err)
		}
	}

	api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 5, "timezone": "UTC"}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "started_on": "2026-10-01", "target_rate_lbs": -0.75, "target_weight_lbs": 175}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/goals", map[string]any{"exercise_id": ex.ID, "weight_lbs": 225, "reps": 2}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/habit-targets", map[string]any{"effective_from": "2026-10-01", "steps_per_day": 8000, "sessions_per_week": 3}).
		Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPut, "/progress/week-notes/2026-12-04", map[string]any{"diet_rating": 4}).Status(t, http.StatusOK)

	var out struct {
		Week service.WeekView
	}
	reads := 0
	count := func(db *gorm.DB) {
		if !db.DryRun {
			reads++
		}
	}
	if err := errors.Join(h.App.Callback().Query().After("gorm:query").Register("test:count", count),
		h.App.Callback().Row().After("gorm:row").Register("test:count", count)); err != nil {
		t.Fatal(err)
	}
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/current", nil).Status(t, http.StatusOK).JSON(t, &out)
	if reads == 0 || reads > maxWeekReads {
		t.Errorf("the current week took %d reads, want at most %d", reads, maxWeekReads)
	}
	w := out.Week
	if w.Status != "live" || w.Start.String() != "2026-12-04" || w.End.String() != "2026-12-10" {
		t.Fatalf("week: %+v", w)
	}
	s := w.Summary
	if s.Phase == nil || s.Phase.Kind != "cut" || s.Phase.WeekNumber != 11 {
		t.Fatalf("phase: %+v", s.Phase)
	}
	if s.Weight.WeighIns != 4 || s.Weight.TrendLbs == nil {
		t.Fatalf("weight: %+v", s.Weight)
	}
	if len(s.Lifts) != 1 || s.Lifts[0].Best == nil || s.Lifts[0].Best.Weight != 205 || !s.Lifts[0].TrainedThisWeek || len(s.Lifts[0].Series) != 2 {
		t.Fatalf("lifts: %+v", s.Lifts)
	}
	if s.Week.Sessions != 1 || s.Week.SessionsTarget == nil || *s.Week.SessionsTarget != 3 || s.Week.Diet.Rating == nil || *s.Week.Diet.Rating != 4 {
		t.Fatalf("week: %+v", s.Week)
	}

	var byStart struct {
		Week service.WeekView
	}
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-12-04", nil).Status(t, http.StatusOK).JSON(t, &byStart)
	if byStart.Week.Summary.Lifts[0].Best.Weight != 205 {
		t.Fatalf("by start: %+v", byStart.Week.Summary.Lifts)
	}
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-11-27", nil).Status(t, http.StatusOK).JSON(t, &byStart)
	if l := byStart.Week.Summary.Lifts[0]; l.TrainedThisWeek || l.Best == nil || l.Best.Weight != 195 {
		t.Fatalf("last week sees only what had happened by then: %+v", l)
	}

	api.Do(h.Alice, http.MethodGet, "/progress/weeks/2026-12-07", nil).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodGet, "/progress/weeks/soon", nil).Status(t, http.StatusBadRequest)

	var bob struct {
		Week service.WeekView
	}
	api.Do(h.Bob, http.MethodGet, "/progress/weeks/current", nil).Status(t, http.StatusOK).JSON(t, &bob)
	b := bob.Week.Summary
	if b.Phase != nil || len(b.Lifts) != 0 || b.Weight.WeighIns != 0 || b.Week.Sessions != 0 || bob.Week.Start.String() != "2026-12-07" {
		t.Fatalf("Bob sees Alice's data: %+v", bob.Week)
	}
}

func TestWeek_onlyWeeksFromTheFirstPhaseFreeze(t *testing.T) {
	h, api := progressAPI(t)
	snapshots := func() int64 {
		var n int64
		if err := h.Owner.Table("week_snapshots").Where("user_id = ?", h.Alice.ID).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	get := func(start string) {
		var out struct{ Week service.WeekView }
		api.Do(h.Alice, http.MethodGet, "/progress/weeks/"+start, nil).Status(t, http.StatusOK).JSON(t, &out)
		if out.Week.Status != "closed" {
			t.Fatalf("week %s: %+v", start, out.Week)
		}
	}

	get("2026-10-05")
	if n := snapshots(); n != 0 {
		t.Fatalf("%d snapshots before setup", n)
	}
	api.Do(h.Alice, http.MethodPut, "/progress/settings", map[string]any{"week_starts_on": 1, "timezone": "UTC"}).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodPost, "/progress/phases", map[string]any{"kind": "cut", "started_on": "2026-11-04", "target_rate_lbs": -0.5}).Status(t, http.StatusOK)
	get("2026-10-26")
	if n := snapshots(); n != 0 {
		t.Fatalf("%d snapshots for a week before the first phase", n)
	}
	get("2026-11-02")
	if n := snapshots(); n != 1 {
		t.Fatalf("%d snapshots, want the first phase's week", n)
	}
}
