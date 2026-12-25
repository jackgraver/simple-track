package diet

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// FoodTag is a food picker filter worked out from a food's macros; nothing is stored on the food.
// Tags compare against calories, not weight, because servings can be pieces or spoons.
type FoodTag string

const (
	TagHighProtein FoodTag = "high-protein"
	TagHighFiber   FoodTag = "high-fiber"
	TagHighCarb    FoodTag = "high-carb"
	TagLowCarb     FoodTag = "low-carb"
	TagLowFat      FoodTag = "low-fat"
)

type foodTagRule struct {
	column string
	// perGram scales grams of column before dividing by calories: kcal per gram gives a share of
	// calories, 100 gives grams per 100 kcal.
	perGram   float64
	threshold float64
	low       bool
}

// High protein (20% of calories) and high fiber (3 g per 100 kcal) are the EU nutrition claim
// limits (Regulation 1924/2006). The other thresholds are our own choice.
var foodTagRules = map[FoodTag]foodTagRule{
	TagHighProtein: {column: "protein", perGram: 4, threshold: 0.20},
	TagHighFiber:   {column: "fiber", perGram: 100, threshold: 3},
	TagHighCarb:    {column: "carbs", perGram: 4, threshold: 0.45},
	TagLowCarb:     {column: "carbs", perGram: 4, threshold: 0.10, low: true},
	TagLowFat:      {column: "fat", perGram: 9, threshold: 0.30, low: true},
}

// density is 0 for a food without calories, so it can be low in something but never high.
func (r foodTagRule) density(table string) string {
	return fmt.Sprintf("COALESCE(%[1]s.%[2]s * %[3]g / NULLIF(%[1]s.calories, 0), 0)", table, r.column, r.perGram)
}

// ParseFoodTags reads a comma-separated tag list; an unknown tag is an error (respond 400).
func ParseFoodTags(raw string) ([]FoodTag, error) {
	var tags []FoodTag
	for part := range strings.SplitSeq(raw, ",") {
		tag := FoodTag(strings.TrimSpace(part))
		if tag == "" {
			continue
		}
		if _, ok := foodTagRules[tag]; !ok {
			return nil, fmt.Errorf("unknown food tag %q", tag)
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

// whereFoodTags keeps the rows of table (which has the macro columns) that match every tag.
func whereFoodTags(tx *gorm.DB, table string, tags []FoodTag) *gorm.DB {
	for _, tag := range tags {
		rule := foodTagRules[tag]
		op := " >= ?"
		if rule.low {
			op = " <= ?"
		}
		tx = tx.Where(rule.density(table)+op, rule.threshold)
	}
	return tx
}

// browseByFoodTags orders an empty query by the first tag, strongest match first, then by browse.
func browseByFoodTags(table string, tags []FoodTag, browse string) string {
	if len(tags) == 0 {
		return browse
	}
	rule := foodTagRules[tags[0]]
	direction := " DESC, "
	if rule.low {
		direction = " ASC, "
	}
	return rule.density(table) + direction + browse
}
