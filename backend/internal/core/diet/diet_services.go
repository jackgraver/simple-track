package diet

import (
	"context"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"
)

type SavedMealPlannedUsage struct {
	ReferenceCount int64 `json:"reference_count"`
}

type DayWithTotals struct {
	Day    *DietDay
	Totals MealDayTotals
}

func MealPlanOn(ctx context.Context, date clock.Day) (DietDay, MealDayTotals, error) {
	days, err := DaysOn(ctx, []clock.Day{date})
	if err != nil {
		return DietDay{}, MealDayTotals{}, err
	}
	return *days[0].Day, days[0].Totals, nil
}

func MealPlanWeek(ctx context.Context) ([]DietDay, error) {
	today, err := userday.Today(ctx)
	if err != nil {
		return nil, err
	}
	return DaysByDateRange(ctx, today.AddDays(-3), today.AddDays(3))
}

// MealPlanMonth is every day of the month starting on first.
func MealPlanMonth(ctx context.Context, first clock.Day) ([]DietDay, error) {
	return DaysByDateRange(ctx, first, lastOfMonth(first))
}

// MonthPlannedSummary counts the planned meals of each day of the month starting on first (index 0
// is the 1st): those still to eat, and all of them.
func MonthPlannedSummary(ctx context.Context, first clock.Day) (unlogged, all []int, err error) {
	last := lastOfMonth(first)
	unloggedOn, allOn, err := CountPlannedMealsPerDay(ctx, first, last)
	if err != nil {
		return nil, nil, err
	}
	for d := first; !d.After(last); d = d.AddDays(1) {
		unlogged = append(unlogged, unloggedOn[d])
		all = append(all, allOn[d])
	}
	return unlogged, all, nil
}

func MealPlanDay(ctx context.Context, id uint) (DietDay, MealDayTotals, error) {
	day, err := DayByIDGeneric(ctx, id)
	if err != nil {
		return DietDay{}, MealDayTotals{}, err
	}
	tot := CalculateTotals(ctx, day.ID)
	return day, tot, nil
}

func DayWithTotalsByID(ctx context.Context, id int) (DayWithTotals, error) {
	day, err := DayByID(ctx, id)
	if err != nil {
		return DayWithTotals{}, err
	}
	return DayWithTotals{Day: day, Totals: CalculateTotals(ctx, day.ID)}, nil
}

// CreateFood adds a food: global when the admin adds it (unless isGlobal is false), otherwise
// private to the caller. Only the admin may ask for a global one.
func CreateFood(ctx context.Context, food *Food, relatedFoodID *uint, isGlobal *bool) (*Food, error) {
	admin := isAdmin(ctx)
	if isGlobal != nil && *isGlobal && !admin {
		return nil, ErrForbidden
	}
	food.ID = 0
	food.VariantGroupID = nil
	food.IsGlobal = admin && (isGlobal == nil || *isGlobal)
	if err := FoodCreateWithOptionalRelated(ctx, food, relatedFoodID); err != nil {
		return nil, err
	}
	EnrichFoodVariants(ctx, food)
	return food, nil
}

func UpdateFood(ctx context.Context, id uint, in FoodFields) (*Food, error) {
	food, err := FoodUpdate(ctx, id, in)
	if err != nil {
		return nil, err
	}
	EnrichFoodVariants(ctx, food)
	return food, nil
}

func SavedMealPlannedUsageInfo(ctx context.Context, savedMealID uint) (SavedMealPlannedUsage, error) {
	var out SavedMealPlannedUsage
	count, err := CountUnloggedPlannedBySavedMealID(ctx, savedMealID)
	if err != nil {
		return out, err
	}
	out.ReferenceCount = count
	return out, nil
}

func mealFromSaved(sm *SavedMeal) *Meal {
	m := &Meal{Name: sm.Name}
	for _, it := range sm.Items {
		m.Items = append(m.Items, MealItem{
			FoodID:          it.FoodID,
			Amount:          float32(it.Amount),
			GroupID:         it.GroupID,
			GroupLabel:      it.GroupLabel,
			CompositeFoodID: it.CompositeFoodID,
		})
	}
	return m
}

func PlanSavedMeal(ctx context.Context, date clock.Day, savedMealID uint, clientID string) error {
	sm, err := SavedMealByID(ctx, savedMealID)
	if err != nil {
		return err
	}
	return AddPlannedMealFromSavedMeal(ctx, date, savedMealID, mealFromSaved(sm), clientID)
}

func ReorderPlannedMeals(ctx context.Context, date clock.Day, refs []PlannedRef) error {
	day, err := FindDayByDate(ctx, date)
	if err != nil {
		return err
	}
	orderedIDs, err := plannedRefIDs(ctx, day.ID, refs)
	if err != nil {
		return err
	}
	return PlannedMealReorder(ctx, day.ID, orderedIDs)
}

func DeletePlannedMeal(ctx context.Context, date clock.Day, plannedMealID uint) error {
	day, err := FindDayByDate(ctx, date)
	if err != nil {
		return err
	}
	return PlannedMealDelete(ctx, plannedMealID, day.ID)
}

func SetPlannedMealSkipped(ctx context.Context, date clock.Day, plannedMealID uint, skipped bool) error {
	day, err := FindDayByDate(ctx, date)
	if err != nil {
		return err
	}
	return PlannedMealSetSkipped(ctx, plannedMealID, day.ID, skipped)
}

func QuickLogDay(ctx context.Context, params QuickLogParams) (DayWithTotals, error) {
	dayID, err := QuickLogMeal(ctx, params)
	if err != nil {
		return DayWithTotals{}, err
	}
	return DayWithTotalsByID(ctx, int(dayID))
}

func DayWithTotalsForDay(ctx context.Context, day *DietDay) DayWithTotals {
	return DayWithTotals{Day: day, Totals: CalculateTotals(ctx, day.ID)}
}

func ReloadDayWithTotals(ctx context.Context, day *DietDay) (DayWithTotals, error) {
	return DayWithTotalsByID(ctx, int(day.ID))
}
