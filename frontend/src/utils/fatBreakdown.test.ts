import { describe, expect, it } from "vitest";
import type { Food, Meal } from "~/api/diet/types";
import { exceedsTotalFat, fatLine, fatTotals } from "./fatBreakdown";

const food = (ID: number, fat: number, kinds: Partial<Food> = {}): Food => ({
    ID, name: `f${ID}`, serving_type: "g", serving_amount: 1, calories: 0, protein: 0, carbs: 0, fiber: 0, fat, ...kinds,
});
const meal = (...items: [Food, number][]): Meal => ({
    ID: 1, name: "m", items: items.map(([f, amount], i) => ({ ID: i, meal_id: 1, food_id: f.ID, food: f, amount })),
});

describe("fatTotals", () => {
    it("sums by amount across meals", () => {
        const butter = food(1, 11, { saturated_fat: 7 });
        const t = fatTotals([meal([butter, 2]), meal([food(2, 5, { saturated_fat: 1 }), 0.5])]);
        expect(t).toEqual({ kinds: [{ key: "saturated_fat", label: "Saturated", grams: 14.5, partial: false }], foodsMissingData: 0 });
    });
    it("marks a kind partial when a food with fat has no value, counting each food once", () => {
        const unknown = food(2, 5);
        const t = fatTotals([meal([food(1, 11, { saturated_fat: 7, trans_fat: 0 }), 1], [unknown, 1]), meal([unknown, 1])]);
        expect(t.kinds.map((k) => [k.key, k.grams, k.partial])).toEqual([["saturated_fat", 7, true], ["trans_fat", 0, true]]);
        expect(t.foodsMissingData).toBe(1);
    });
    it("doesn't need a value from a food without fat", () => {
        expect(fatTotals([meal([food(1, 11, { mono_fat: 3 }), 1], [food(2, 0), 1])]).foodsMissingData).toBe(0);
    });
    it("lists nothing when no food has a breakdown", () => {
        expect(fatTotals([meal([food(1, 11), 1])])).toEqual({ kinds: [], foodsMissingData: 0 });
    });
});

it("fatLine shows known kinds, zero included", () => {
    expect(fatLine({ saturated_fat: 7.25, trans_fat: 0, mono_fat: null })).toBe("Sat 7.3 g · Trans 0 g");
    expect(fatLine({})).toBe("");
});

it("exceedsTotalFat allows for label rounding", () => {
    expect(exceedsTotalFat({ saturated_fat: 7.5, mono_fat: 4 }, 11)).toBe(false);
    expect(exceedsTotalFat({ saturated_fat: 8, mono_fat: 6 }, 11)).toBe(true);
});
