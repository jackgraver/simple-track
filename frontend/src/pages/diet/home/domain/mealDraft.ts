import type { Meal, MealItem } from "~/api/diet/types";
import { amountStep } from "~/pages/diet/logmeal/domain/mealCard";

/** An item's amount as shown: grams / ml / count, not servings. */
export function displayQty(item: MealItem): number {
    return round2((item.food?.serving_amount || 1) * (Number(item.amount) || 0));
}

export function displayStep(item: MealItem): number {
    return amountStep(item);
}

export function withDisplayQty(item: MealItem, qty: number): MealItem {
    const serving = item.food?.serving_amount || 1;
    return { ...item, amount: Math.max(0, qty) / serving };
}

/** The meal as it would be saved: items at 0 dropped. */
export function draftMeal(meal: Meal, items: MealItem[]): Meal {
    return { ...meal, items: items.filter((i) => i.amount > 0) };
}

export function isChanged(meal: Meal, items: MealItem[]): boolean {
    if (meal.items.length !== items.length) return true;
    return meal.items.some((orig, i) => Math.abs((Number(orig.amount) || 0) - (Number(items[i]!.amount) || 0)) > 1e-9);
}

function round2(n: number): number {
    return Math.round(n * 100) / 100;
}
