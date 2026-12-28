package diet

import (
	"context"
	"time"

	"be-simpletracker/internal/userday"
)

// SavedMealUsageWindow is how far back PlannedCount looks, by the planned day's date.
const SavedMealUsageWindow = 90 * 24 * time.Hour

type savedMealUse struct {
	Count int
	Last  *time.Time
}

// savedMealUsage is, per saved meal, how many planned meals came from it on days in the usage
// window, and when one was last created. The newest row is found by id (ids grow with time), so
// no aggregate has to scan back into a time.
func savedMealUsage(ctx context.Context, savedMealIDs []uint) (map[uint]savedMealUse, error) {
	out := make(map[uint]savedMealUse, len(savedMealIDs))
	if len(savedMealIDs) == 0 {
		return out, nil
	}
	join := "JOIN days ON days.id = planned_meals.day_id AND days.user_id = planned_meals.user_id AND days.deleted_at IS NULL"

	today, err := userday.Midnight(ctx, 0)
	if err != nil {
		return nil, err
	}
	var counts []struct {
		SavedMealID uint
		N           int
	}
	if err := owned(ctx).Model(&PlannedMeal{}).Joins(join).
		Where("planned_meals.saved_meal_id IN ?", savedMealIDs).
		Where("days.date >= ?", today.Add(-SavedMealUsageWindow)).
		Select("planned_meals.saved_meal_id, COUNT(*) AS n").
		Group("planned_meals.saved_meal_id").
		Scan(&counts).Error; err != nil {
		return nil, err
	}

	var newest []uint
	if err := owned(ctx).Model(&PlannedMeal{}).Joins(join).
		Where("planned_meals.saved_meal_id IN ?", savedMealIDs).
		Group("planned_meals.saved_meal_id").
		Pluck("MAX(planned_meals.id)", &newest).Error; err != nil {
		return nil, err
	}
	var rows []PlannedMeal
	if len(newest) > 0 {
		if err := owned(ctx).Where("id IN ?", newest).Find(&rows).Error; err != nil {
			return nil, err
		}
	}

	for _, c := range counts {
		out[c.SavedMealID] = savedMealUse{Count: c.N}
	}
	for _, r := range rows {
		if r.SavedMealID == nil {
			continue
		}
		u := out[*r.SavedMealID]
		at := r.CreatedAt
		u.Last = &at
		out[*r.SavedMealID] = u
	}
	return out, nil
}
