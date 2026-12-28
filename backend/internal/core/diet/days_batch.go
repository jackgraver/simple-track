package diet

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/userday"

	"gorm.io/gorm"
)

// MaxDaysPerRequest caps how many days DaysForOffsets loads in one call.
const MaxDaysPerRequest = 31

// DaysForOffsets returns the day for each offset (0 = today, 1 = yesterday), in the given order,
// creating days that don't exist yet, as GET /diet/logs/today does for one. The days, their meals
// and their totals load in a fixed number of queries however many days are asked for.
func DaysForOffsets(ctx context.Context, offsets []int) ([]DayWithTotals, error) {
	today, err := userday.Today(ctx)
	if err != nil {
		return nil, err
	}
	dates := make([]time.Time, len(offsets))
	for i, o := range offsets {
		dates[i] = today.AddDays(-o).Midnight()
	}
	byDate, err := existingDaysOn(ctx, dates)
	if err != nil {
		return nil, err
	}
	ids := make([]uint, len(dates))
	for i, t := range dates {
		key := t.Format(time.DateOnly)
		d, ok := byDate[key]
		if !ok {
			if d, err = findOrCreateDietDayForCalendarDate(ctx, t); err != nil {
				return nil, err
			}
			byDate[key] = d
		}
		ids[i] = d.ID
	}

	loaded, err := loadDietDaysWithPreloads(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[uint]*DietDay, len(loaded))
	for i := range loaded {
		byID[loaded[i].ID] = &loaded[i]
	}
	totals := calculateTotalsForDays(ctx, ids)

	out := make([]DayWithTotals, len(ids))
	for i, id := range ids {
		d, ok := byID[id]
		if !ok {
			return nil, gorm.ErrRecordNotFound
		}
		out[i] = DayWithTotals{Day: d, Totals: totals[id]}
	}
	return out, nil
}

// existingDaysOn maps each calendar date (YYYY-MM-DD in its own location) that already has a day row to it.
func existingDaysOn(ctx context.Context, dates []time.Time) (map[string]DietDay, error) {
	out := make(map[string]DietDay, len(dates))
	if len(dates) == 0 {
		return out, nil
	}
	conds := make([]string, len(dates))
	args := make([]any, 0, 2*len(dates))
	for i, t := range dates {
		start, end := calendarDayRange(t)
		conds[i] = "(date >= ? AND date < ?)"
		args = append(args, start, end)
	}
	var rows []DietDay
	if err := owned(ctx).Where(strings.Join(conds, " OR "), args...).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	loc := dates[0].Location()
	for _, d := range rows {
		key := d.Date.In(loc).Format(time.DateOnly)
		if _, dup := out[key]; !dup {
			out[key] = d
		}
	}
	return out, nil
}

func loadDietDaysWithPreloads(ctx context.Context, ids []uint) ([]DietDay, error) {
	var days []DietDay
	if len(ids) == 0 {
		return days, nil
	}
	if err := owned(ctx).
		Preload("PlannedMeals", func(db *gorm.DB) *gorm.DB {
			return database.Owned(ctx)(db).Where("logged = ?", false).Order("display_order ASC, id ASC")
		}).
		Scopes(preloadMeal(ctx, "PlannedMeals.Meal")).
		Preload("Plan", database.Owned(ctx)).
		Preload("Logs", database.Owned(ctx)).
		Scopes(preloadMeal(ctx, "Logs.Meal")).
		Where("id IN ?", ids).
		Find(&days).Error; err != nil {
		return nil, err
	}
	ptrs := make([]*DietDay, len(days))
	for i := range days {
		ptrs[i] = &days[i]
	}
	enrichDietDaysFoodVariants(ctx, ptrs)
	markEditedLogs(ctx, days)
	return days, nil
}

// markEditedLogs sets Edited on logs whose items differ from the planned meal they came from.
// Planned meals that are logged are not part of the day's PlannedMeals, so they are read here.
// Best effort: a failed read leaves the logs unmarked.
func markEditedLogs(ctx context.Context, days []DietDay) {
	var plannedIDs []uint
	for _, d := range days {
		for _, l := range d.Logs {
			if l.PlannedMealID != nil {
				plannedIDs = append(plannedIDs, *l.PlannedMealID)
			}
		}
	}
	if len(plannedIDs) == 0 {
		return
	}
	var planned []PlannedMeal
	if err := owned(ctx).Where("id IN ?", plannedIDs).Preload("Meal", database.Owned(ctx)).
		Preload("Meal.Items", database.Owned(ctx)).Find(&planned).Error; err != nil {
		return
	}
	byID := make(map[uint]*Meal, len(planned))
	for i := range planned {
		byID[planned[i].ID] = &planned[i].Meal
	}
	for di := range days {
		for li := range days[di].Logs {
			l := &days[di].Logs[li]
			if l.PlannedMealID == nil {
				continue
			}
			if plan := byID[*l.PlannedMealID]; plan != nil {
				l.Edited = mealItemsDiffer(plan.Items, l.Meal.Items)
			}
		}
	}
}

func mealItemsDiffer(a, b []MealItem) bool {
	if len(a) != len(b) {
		return true
	}
	key := func(items []MealItem) []string {
		out := make([]string, len(items))
		for i, it := range items {
			out[i] = fmt.Sprintf("%d:%.4f", it.FoodID, it.Amount)
		}
		sort.Strings(out)
		return out
	}
	ka, kb := key(a), key(b)
	for i := range ka {
		if ka[i] != kb[i] {
			return true
		}
	}
	return false
}

func enrichDietDaysFoodVariants(ctx context.Context, days []*DietDay) {
	var foods []*Food
	for _, d := range days {
		for i := range d.PlannedMeals {
			foods = append(foods, mealFoods(&d.PlannedMeals[i].Meal)...)
		}
		for i := range d.Logs {
			foods = append(foods, mealFoods(&d.Logs[i].Meal)...)
		}
	}
	enrichFoodsVariants(ctx, foods)
}

// calculateTotalsForDays sums the logged macros of each day. Best effort: on error every day's totals are zero.
func calculateTotalsForDays(ctx context.Context, dayIDs []uint) map[uint]MealDayTotals {
	out := make(map[uint]MealDayTotals, len(dayIDs))
	who, ok := database.CurrentIdentity(ctx)
	if !ok || len(dayIDs) == 0 {
		return out
	}
	var rows []struct {
		DayID uint
		MealDayTotals
	}
	if err := database.Optional(ctx, func() error {
		return database.From(ctx).Raw(`
        SELECT
            dl.day_id AS day_id,
            SUM(f.calories * mi.amount) AS calories,
            SUM(f.protein  * mi.amount) AS protein,
            SUM(f.fiber    * mi.amount) AS fiber,
            SUM(f.carbs    * mi.amount) AS carbs,
            SUM(COALESCE(f.fat, 0) * mi.amount) AS fat
        FROM day_logs dl
        JOIN meals m       ON dl.meal_id = m.id
        JOIN meal_items mi ON mi.meal_id = m.id
        JOIN foods f       ON f.id = mi.food_id
        WHERE dl.day_id IN ?
        AND dl.user_id = ?
        AND m.user_id = dl.user_id
        AND mi.user_id = dl.user_id
        AND dl.deleted_at IS NULL
        GROUP BY dl.day_id
    `, dayIDs, who.Owner()).Scan(&rows).Error
	}); err != nil {
		return out
	}
	for _, r := range rows {
		out[r.DayID] = r.MealDayTotals
	}
	return out
}
