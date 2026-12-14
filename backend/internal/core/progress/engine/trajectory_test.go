package engine

import (
	"math"
	"testing"

	"be-simpletracker/internal/core/progress/models"
)

func TestSlope(t *testing.T) {
	s := []sessionBest{{day("2026-11-01"), 200}, {day("2026-11-08"), 207}, {day("2026-11-15"), 214}}
	perDay, atRef := slope(s, day("2026-11-22"))
	if math.Abs(perDay-1) > 1e-9 || math.Abs(atRef-221) > 1e-9 {
		t.Fatalf("slope = %v/day, %v at ref; want 1, 221", perDay, atRef)
	}
}

func TestTrajectory(t *testing.T) {
	g := Goal{ID: 1, ExerciseID: benchID, ExerciseName: "Bench", WeightLbs: 250, Reps: 1}
	lifts := []LiftSession{
		session(benchID, "2026-11-01", Set{200, 1}),
		session(benchID, "2026-11-08", Set{205, 1}),
		session(benchID, "2026-11-15", Set{210, 1}),
		session(benchID, "2026-11-22", Set{215, 1}),
	}
	falling := make([]LiftSession, len(lifts))
	for i, l := range lifts {
		falling[i] = session(benchID, l.Date.String(), Set{215 - 5*float64(i), 1})
	}
	in := func(p *models.Phase, l []LiftSession) Input {
		return Input{WeekStart: day("2026-11-23"), Today: day("2026-11-29"), Phase: p, Goals: []Goal{g}, Facts: Facts{Lifts: l}}
	}
	for _, c := range []struct {
		name    string
		in      Input
		perWeek *float64
		on      string
	}{
		{"rising", in(nil, lifts), ptr(5.0), "2027-01-10"},
		{"cut keeps the trend but no date", in(cut(-1, nil), lifts), ptr(5.0), ""},
		{"too few sessions", in(nil, lifts[1:]), nil, ""},
		{"falling", in(nil, falling), ptr(-5.0), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := Summarize(c.in).Lifts[0]
			if (l.E1RMPerWeek == nil) != (c.perWeek == nil) || l.E1RMPerWeek != nil && *l.E1RMPerWeek != *c.perWeek {
				t.Errorf("e1rm_per_week = %v, want %v", l.E1RMPerWeek, c.perWeek)
			}
			got := ""
			if l.ProjectedOn != nil {
				got = l.ProjectedOn.String()
			}
			if got != c.on {
				t.Errorf("projected_on = %q, want %q", got, c.on)
			}
		})
	}
}
