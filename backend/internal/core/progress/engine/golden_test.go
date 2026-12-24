package engine

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
)

var update = flag.Bool("update", false, "rewrite the golden files")

const (
	benchID = 10
	ohpID   = 11
	curlID  = 12
)

var noise = []float64{0.3, -0.4, 0.1, -0.2, 0.4, -0.1, 0.2}

type dayFn func(i int, d clock.Day) DailyFacts

// span builds contiguous days from first to last inclusive.
func span(first, last string, fn dayFn) []DailyFacts {
	var out []DailyFacts
	for i, d := 0, day(first); !d.After(day(last)); i, d = i+1, d.AddDays(1) {
		out = append(out, fn(i, d))
	}
	return out
}

// weightAt is start lb falling (or rising) rate lb a week, with a deterministic wobble.
func weightAt(start, rate float64, i int) *float64 {
	return ptr(r2(start + rate*float64(i)/7 + noise[i%7]))
}

type habitDay struct {
	weight   func(i int) *float64
	steps    int
	cardio   int
	sessions func(d clock.Day) int
	kcal     float64
	target   float64
}

func (h habitDay) fn() dayFn {
	return func(i int, d clock.Day) DailyFacts {
		f := DailyFacts{Date: d, CardioMinutes: 0}
		if h.weight != nil {
			f.WeightLbs = h.weight(i)
		}
		if h.steps > 0 {
			f.Steps = ptr(h.steps + (i%5)*400)
		}
		if h.sessions != nil {
			f.Sessions = h.sessions(d)
			if f.Sessions > 0 {
				f.CardioMinutes = h.cardio
			}
		}
		if h.target > 0 {
			f.KcalTarget, f.ProteinTarget = ptr(h.target), ptr(180.0)
		}
		if h.kcal > 0 {
			f.KcalLogged, f.ProteinLogged = ptr(h.kcal+float64(i%3)*40), ptr(170.0)
		}
		return f
	}
}

// trainDays is 4 sessions in the week starting Monday: Mon, Tue, Thu, Sat.
func trainDays(d clock.Day) int {
	switch d.Weekday() {
	case 1, 2, 4, 6:
		return 1
	}
	return 0
}

func habits(steps, cardio, sessions int) *models.HabitTarget {
	return &models.HabitTarget{StepsPerDay: &steps, CardioMinutesPerWeek: &cardio, SessionsPerWeek: &sessions}
}

func cut(rate float64, target *float64) *models.Phase {
	return &models.Phase{Kind: "cut", StartedOn: day("2026-10-12"), TargetRateLbs: rate, TargetWeightLbs: target}
}

func goals() []Goal {
	return []Goal{
		{ID: 1, ExerciseID: benchID, ExerciseName: "Barbell Bench Press", WeightLbs: 225, Reps: 2},
		{ID: 2, ExerciseID: ohpID, ExerciseName: "Overhead Press", WeightLbs: 135, Reps: 5},
	}
}

func session(ex uint, date string, sets ...Set) LiftSession {
	return LiftSession{ExerciseID: ex, Date: day(date), Sets: sets}
}

func sets(weight float64, reps ...int) []Set {
	var out []Set
	for _, r := range reps {
		out = append(out, Set{WeightLbs: weight, Reps: r})
	}
	return out
}

func weekly(ex uint, dates []string, weights []float64, reps int) []LiftSession {
	var out []LiftSession
	for i, d := range dates {
		out = append(out, LiftSession{ExerciseID: ex, Date: day(d), Sets: sets(weights[i], reps, reps, reps-1)})
	}
	return out
}

var weekDates = []string{"2026-10-27", "2026-11-03", "2026-11-10", "2026-11-17", "2026-11-24"}

