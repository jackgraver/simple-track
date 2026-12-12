package service

import "math"

const (
	kcalPerGramProtein = 4
	kcalPerGramCarbs   = 4
	kcalPerGramFat     = 9
)

// DietTargets are one version of the daily diet targets.
type DietTargets struct {
	Calories float64
	Protein  float64
	Fiber    float64
	Carbs    float64
	Fat      float64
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
