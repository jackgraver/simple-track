package service

import (
	"math"

	"be-simpletracker/internal/core/progress/models"
)

const (
	kcalPerGramProtein = 4
	kcalPerGramCarbs   = 4
	kcalPerGramFat     = 9

	carbFloorGrams = 50
)

// DietTargets are one version of the daily diet targets.
type DietTargets struct {
	Calories float64 `json:"calories"`
	Protein  float64 `json:"protein"`
	Fiber    float64 `json:"fiber"`
	Carbs    float64 `json:"carbs"`
	Fat      float64 `json:"fat"`
}

// ShiftCalories moves the calorie target by delta kcal. Protein and fiber stay; carbs and fat
// absorb the change in proportion to their current calories, rounded to whole grams and never
// below zero.
func ShiftCalories(t DietTargets, delta float64) (DietTargets, error) {
	carbKcal, fatKcal := t.Carbs*kcalPerGramCarbs, t.Fat*kcalPerGramFat
	total := carbKcal + fatKcal
	if total <= 0 {
		return t, conflict("there are no carbs or fat targets to adjust")
	}
	next := t
	next.Calories = t.Calories + delta
	if next.Calories <= t.Protein*kcalPerGramProtein {
		return t, conflict("calories would fall to the protein target or below")
	}
	next.Carbs = math.Max(0, math.Round(t.Carbs+delta*carbKcal/total/kcalPerGramCarbs))
	next.Fat = math.Max(0, math.Round(t.Fat+delta*fatKcal/total/kcalPerGramFat))
	return next, nil
}

// ShiftCaloriesInRanges moves the calorie target by delta kcal, keeping protein and fat in their
// ranges. A macro outside its range goes to the nearest bound, and carbs take that difference and
// the change, down to carbFloorGrams or where they already were if lower. What is left then lowers
// fat, then protein, each only as far as a minimum the user set. With no ranges set this is
// ShiftCalories.
func ShiftCaloriesInRanges(t DietTargets, delta float64, r models.MacroRanges) (DietTargets, error) {
	if r == (models.MacroRanges{}) {
		return ShiftCalories(t, delta)
	}
	next := t
	next.Calories = t.Calories + delta
	next.Protein = clampGrams(t.Protein, r.ProteinMinG, r.ProteinMaxG)
	next.Fat = clampGrams(t.Fat, r.FatMinG, r.FatMaxG)

	carbFloor := math.Min(carbFloorGrams, math.Round(t.Carbs))
	// balanceCarbs gives carbs the rest of the change and returns the kcal they are short of the floor.
	balanceCarbs := func() float64 {
		kcal := delta - (next.Protein-t.Protein)*kcalPerGramProtein - (next.Fat-t.Fat)*kcalPerGramFat
		next.Carbs = math.Round(t.Carbs + kcal/kcalPerGramCarbs)
		return (carbFloor - next.Carbs) * kcalPerGramCarbs
	}

	short := balanceCarbs()
	if short > 0 {
		next.Fat = lowerGrams(next.Fat, short/kcalPerGramFat, r.FatMinG)
		short = balanceCarbs()
	}
	if short > 0 {
		next.Protein = lowerGrams(next.Protein, short/kcalPerGramProtein, r.ProteinMinG)
		short = balanceCarbs()
	}
	if short > 0 {
		return t, conflict("that change doesn't fit your protein and fat ranges with at least " + fmtNum(carbFloor) + " g of carbs")
	}
	if next.Calories <= next.Protein*kcalPerGramProtein {
		return t, conflict("calories would fall to the protein target or below")
	}
	return next, nil
}

func clampGrams(g float64, lo, hi *int) float64 {
	if lo != nil {
		g = math.Max(g, float64(*lo))
	}
	if hi != nil {
		g = math.Min(g, float64(*hi))
	}
	return g
}

// lowerGrams takes at least by grams off g, to a whole gram, stopping at lo. Without lo, g stays.
func lowerGrams(g, by float64, lo *int) float64 {
	if lo == nil {
		return g
	}
	return math.Max(float64(*lo), math.Floor(g-by))
}
