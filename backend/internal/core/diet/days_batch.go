package diet

import (
	"context"
	"strings"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// MaxDaysPerRequest caps how many days DaysForOffsets loads in one call.
const MaxDaysPerRequest = 31

// DaysForOffsets returns the day for each offset (0 = today, 1 = yesterday), in the given order,
// creating days that don't exist yet, as GET /diet/logs/today does for one. The days, their meals
// and their totals load in a fixed number of queries however many days are asked for.
func DaysForOffsets(ctx context.Context, offsets []int) ([]DayWithTotals, error) {
	dates := make([]time.Time, len(offsets))
	for i, o := range offsets {
		dates[i] = clock.ZerodTime(o)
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
	return days, nil
}

// enrichDietDaysFoodVariants does what EnrichFoodVariants does for every food on the days, with one
// sibling query for all of them.
func enrichDietDaysFoodVariants(ctx context.Context, days []*DietDay) {
	var foods []*Food
	addMeal := func(m *Meal) {
		if m.ID == 0 {
			return
		}
		for i := range m.Items {
			if m.Items[i].Food.ID != 0 {
				foods = append(foods, &m.Items[i].Food)
			}
		}
	}
	for _, d := range days {
		if d == nil {
			continue
		}
		for i := range d.PlannedMeals {
			addMeal(&d.PlannedMeals[i].Meal)
		}
		for i := range d.Logs {
			addMeal(&d.Logs[i].Meal)
		}
	}

	groupSet := map[uint]struct{}{}
	for _, f := range foods {
		NormalizeQuickLogFoodNameForResponse(f)
		if f.VariantGroupID != nil {
			groupSet[*f.VariantGroupID] = struct{}{}
		}
	}
	if len(groupSet) == 0 {
		return
	}
	groups := make([]uint, 0, len(groupSet))
	for g := range groupSet {
		groups = append(groups, g)
	}
	var members []Food
	// Best effort, as in EnrichFoodVariants: a failed lookup leaves the foods without variants.
	if err := database.Optional(ctx, func() error {
		return database.From(ctx).Where("variant_group_id IN ?", groups).Order("name ASC, id ASC").Find(&members).Error
	}); err != nil {
		return
	}
	byGroup := map[uint][]Food{}
	for _, m := range members {
		NormalizeQuickLogFoodNameForResponse(&m)
		byGroup[*m.VariantGroupID] = append(byGroup[*m.VariantGroupID], m)
	}
	for _, f := range foods {
		if f.VariantGroupID == nil {
			continue
		}
		sibs := []Food{}
		for _, m := range byGroup[*f.VariantGroupID] {
			if m.ID != f.ID {
				sibs = append(sibs, m)
			}
		}
		f.Variants = sibs
	}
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
    `, dayIDs, who.UserID).Scan(&rows).Error
	}); err != nil {
		return out
	}
	for _, r := range rows {
		out[r.DayID] = r.MealDayTotals
	}
	return out
}
