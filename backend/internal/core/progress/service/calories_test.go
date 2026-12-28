package service

import (
	"errors"
	"testing"

	"be-simpletracker/internal/api/apierr"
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
