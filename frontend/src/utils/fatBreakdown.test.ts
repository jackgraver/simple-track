import { describe, expect, it } from "vitest";
import type { Food } from "~/api/diet/types";
import { exceedsTotalFat, fatPartValue, fatSplit } from "./fatBreakdown";

const food = (ID: number, fat: number, kinds: Partial<Food> = {}): Food => ({
    ID, name: `f${ID}`, serving_type: "g", serving_amount: 1, calories: 0, protein: 0, carbs: 0, fiber: 0, fat, ...kinds,
});

describe("fatSplit", () => {
    it("splits the total by kind, scaled by amount, with the rest unspecified", () => {
        const split = fatSplit([
            { food: food(1, 10, { saturated_fat: 6, trans_fat: 0 }), amount: 2 },
            { food: food(2, 20), amount: 0.5 },
        ]);
        expect(split?.map((p) => [p.key, p.grams, p.percent])).toEqual([
            ["saturated_fat", 12, 40],
            ["trans_fat", 0, 0],
            ["unspecified", 18, 60],
        ]);
    });
    it("has no unspecified part when the kinds cover the total", () => {
        expect(fatSplit([{ food: food(1, 0.3, { saturated_fat: 0.1, mono_fat: 0.2 }), amount: 1 }])).toHaveLength(2);
    });
    it("is null without fat or without any breakdown", () => {
        expect(fatSplit([])).toBeNull();
        expect(fatSplit([{ food: food(1, 11), amount: 1 }])).toBeNull();
        expect(fatSplit([{ food: food(1, 0, { trans_fat: 0 }), amount: 1 }])).toBeNull();
    });
});

it("fatPartValue shows grams to one decimal and a whole percent", () => {
    expect(fatPartValue({ key: "trans_fat", label: "Trans", grams: 1.94, percent: 14.4 })).toBe("1.9 g · 14%");
});

it("exceedsTotalFat compares with the total, ignoring floating-point error", () => {
    expect(exceedsTotalFat({ saturated_fat: 0.1, mono_fat: 0.2 }, 0.3)).toBe(false);
    expect(exceedsTotalFat({ saturated_fat: 7.5, mono_fat: 4 }, 11)).toBe(true);
});
