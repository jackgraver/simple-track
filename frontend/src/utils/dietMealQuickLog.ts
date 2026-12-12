import type { Meal } from "~/api/diet/types";

export function mealHasQuickEntryFood(meal: Meal): boolean {
    return meal.items.some((i) => i.food?.quick_entry === true);
}
