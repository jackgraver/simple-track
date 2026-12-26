package diet

import (
	"fmt"
	"net/http"
	"strings"

	"be-simpletracker/internal/api/apierr"

	"gorm.io/gorm"
)

// NutrientFilter is a food picker filter worked out from a food's macros. Filters compare
// against calories, not weight, because servings can be pieces or spoons.
type NutrientFilter string

const (
	HighProtein NutrientFilter = "high-protein"
	HighFiber   NutrientFilter = "high-fiber"
	HighCarbs   NutrientFilter = "high-carbs"
	LowCarbs    NutrientFilter = "low-carbs"
	LowFat      NutrientFilter = "low-fat"
)

type nutrientRule struct {
	column string
	// perGram scales grams of column before dividing by calories: kcal per gram gives a share of
	// calories, 100 gives grams per 100 kcal.
	perGram   float64
	threshold float64
	low       bool
}

// High protein is the owner's rule: at most 10 kcal per gram. High fiber is the EU nutrition claim
// limit (Regulation 1924/2006). The other thresholds are our own choice.
var nutrientRules = map[NutrientFilter]nutrientRule{
	HighProtein: {column: "protein", perGram: 100, threshold: 10},
	HighFiber:   {column: "fiber", perGram: 100, threshold: 3},
	HighCarbs:   {column: "carbs", perGram: 4, threshold: 0.45},
	LowCarbs:    {column: "carbs", perGram: 4, threshold: 0.10, low: true},
	LowFat:      {column: "fat", perGram: 9, threshold: 0.30, low: true},
}

// density is 0 for a food without calories, so it can be low in something but never high.
func (r nutrientRule) density(table string) string {
	return fmt.Sprintf("COALESCE(%[1]s.%[2]s * %[3]g / NULLIF(%[1]s.calories, 0), 0)", table, r.column, r.perGram)
}

var errUnknownNutrientFilter = apierr.New(http.StatusBadRequest, "unknown nutrient filter")

// ParseNutrientFilters reads a comma-separated list, e.g. "high-protein,low-carbs".
func ParseNutrientFilters(raw string) ([]NutrientFilter, error) {
	var filters []NutrientFilter
	for part := range strings.SplitSeq(raw, ",") {
		filter := NutrientFilter(strings.TrimSpace(part))
		if filter == "" {
			continue
		}
		if _, ok := nutrientRules[filter]; !ok {
			return nil, errUnknownNutrientFilter
		}
		filters = append(filters, filter)
	}
	return filters, nil
}

// whereNutrients keeps the rows of table (which has the macro columns) that match every filter.
func whereNutrients(tx *gorm.DB, table string, filters []NutrientFilter) *gorm.DB {
	for _, filter := range filters {
		rule := nutrientRules[filter]
		op := " >= ?"
		if rule.low {
			op = " <= ?"
		}
		tx = tx.Where(rule.density(table)+op, rule.threshold)
	}
	return tx
}

// browseByNutrient orders an empty query by the first filter, strongest match first, then by browse.
func browseByNutrient(table string, filters []NutrientFilter, browse string) string {
	if len(filters) == 0 {
		return browse
	}
	rule := nutrientRules[filters[0]]
	direction := " DESC, "
	if rule.low {
		direction = " ASC, "
	}
	return rule.density(table) + direction + browse
}