func scenarios() map[string]Input {
	week, closed := day("2026-11-23"), day("2026-11-30")
	good := habitDay{steps: 9000, cardio: 15, sessions: trainDays, kcal: 2300, target: 2500}
	target := 180.0
	cases := map[string]Input{}

	good1 := good
	good1.weight = func(i int) *float64 { return weightAt(190, -0.75, i) }
	cases["cut_on_pace"] = Input{
		WeekStart: week, Today: closed, Phase: cut(-0.75, &target), Goals: goals(), Habits: habits(8000, 60, 4), DietRating: ptr(4),
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", good1.fn()),
			Lifts: append(weekly(benchID, weekDates, []float64{200, 200, 205, 205, 205}, 5),
				weekly(ohpID, weekDates, []float64{115, 115, 120, 120, 125}, 5)...),
		},
	}

	flat := good
	flat.weight = func(i int) *float64 { return weightAt(190-0.75*(1-float64(min(i, 7))/7), 0, i) }
	cases["cut_stalled_two_weeks"] = Input{
		WeekStart: week, Today: closed, Phase: cut(-0.75, &target), Goals: goals(), Habits: habits(8000, 60, 4),
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", flat.fn()),
			Lifts: append(weekly(benchID, weekDates, []float64{200, 205, 205, 210, 215}, 5),
				weekly(ohpID, weekDates, []float64{115, 115, 120, 120, 125}, 5)...),
		},
	}

	cases["cut_stalled_bad_rating_holds_cut"] = cases["cut_stalled_two_weeks"]
	held := cases["cut_stalled_bad_rating_holds_cut"]
	held.DietRating = ptr(2)
	cases["cut_stalled_bad_rating_holds_cut"] = held

	gain := good
	gain.kcal, gain.target = 3100, 3200
	gain.weight = func(i int) *float64 { return weightAt(170, 0.5, i) }
	cases["gain_lifts_up"] = Input{
		WeekStart: week, Today: closed, Habits: habits(7000, 0, 4), DietRating: ptr(5),
		Phase: &models.Phase{Kind: "gain", StartedOn: day("2026-09-01"), TargetRateLbs: 0.5},
		Goals: goals(),
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", gain.fn()),
			Lifts: append(weekly(benchID, weekDates, []float64{185, 190, 195, 200, 205}, 5),
				weekly(ohpID, weekDates, []float64{105, 110, 110, 115, 120}, 5)...),
		},
	}

	cases["cut_losing_strength"] = Input{
		WeekStart: week, Today: closed, Phase: cut(-0.75, &target), Goals: goals(), Habits: habits(8000, 60, 4), DietRating: ptr(4),
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", func(i int, d clock.Day) DailyFacts {
				f := good1.fn()(i, d)
				f.ProteinLogged = ptr(140.0)
				return f
			}),
			Lifts: append(weekly(benchID, weekDates, []float64{205, 205, 200, 195, 190}, 5),
				weekly(ohpID, weekDates, []float64{125, 120, 120, 115, 115}, 5)...),
		},
	}

	acceptLoss := cases["cut_losing_strength"]
	acceptLoss.Phase = cut(-0.75, &target)
	acceptLoss.Phase.StrengthGoal = ptr(models.StrengthAcceptLoss)
	cases["cut_accept_loss"] = acceptLoss

	progress := cases["cut_on_pace"]
	progress.Phase = cut(-0.75, &target)
	progress.Phase.StrengthGoal = ptr(models.StrengthProgress)
	cases["cut_progress_strength"] = progress

	cases["gain_outpacing_strength"] = Input{
		WeekStart: week, Today: closed, Habits: habits(7000, 0, 4), DietRating: ptr(4),
		Phase: &models.Phase{Kind: "gain", StartedOn: day("2026-09-01"), TargetRateLbs: 0.5},
		Goals: goals(),
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", gain.fn()),
			Lifts: append(weekly(benchID, weekDates, []float64{200, 200, 200, 200, 200}, 5),
				weekly(ohpID, weekDates, []float64{115, 115, 115, 115, 115}, 5)...),
		},
	}

	patchy := good1
	patchy.kcal = 0
	patchyDays := span("2026-10-26", "2026-11-29", func(i int, d clock.Day) DailyFacts {
		f := patchy.fn()(i, d)
		switch d.String() {
		case "2026-11-23", "2026-11-24":
			f.KcalLogged, f.ProteinLogged = ptr(2200.0), ptr(165.0)
		case "2026-11-25":
			f.KcalLogged, f.ProteinLogged = ptr(900.0), ptr(60.0)
		}
		return f
	})
	cases["patchy_diet"] = Input{
		WeekStart: week, Today: closed, Phase: cut(-0.75, &target), Goals: goals(), Habits: habits(8000, 60, 4),
		Facts: Facts{Days: patchyDays, Lifts: weekly(benchID, weekDates, []float64{200, 205, 205, 210, 215}, 5)},
	}

	lazy := flat
	lazy.steps, lazy.cardio = 5000, 10
	lazy.sessions = func(d clock.Day) int {
		if d.Weekday() == 1 || d.Weekday() == 4 {
			return 1
		}
		return 0
	}
	cases["habits_below_closed_week"] = Input{
		WeekStart: week, Today: closed, Phase: cut(-0.75, &target), Habits: habits(8000, 60, 4), DietRating: ptr(3),
		Facts: Facts{Days: span("2026-10-26", "2026-11-29", lazy.fn())},
	}

	gainEveryOther := gain
	cases["lift_stalled_every_other_week"] = Input{
		WeekStart: week, Today: closed, Habits: habits(7000, 0, 4),
		Phase: &models.Phase{Kind: "gain", StartedOn: day("2026-09-01"), TargetRateLbs: 0.5},
		Goals: goals(),
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", gainEveryOther.fn()),
			Lifts: append(weekly(benchID, []string{"2026-10-13", "2026-10-27", "2026-11-10", "2026-11-24"}, []float64{200, 205, 205, 205}, 3),
				weekly(ohpID, weekDates, []float64{105, 110, 110, 115, 120}, 5)...),
		},
	}

	achieved := Input{
		WeekStart: week, Today: closed, Phase: cut(-0.75, &target), Goals: goals(), Habits: habits(8000, 60, 4),
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", good1.fn()),
			Lifts: append(weekly(benchID, weekDates[:4], []float64{200, 205, 210, 215}, 5),
				session(benchID, "2026-11-25", Set{205, 5}, Set{225, 3}),
				session(ohpID, "2026-11-24", Set{130, 5})),
		},
	}
	cases["goal_achieved"] = achieved

	cases["empty"] = Input{
		WeekStart: week, Today: closed,
		Facts: Facts{Days: span("2026-11-23", "2026-11-29", func(i int, d clock.Day) DailyFacts { return DailyFacts{Date: d} })},
	}

	mid := good1
	cases["mid_week_partial"] = Input{
		WeekStart: week, Today: day("2026-11-26"), Phase: cut(-0.75, &target), Goals: goals(), Habits: habits(8000, 60, 4), DietRating: nil,
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", func(i int, d clock.Day) DailyFacts {
				f := mid.fn()(i, d)
				if d.After(day("2026-11-26")) {
					f.WeightLbs, f.Steps, f.Sessions, f.CardioMinutes = ptr(300.0), ptr(1), 9, 999
				}
				return f
			}),
			Lifts: append(weekly(benchID, weekDates, []float64{200, 200, 205, 205, 210}, 5),
				session(ohpID, "2026-11-28", Set{500, 1})),
		},
	}

	reached := good
	reached.weight = func(i int) *float64 { return weightAt(181.5-0.75*float64(i)/7, 0, i) }
	cases["cut_target_reached"] = Input{
		WeekStart: week, Today: closed, Phase: cut(-0.75, &target), Habits: habits(8000, 60, 4),
		Facts: Facts{Days: span("2026-10-26", "2026-11-29", reached.fn())},
	}

	curl := func(date string, sets ...SidedSet) LiftSession {
		return LiftSession{ExerciseID: curlID, Date: day(date), Sets: SetsForProgression(sets)}
	}
	side := func(w float64, r int, s, id, pair string) SidedSet {
		return SidedSet{WeightLbs: w, Reps: r, Side: s, ClientID: id, PairID: pair}
	}
	cases["unilateral_lifts"] = Input{
		WeekStart: week, Today: closed, Habits: habits(8000, 60, 4),
		Phase: &models.Phase{Kind: "maintain", StartedOn: day("2026-09-01")},
		Goals: []Goal{{ID: 3, ExerciseID: curlID, ExerciseName: "Dumbbell Curl", WeightLbs: 40, Reps: 8}},
		Facts: Facts{
			Days: span("2026-10-26", "2026-11-29", good.fn()),
			Lifts: []LiftSession{
				curl("2026-11-03",
					side(35, 8, "left", "a1", "a1"), side(30, 8, "right", "a2", "a1"),
					side(35, 7, "right", "b1", "b1"), side(35, 7, "left", "b2", "b1")),
				curl("2026-11-17",
					side(35, 9, "left", "c1", "c1"), side(35, 8, "right", "c2", "c1"),
					side(35, 8, "left", "d1", "d1"), side(35, 8, "right", "d2", "d1")),
				curl("2026-11-24",
					side(40, 8, "left", "e1", "e1"), side(35, 8, "right", "e2", "e1"),
					side(40, 6, "right", "f1", "f1"), side(40, 6, "left", "f2", "f1")),
			},
		},
	}
	return cases
}

func TestGolden(t *testing.T) {
	for name, in := range scenarios() {
		t.Run(name, func(t *testing.T) {
			got, err := json.MarshalIndent(Summarize(in), "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')
			path := filepath.Join("testdata", name+".golden.json")
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run go test ./internal/core/progress/engine -update)", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s differs from its golden file; rerun with -update and review the diff", name)
			}
		})
	}
}
