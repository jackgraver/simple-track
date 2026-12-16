package diet

import (
	"context"
	"time"

	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/search"
)

type SavedMealPlannedUsage struct {
	ReferenceCount int64 `json:"reference_count"`
}

type DayWithTotals struct {
	Day    *DietDay
	Totals MealDayTotals
}

func MealPlanToday(ctx context.Context, offset int) (DietDay, MealDayTotals, error) {
	days, err := DaysForOffsets(ctx, []int{offset})
	if err != nil {
		return DietDay{}, MealDayTotals{}, err
	}
	return *days[0].Day, days[0].Totals, nil
}

func MealPlanWeek(ctx context.Context) ([]DietDay, error) {
	today := clock.Now()
	start := today.AddDate(0, 0, -3)
	end := today.AddDate(0, 0, 3)
	return DaysByDateRange(ctx, start, end)
}

func MealPlanMonth(ctx context.Context, offset int) (days []DietDay, startOfMonth, endOfMonth time.Time, month time.Month, err error) {
	startOfMonth = clock.MonthStart(offset)
	endOfMonth = startOfMonth.AddDate(0, 1, -1)
	days, err = DaysByDateRange(ctx, startOfMonth, endOfMonth)
	if err != nil {
		return nil, startOfMonth, endOfMonth, 0, err
	}
	return days, startOfMonth, endOfMonth, startOfMonth.Month(), nil
}

func MonthPlannedSummary(ctx context.Context, monthOffset int) (unlogged, all []int, err error) {
	startOfMonth := clock.MonthStart(monthOffset)
	endOfMonth := startOfMonth.AddDate(0, 1, -1)
	dim := endOfMonth.Day()
	unloggedByDate, allByDate, err := CountPlannedMealsPerCalendarDay(ctx, startOfMonth, endOfMonth)
	if err != nil {
		return nil, nil, err
	}
	unlogged, all = make([]int, dim), make([]int, dim)
	for day := 1; day <= dim; day++ {
		k := startOfMonth.AddDate(0, 0, day-1).Format("2006-01-02")
		unlogged[day-1] = unloggedByDate[k]
		all[day-1] = allByDate[k]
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

func MealPlanDayByID(ctx context.Context, id int) (*DietDay, error) {
	return DayByID(ctx, id)
}

func DayWithTotalsByID(ctx context.Context, id int) (DayWithTotals, error) {
	day, err := DayByID(ctx, id)
	if err != nil {
		return DayWithTotals{}, err
	}
	return DayWithTotals{Day: day, Totals: CalculateTotals(ctx, day.ID)}, nil
}

func AllFoods(ctx context.Context, excludeIDs []uint) ([]Food, error) {
	return FoodsAll(ctx, excludeIDs)
}

func AllFoodsForPicker(ctx context.Context, q search.Query) ([]FoodWithVariants, error) {
	return FoodsSearch(ctx, q)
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

func DeleteFood(ctx context.Context, id uint) error {
	return FoodDelete(ctx, id)
}

func AllCompositeFoods(ctx context.Context, q search.Query) ([]CompositeFood, error) {
	return CompositeFoodsSearch(ctx, q)
}

func CreateCompositeFood(ctx context.Context, cf *CompositeFood) (uint, error) {
	return CompositeFoodCreate(ctx, cf)
}

func AllMeals(ctx context.Context, excludeIDs []uint) ([]Meal, error) {
	return MealsAll(ctx, excludeIDs)
}

func FindMealPlanDay(ctx context.Context, date time.Time) (*DietDay, error) {
	return FindDayByDate(ctx, date)
}

func DayLogExistsForMeal(ctx context.Context, dayID uint, mealID uint) (bool, error) {
	return DayLogExists(ctx, dayID, mealID)
}

func CreateMeal(ctx context.Context, meal *Meal) (uint, error) {
	return MealCreate(ctx, meal)
}

func AllSavedMeals(ctx context.Context, q search.Query) ([]SavedMeal, error) {
	return SavedMealsSearch(ctx, q)
}

func CreateSavedMeal(ctx context.Context, sm *SavedMeal) (uint, error) {
	return SavedMealCreate(ctx, sm)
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

func ReplaceSavedMeal(ctx context.Context, id uint, incoming *SavedMeal) error {
	return SavedMealReplace(ctx, id, incoming)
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

func PlanSavedMeal(ctx context.Context, offset int, savedMealID uint, clientID string) error {
	sm, err := SavedMealByID(ctx, savedMealID)
	if err != nil {
		return err
	}
	return AddPlannedMealFromSavedMeal(ctx, offset, savedMealID, mealFromSaved(sm), clientID)
}

func ReorderPlannedMeals(ctx context.Context, offset int, orderedIDs []uint) error {
	day, err := FindDayByDate(ctx, clock.ZerodTime(offset))
	if err != nil {
		return err
	}
	return PlannedMealReorder(ctx, day.ID, orderedIDs)
}

func DeletePlannedMeal(ctx context.Context, offset int, plannedMealID uint) error {
	day, err := FindDayByDate(ctx, clock.ZerodTime(offset))
	if err != nil {
		return err
	}
	return PlannedMealDelete(ctx, plannedMealID, day.ID)
}

func SetPlannedMealSkipped(ctx context.Context, offset int, plannedMealID uint, skipped bool) error {
	day, err := FindDayByDate(ctx, clock.ZerodTime(offset))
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

func GetAllPlans(ctx context.Context, params query.Params) (*query.ListResult[Plan], error) {
	return PlansGetAll(ctx, params)
}

func FindMealPlanDayByRowIDOrToday(ctx context.Context, dayID uint) (*DietDay, error) {
	if dayID != 0 {
		return MealPlanDayByID(ctx, int(dayID))
	}
	return FindMealPlanDay(ctx, clock.ZerodTime(0))
}

func DayWithTotalsForDay(ctx context.Context, day *DietDay) DayWithTotals {
	return DayWithTotals{Day: day, Totals: CalculateTotals(ctx, day.ID)}
}

func ReloadDayWithTotals(ctx context.Context, day *DietDay) (DayWithTotals, error) {
	return DayWithTotalsByID(ctx, int(day.ID))
}
