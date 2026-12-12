package engine

import (
	"math"
	"testing"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
)

func day(s string) clock.Day {
	d, err := clock.ParseDay(s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestE1RM(t *testing.T) {
	for _, c := range []struct {
		w    float64
		r    int
		want float64
	}{
		{225, 1, 225},
		{225, 2, 240},
		{205, 5, 239.1666667},
		{100, 10, 133.3333333},
		{315, 3, 346.5},
		{100, 0, 100},
	} {
		if got := E1RM(c.w, c.r); math.Abs(got-c.want) > 1e-6 {
			t.Errorf("E1RM(%v, %d) = %v, want %v", c.w, c.r, got, c.want)
		}
	}
}

func weighIns(from string, weights ...float64) []DailyFacts {
	d := day(from)
	out := make([]DailyFacts, len(weights))
	for i, w := range weights {
		out[i] = DailyFacts{Date: d.AddDays(i)}
		if w > 0 {
			out[i].WeightLbs = ptr(w)
		}
	}
	return out
}

func TestTrend(t *testing.T) {
	week := day("2026-11-23")
	run := func(weights ...float64) *calc {
		last := week.AddDays(len(weights) - 1)
		return newCalc(Input{WeekStart: last, Today: last, Facts: Facts{Days: weighIns("2026-11-23", weights...)}})
	}
	t.Run("seeds from the first weigh-in and stays put on constant weight", func(t *testing.T) {
		c := run(180, 180, 180, 180)
		if got := c.trend[week.AddDays(3)]; got != 180 {
			t.Fatalf("trend = %v", got)
		}
	})
	t.Run("moves by alpha of the gap", func(t *testing.T) {
		c := run(180, 190)
		want := 180 + TrendAlpha*10
		if got := c.trend[week.AddDays(1)]; math.Abs(got-want) > 1e-9 {
			t.Fatalf("trend = %v, want %v", got, want)
		}
	})
	t.Run("carries over days without a weigh-in", func(t *testing.T) {
		c := run(180, 0, 0, 186)
		if c.trend[week.AddDays(1)] != 180 || c.trend[week.AddDays(2)] != 180 {
			t.Fatalf("gap days: %v", c.trend)
		}
		if got, want := c.trend[week.AddDays(3)], 180+TrendAlpha*6; math.Abs(got-want) > 1e-9 {
			t.Fatalf("trend = %v, want %v", got, want)
		}
	})
	t.Run("no trend before the first weigh-in", func(t *testing.T) {
		c := run(0, 0, 181)
		if _, ok := c.trend[week]; ok {
			t.Fatal("trend before the first weigh-in")
		}
	})
	t.Run("restarts after a long break and measures no rate across it", func(t *testing.T) {
		c := run(160, 0, 0, 0, 0, 0, 0, 0, 0, 167, 167, 167, 167, 167, 167, 167)
		if got := c.trend[week.AddDays(9)]; got != 167 {
			t.Fatalf("trend after the break = %v, want 167", got)
		}
		if r := c.rateAt(week.AddDays(9), week.AddDays(15)); r.rate != nil {
			t.Fatalf("rate across the break = %v", *r.rate)
		}
	})
	t.Run("a week-long break is still smoothed over", func(t *testing.T) {
		c := run(160, 0, 0, 0, 0, 0, 0, 167)
		if got, want := c.trend[week.AddDays(7)], 160+TrendAlpha*7; math.Abs(got-want) > 1e-9 {
			t.Fatalf("trend = %v, want %v", got, want)
		}
	})
	t.Run("ignores days after today", func(t *testing.T) {
		c := newCalc(Input{WeekStart: week, Today: week.AddDays(1), Facts: Facts{Days: weighIns("2026-11-23", 180, 180, 250)}})
		if _, ok := c.trend[week.AddDays(2)]; ok {
			t.Fatal("trend past today")
		}
	})
}

func TestBand(t *testing.T) {
	for _, c := range []struct {
		kind     string
		rate     float64
		min, max float64
	}{
		{"cut", -0.75, -1.125, -0.375},
		{"cut", -0.25, -0.5, 0},
		{"gain", 0.5, 0.25, 0.75},
		{"maintain", 0, -0.25, 0.25},
	} {
		b := (&calc{in: Input{Phase: &models.Phase{Kind: c.kind, TargetRateLbs: c.rate}}}).band()
		if math.Abs(b.Min-c.min) > 1e-9 || math.Abs(b.Max-c.max) > 1e-9 {
			t.Errorf("%s %v: band %+v, want %v..%v", c.kind, c.rate, b, c.min, c.max)
		}
	}
}

func liftInput(today string, sessions ...[3]float64) Input {
	var lifts []LiftSession
	for _, s := range sessions {
		lifts = append(lifts, LiftSession{ExerciseID: 1, Date: day("2026-10-01").AddDays(int(s[0])), Sets: []Set{{WeightLbs: s[1], Reps: int(s[2])}}})
	}
	return Input{
		WeekStart: day("2026-11-23"), Today: day(today), Facts: Facts{Lifts: lifts},
		Goals: []Goal{{ID: 1, ExerciseID: 1, ExerciseName: "Bench", WeightLbs: 300, Reps: 1}},
	}
}

func TestStallRule(t *testing.T) {
	// Each session is {days after 2026-10-01, weight, reps}; the week ends 2026-11-29 (day 59).
	for _, c := range []struct {
		name     string
		sessions [][3]float64
		stalled  bool
	}{
		{"two sessions are too few", [][3]float64{{40, 200, 5}, {50, 200, 5}}, false},
		{"last two match the earlier best", [][3]float64{{30, 200, 5}, {40, 200, 5}, {50, 200, 5}}, true},
		{"last two fall short", [][3]float64{{30, 210, 5}, {40, 200, 5}, {50, 195, 5}}, true},
		{"the second to last beat it", [][3]float64{{30, 200, 5}, {40, 210, 5}, {50, 205, 5}}, false},
		{"the last beat it", [][3]float64{{30, 200, 5}, {40, 195, 5}, {50, 210, 5}}, false},
		{"every other week still counts sessions", [][3]float64{{10, 200, 5}, {24, 205, 5}, {38, 205, 5}, {52, 205, 5}}, true},
		{"sets over 12 reps do not count as a session", [][3]float64{{30, 200, 5}, {40, 100, 20}, {50, 100, 20}}, false},
		{"a lift not trained for a month is idle, not stalled", [][3]float64{{10, 200, 5}, {15, 200, 5}, {20, 200, 5}}, false},
		{"a best from before a long break is not the bar", [][3]float64{{-100, 250, 5}, {40, 190, 5}, {45, 195, 5}, {50, 195, 5}}, false},
		{"only the last 12 weeks set the bar", [][3]float64{{-100, 250, 5}, {-20, 200, 5}, {45, 195, 5}, {50, 195, 5}}, true},
		{"climbing back to an older best is not a stall", [][3]float64{{0, 215, 5}, {30, 195, 5}, {40, 200, 5}, {45, 205, 5}, {50, 210, 5}}, false},
		{"a bounce after a dip is still a stall", [][3]float64{{20, 210, 5}, {30, 200, 5}, {40, 195, 5}, {50, 200, 5}}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Summarize(liftInput("2026-11-30", c.sessions...)).Lifts[0].Stalled
			if got != c.stalled {
				t.Fatalf("stalled = %v, want %v", got, c.stalled)
			}
		})
	}
}

func TestAchievedOnlyCountsSetsFromTheGoalOn(t *testing.T) {
	in := liftInput("2026-11-29", [3]float64{5, 300, 1}, [3]float64{55, 250, 3})
	in.Goals[0].SetOn = day("2026-11-01")
	if l := Summarize(in).Lifts[0]; l.Achieved {
		t.Fatalf("achieved on %v, before the goal was set", l.AchievedOn)
	}
	in.Facts.Lifts = append(in.Facts.Lifts, LiftSession{ExerciseID: 1, Date: day("2026-11-27"), Sets: []Set{{WeightLbs: 300, Reps: 1}}})
	if l := Summarize(in).Lifts[0]; !l.Achieved || *l.AchievedOn != day("2026-11-27") {
		t.Fatalf("achieved = %v on %v, want 2026-11-27", l.Achieved, l.AchievedOn)
	}
}

func TestRaiseStepsNeedsLoggedSteps(t *testing.T) {
	var days []DailyFacts
	for i := 0; i < 28; i++ {
		days = append(days, DailyFacts{Date: day("2026-11-02").AddDays(i), WeightLbs: ptr(160 + float64(i)*0.3)})
	}
	in := Input{
		WeekStart: day("2026-11-23"), Today: day("2026-11-30"), Facts: Facts{Days: days},
		Phase:  &models.Phase{Kind: "gain", StartedOn: day("2026-11-02"), TargetRateLbs: 0.5},
		Habits: &models.HabitTarget{StepsPerDay: ptr(8000)},
	}
	raise := func() bool {
		for _, sig := range Summarize(in).Signals {
			for _, a := range sig.Actions {
				if a.Kind == ActionStepsTarget {
					return true
				}
			}
		}
		return false
	}
	if raise() {
		t.Fatal("offered to raise a steps target nobody logs")
	}
	for i := 21; i < 28; i++ {
		days[i].Steps = ptr(9000)
	}
	if !raise() {
		t.Fatal("no raise offered with steps logged above target")
	}
}

func TestStallBarFromBeforeThePhase(t *testing.T) {
	// A 220 from before the phase (2026-11-01), then 190, 195, 195 inside it.
	sessions := [][3]float64{{25, 220, 5}, {35, 190, 5}, {45, 195, 5}, {50, 195, 5}}
	for _, c := range []struct {
		kind    string
		stalled bool
	}{{"cut", true}, {"gain", false}, {"maintain", false}} {
		in := liftInput("2026-11-30", sessions...)
		in.Phase = &models.Phase{Kind: c.kind, StartedOn: day("2026-11-01")}
		if got := Summarize(in).Lifts[0].Stalled; got != c.stalled {
			t.Errorf("%s: stalled = %v, want %v", c.kind, got, c.stalled)
		}
	}
}

func TestBestOnlyCountsLast28DaysAndUpTo12Reps(t *testing.T) {
	in := liftInput("2026-11-29",
		[3]float64{5, 250, 3},   // 2026-10-06, outside the window
		[3]float64{50, 100, 15}, // too many reps
		[3]float64{55, 150, 8},  // 2026-11-25
	)
	l := Summarize(in).Lifts[0]
	if l.Best == nil || l.Best.Weight != 150 || l.Best.Reps != 8 || l.Best.E1RM != 190 {
		t.Fatalf("best = %+v", l.Best)
	}
	if l.PercentOfGoal == nil || *l.PercentOfGoal != 63.3 {
		t.Fatalf("percent = %v", l.PercentOfGoal)
	}
}

func TestSetsForProgression(t *testing.T) {
	bilateral := []SidedSet{{WeightLbs: 100, Reps: 8}, {WeightLbs: 100, Reps: 7}}
	if got := SetsForProgression(bilateral); len(got) != 2 || got[1].Reps != 7 {
		t.Fatalf("bilateral: %+v", got)
	}
	sided := []SidedSet{
		{WeightLbs: 70, Reps: 8, Side: "left", ClientID: "a", PairID: "a"},
		{WeightLbs: 65, Reps: 8, Side: "right", ClientID: "b", PairID: "a"},
		{WeightLbs: 70, Reps: 7, Side: "right", ClientID: "c", PairID: "c"},
		{WeightLbs: 70, Reps: 6, Side: "left", ClientID: "d", PairID: "c"},
		{WeightLbs: 70, Reps: 5, Side: "left", ClientID: "e", PairID: "e"},
	}
	got := SetsForProgression(sided)
	want := []Set{{65, 8}, {70, 6}, {70, 5}}
	if len(got) != len(want) {
		t.Fatalf("sided: %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sided[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
	legacy := []SidedSet{{WeightLbs: 40, Reps: 10, Side: "left"}, {WeightLbs: 40, Reps: 9, Side: "right"}, {WeightLbs: 40, Reps: 10}}
	if got := SetsForProgression(legacy); len(got) != 2 || got[0].Reps != 9 || got[1].Reps != 10 {
		t.Fatalf("legacy order-based pairing: %+v", got)
	}
}

func TestFmtInt(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 3300: "3,300", 1234567: "1,234,567"} {
		if got := fmtInt(n); got != want {
			t.Errorf("fmtInt(%d) = %q", n, got)
		}
	}
}
