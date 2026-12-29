package service

import (
	"errors"
	"testing"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/core/progress/models"
)

func TestShiftCalories_splitsByCalorieShareAndRounds(t *testing.T) {
	base := DietTargets{Calories: 2500, Protein: 180, Fiber: 30, Carbs: 250, Fat: 70}
	cases := []struct {
		name         string
		delta        float64
		wantCal      float64
		wantC, wantF float64
	}{
		{"cut", -150, 2350, 227, 64},
		{"add", 200, 2700, 281, 79},
		{"carbs clamp at zero", -2000, 500, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := base
			if c.name == "carbs clamp at zero" {
				in.Protein = 100
			}
			got, err := ShiftCalories(in, c.delta)
			if err != nil {
				t.Fatal(err)
			}
			if got.Calories != c.wantCal || got.Carbs != c.wantC || got.Fat != c.wantF {
				t.Fatalf("got %+v", got)
			}
			if got.Protein != in.Protein || got.Fiber != in.Fiber {
				t.Fatalf("protein or fiber moved: %+v", got)
			}
		})
	}
}

func TestShiftCalories_refusesWhatCannotApply(t *testing.T) {
	var cf *apierr.Error
	if _, err := ShiftCalories(DietTargets{Calories: 2000, Protein: 180, Carbs: 200, Fat: 60}, -1300); !errors.As(err, &cf) {
		t.Fatalf("below protein: %v", err)
	}
	if _, err := ShiftCalories(DietTargets{Calories: 2000, Protein: 180}, 100); !errors.As(err, &cf) {
		t.Fatalf("no carbs or fat: %v", err)
	}
}

func TestFmtNum(t *testing.T) {
	for in, want := range map[float64]string{0: "0", 950: "950", 2500: "2,500", 1234567: "1,234,567", 2.5: "2.5", -1500: "-1,500"} {
		if got := fmtNum(in); got != want {
			t.Errorf("fmtNum(%v) = %q, want %q", in, got, want)
		}
	}
}

func grams(n int) *int { return &n }

func TestShiftCaloriesInRanges(t *testing.T) {
	type macros struct{ cal, p, c, f float64 }
	both := models.MacroRanges{ProteinMinG: grams(140), ProteinMaxG: grams(170), FatMinG: grams(50), FatMaxG: grams(80)}
	cases := []struct {
		name   string
		in     macros
		delta  float64
		ranges models.MacroRanges
		want   macros
	}{
		{"no ranges is ShiftCalories", macros{2500, 180, 250, 70}, -150, models.MacroRanges{}, macros{2350, 180, 227, 64}},
		{"carbs absorb a cut", macros{2600, 140, 386, 55}, -150, both, macros{2450, 140, 349, 55}},
		{"carbs absorb an increase", macros{2600, 140, 386, 55}, 200, both, macros{2800, 140, 436, 55}},
		{"carbs land exactly on the floor", macros{1702, 160, 90, 78}, -160, both, macros{1542, 160, 50, 78}},
		{"fat moves once carbs reach the floor", macros{1702, 160, 90, 78}, -200, both, macros{1502, 160, 51, 73}},
		{"protein moves once fat reaches its minimum", macros{1330, 160, 60, 50}, -100, both, macros{1230, 145, 50, 50}},
		{"fat and protein both move", macros{1340, 160, 55, 52}, -100, both, macros{1240, 145, 50, 50}},
		{"fat above its range comes down, carbs take the difference", macros{2590, 150, 260, 100}, -100, both, macros{2490, 150, 280, 80}},
		{"fat below its range comes up, carbs pay for it", macros{2000, 150, 260, 40}, -100, both, macros{1900, 150, 213, 50}},
		{"protein below its range comes up", macros{2000, 120, 260, 53}, -100, both, macros{1900, 140, 215, 53}},
		{"protein above its range comes down", macros{2300, 200, 260, 51}, 100, both, macros{2400, 170, 315, 51}},
		{"carbs already under the floor aren't cut further", macros{1510, 150, 30, 78}, -90, both, macros{1420, 150, 30, 68}},
		{"carbs already under the floor still grow", macros{1510, 150, 30, 78}, 40, both, macros{1550, 150, 40, 78}},
		{"only a fat range: protein stays", macros{1702, 160, 90, 78}, -200, models.MacroRanges{FatMinG: grams(50)}, macros{1502, 160, 51, 73}},
		{"only a protein range: fat stays", macros{1702, 160, 90, 78}, -200, models.MacroRanges{ProteinMinG: grams(140)}, macros{1502, 150, 50, 78}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := DietTargets{Calories: c.in.cal, Protein: c.in.p, Carbs: c.in.c, Fat: c.in.f, Fiber: 30}
			got, err := ShiftCaloriesInRanges(in, c.delta, c.ranges)
			if err != nil {
				t.Fatal(err)
			}
			want := DietTargets{Calories: c.want.cal, Protein: c.want.p, Carbs: c.want.c, Fat: c.want.f, Fiber: 30}
			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestShiftCaloriesInRanges_refusesWhatDoesNotFit(t *testing.T) {
	cases := []struct {
		name   string
		in     DietTargets
		delta  float64
		ranges models.MacroRanges
	}{
		{"everything at its minimum", DietTargets{Calories: 1210, Protein: 140, Carbs: 50, Fat: 50}, -100,
			models.MacroRanges{ProteinMinG: grams(140), FatMinG: grams(50)}},
		{"no minimums to move to", DietTargets{Calories: 1702, Protein: 160, Carbs: 90, Fat: 78}, -200,
			models.MacroRanges{ProteinMaxG: grams(170), FatMaxG: grams(80)}},
		{"raising to the minimums costs more than the carbs", DietTargets{Calories: 1500, Protein: 100, Carbs: 100, Fat: 70}, -100,
			models.MacroRanges{ProteinMinG: grams(180), FatMinG: grams(70)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ShiftCaloriesInRanges(c.in, c.delta, c.ranges)
			var cf *apierr.Error
			if !errors.As(err, &cf) || got != c.in {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
