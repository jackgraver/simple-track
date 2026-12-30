package diet

import (
	"regexp"
	"strings"
	"time"

	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// Meal represents a logged meal instance (foods eaten in one sitting); day_logs reference this.
type Meal struct {
	gorm.Model
	database.Owner
	Name  string     `json:"name" gorm:"not null"`
	Items []MealItem `json:"items" gorm:"constraint:OnDelete:CASCADE;"`
	// ClientID is a client-generated uuid that makes creates idempotent (unique when set).
	ClientID *string `json:"client_id,omitempty" gorm:"type:uuid"`
}

func (m Meal) TableName() string { return "meals" }

// MealItem represents an item in a meal
type MealItem struct {
	gorm.Model
	database.Owner
	MealID          uint    `json:"meal_id" gorm:"not null;index"`
	FoodID          uint    `json:"food_id" gorm:"not null;index"`
	Amount          float32 `json:"amount"`
	GroupID         string  `json:"group_id" gorm:"index"`
	GroupLabel      string  `json:"group_label"`
	CompositeFoodID *uint   `json:"composite_food_id"`
	Meal            Meal    `json:"meal"`
	Food            Food    `json:"food"`
}

func (m MealItem) TableName() string { return "meal_items" }

// SavedMeal is a reusable template (e.g. meals you eat often), not tied to a specific day log.
type SavedMeal struct {
	gorm.Model
	database.Owner
	Name  string          `json:"name" gorm:"not null"`
	Items []SavedMealItem `json:"items" gorm:"constraint:OnDelete:CASCADE;"`
	// Score is the search rank (internal/search) when the list answers a text query.
	Score float64 `json:"score,omitempty" gorm:"-"`
	// PlannedCount is how often it was planned on a day in the last SavedMealUsageDays (logged or not).
	PlannedCount int `json:"planned_count" gorm:"-"`
	// LastPlannedAt is when it was last added to a plan.
	LastPlannedAt *time.Time `json:"last_planned_at,omitempty" gorm:"-"`
}

func (s SavedMeal) TableName() string { return "saved_meals" }

// SavedMealItem represents an item in a saved meal
type SavedMealItem struct {
	gorm.Model
	database.Owner
	SavedMealID     uint      `json:"saved_meal_id" gorm:"not null;index"`
	FoodID          uint      `json:"food_id" gorm:"not null;index"`
	Amount          float64   `json:"amount"`
	GroupID         string    `json:"group_id" gorm:"index"`
	GroupLabel      string    `json:"group_label"`
	CompositeFoodID *uint     `json:"composite_food_id"`
	SavedMeal       SavedMeal `json:"-"`
	Food            Food      `json:"food"`
}

func (s SavedMealItem) TableName() string { return "saved_meal_items" }

// FatBreakdown is the kinds of fat in one serving, in grams. nil means not known, not zero. It is
// not a table: gorm embeds the fields as columns of foods.
type FatBreakdown struct {
	SaturatedFat *float32 `json:"saturated_fat"`
	TransFat     *float32 `json:"trans_fat"`
	MonoFat      *float32 `json:"mono_fat"`
	PolyFat      *float32 `json:"poly_fat"`
}

// fatFloatTolerance absorbs floating-point error, so 0.1 + 0.2 isn't "more than" 0.3.
const fatFloatTolerance = 0.001

func (b FatBreakdown) validate(total float32) string {
	var sum float32
	for _, g := range []*float32{b.SaturatedFat, b.TransFat, b.MonoFat, b.PolyFat} {
		if g == nil {
			continue
		}
		if *g < 0 {
			return "fat breakdown values must not be negative"
		}
		sum += *g
	}
	if sum > total+fatFloatTolerance {
		return "the kinds of fat add up to more than the total fat"
	}
	return ""
}

// Food represents a food item
type Food struct {
	gorm.Model
	database.Creator
	Name           string  `json:"name" gorm:"not null"`
	ServingType    string  `json:"serving_type" gorm:"not null"`
	ServingAmount  float32 `json:"serving_amount" gorm:"not null"`
	Calories       float32 `json:"calories" gorm:"not null"`
	Protein        float32 `json:"protein"`
	Fiber          float32 `json:"fiber"`
	Carbs          float32 `json:"carbs"`
	Fat            float32 `json:"fat"`
	FatBreakdown   `gorm:"embedded"`
	VariantGroupID *uint  `json:"variant_group_id" gorm:"index"`
	QuickEntry     bool   `json:"quick_entry" gorm:"default:false;index"`
	IsGlobal       bool   `json:"is_global" gorm:"not null;default:false"`
	CanEdit        bool   `json:"can_edit" gorm:"-"`
	Variants       []Food `json:"variants,omitempty" gorm:"-"`
}

func (f Food) TableName() string { return "foods" }

var quickLogFoodNameSuffix = regexp.MustCompile(`\s*\[ql-\d+\]\s*$`)

// NormalizeQuickLogFoodNameForResponse overwrites Name with the human-readable value for API
// responses only (in-memory; DB row unchanged). Applies to quick-entry rows or legacy names that
// end with our uniquifier suffix.
func NormalizeQuickLogFoodNameForResponse(f *Food) {
	if f == nil {
		return
	}
	if !f.QuickEntry && !quickLogFoodNameSuffix.MatchString(f.Name) {
		return
	}
	f.Name = strings.TrimRight(quickLogFoodNameSuffix.ReplaceAllString(f.Name, ""), " \t")
}

// FoodWithVariants is one food row for the food picker, including optional sibling variant foods.
type FoodWithVariants struct {
	Food
	Variants []Food `json:"variants,omitempty"`
	// Tags are the caller's own names for the food (FoodTag).
	Tags []string `json:"tags,omitempty"`
	// Score is the search rank (internal/search) when the list answers a text query.
	Score float64 `json:"score,omitempty"`
}

// CompositeFood is a reusable recipe (multiple foods + amounts); logging expands to grouped meal items.
type CompositeFood struct {
	gorm.Model
	database.Owner
	Name  string              `json:"name" gorm:"not null"`
	Items []CompositeFoodItem `json:"items" gorm:"constraint:OnDelete:CASCADE;"`
	// Score is the search rank (internal/search) when the list answers a text query.
	Score float64 `json:"score,omitempty" gorm:"-"`
}

func (c CompositeFood) TableName() string { return "composite_foods" }

// CompositeFoodItem is one ingredient line in a composite food.
type CompositeFoodItem struct {
	gorm.Model
	database.Owner
	CompositeFoodID uint          `json:"composite_food_id" gorm:"not null;index"`
	FoodID          uint          `json:"food_id" gorm:"not null;index"`
	Amount          float32       `json:"amount"`
	CompositeFood   CompositeFood `json:"-"`
	Food            Food          `json:"food"`
}

func (c CompositeFoodItem) TableName() string { return "composite_food_items" }
