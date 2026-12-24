import { describe, expect, it } from "vitest";
import type { Meal, MealItem } from "~/api/diet/types";
import { displayQty, draftMeal, isChanged, withDisplayQty } from "./mealDraft";

const item = (amount: number, serving = 100, type = "g"): MealItem => ({
    ID: 1, meal_id: 1, food_id: 1, amount,
    food: { ID: 1, name: "Rice", serving_type: type, serving_amount: serving, calories: 130, protein: 3, carbs: 28, fat: 0, fiber: 0 },
});
const meal = (items: MealItem[]): Meal => ({ ID: 1, name: "Bowl", items });

describe("mealDraft", () => {
    it("shows and sets amounts in display units", () => {
        expect(displayQty(item(1.8))).toBe(180);
        expect(withDisplayQty(item(1), 250).amount).toBe(2.5);
        expect(withDisplayQty(item(1), -10).amount).toBe(0);
        expect(displayQty(item(2, 1, "egg"))).toBe(2);
    });
    it("knows when anything changed, and drops items set to 0", () => {
        const m = meal([item(1), item(2)]);
        expect(isChanged(m, m.items.map((i) => ({ ...i })))).toBe(false);
        const edited = [withDisplayQty(m.items[0]!, 150), withDisplayQty(m.items[1]!, 0)];
        expect(isChanged(m, edited)).toBe(true);
        expect(draftMeal(m, edited).items.map((i) => i.amount)).toEqual([1.5]);
    });
});
