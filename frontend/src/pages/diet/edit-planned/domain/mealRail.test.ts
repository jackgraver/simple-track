import { describe, expect, it } from "vitest";
import type { SavedMeal } from "~/api/diet/types";
import { EMPTY_SELECTION, matchesQuery, pick, pruneSelection, railMeals, railSections } from "./mealRail";

const order = [1, 2, 3, 4, 5];
const plain = { shift: false, toggle: false };
const toggle = { shift: false, toggle: true };
const shift = { shift: true, toggle: false };

describe("pick", () => {
    it("a click selects just that meal, and clicking it again clears", () => {
        const one = pick(EMPTY_SELECTION, 2, order, plain);
        expect(one).toEqual({ ids: [2], anchor: 2 });
        expect(pick(one, 2, order, plain)).toEqual(EMPTY_SELECTION);
        expect(pick({ ids: [1, 2], anchor: 2 }, 2, order, plain)).toEqual({ ids: [2], anchor: 2 });
    });

    it("ctrl/cmd adds in pick order and removes", () => {
        let s = pick(EMPTY_SELECTION, 4, order, toggle);
        s = pick(s, 1, order, toggle);
        expect(s.ids).toEqual([4, 1]);
        expect(pick(s, 4, order, toggle).ids).toEqual([1]);
    });

    it("shift takes the range from the anchor in list order, either direction", () => {
        const s = pick(EMPTY_SELECTION, 2, order, plain);
        expect(pick(s, 4, order, shift).ids).toEqual([2, 3, 4]);
        const back = pick(EMPTY_SELECTION, 4, order, plain);
        expect(pick(back, 2, order, shift).ids).toEqual([4, 3, 2]);
    });

    it("shift keeps earlier picks and doesn't duplicate", () => {
        const s = { ids: [5, 2], anchor: 2 };
        expect(pick(s, 4, order, shift).ids).toEqual([5, 2, 3, 4]);
    });

    it("shift with no anchor acts as a toggle", () => {
        expect(pick(EMPTY_SELECTION, 3, order, shift)).toEqual({ ids: [3], anchor: 3 });
    });
});

describe("pruneSelection", () => {
    it("drops meals that are gone", () => {
        expect(pruneSelection({ ids: [1, 9], anchor: 9 }, [1, 2])).toEqual({ ids: [1], anchor: null });
        const s = { ids: [1], anchor: 1 };
        expect(pruneSelection(s, [1, 2])).toBe(s);
    });
});

describe("matchesQuery", () => {
    it("needs every word, ignoring case, order and accents", () => {
        expect(matchesQuery("Chicken rice bowl", "bowl CHICK")).toBe(true);
        expect(matchesQuery("Crème brûlée", "creme")).toBe(true);
        expect(matchesQuery("Chicken rice bowl", "chicken salad")).toBe(false);
        expect(matchesQuery("Anything", "  ")).toBe(true);
    });
});

function meal(ID: number, name: string, kcal: number, planned_count = 0, last?: string): SavedMeal {
    return {
        ID,
        name,
        planned_count,
        last_planned_at: last ?? null,
        items: [
            {
                ID,
                saved_meal_id: ID,
                food_id: ID,
                amount: 1,
                food: { ID, name, serving_type: "g", serving_amount: 1, calories: kcal, protein: 0, fiber: 0, carbs: 0, fat: 0 },
            },
        ],
    };
}

describe("railMeals", () => {
    const meals = [
        meal(1, "Oats", 600, 10, "2026-12-01T08:00:00Z"),
        meal(2, "Bowl", 800, 30, "2026-11-01T08:00:00Z"),
        meal(3, "Shake", 160, 30, "2026-12-10T08:00:00Z"),
        meal(4, "Wrap", 500),
    ];
    const names = (l: SavedMeal[]) => l.map((m) => m.name);

    it("most planned: count, then recency, then name", () => {
        expect(names(railMeals(meals, "most", "", null))).toEqual(["Shake", "Bowl", "Oats", "Wrap"]);
    });

    it("recent: newest first, never planned last", () => {
        expect(names(railMeals(meals, "recent", "", null))).toEqual(["Shake", "Oats", "Bowl", "Wrap"]);
    });

    it("fits: closest kcal to what's left; no target falls back to most planned", () => {
        expect(names(railMeals(meals, "fits", "", 520))).toEqual(["Wrap", "Oats", "Bowl", "Shake"]);
        expect(names(railMeals(meals, "fits", "", null))).toEqual(["Shake", "Bowl", "Oats", "Wrap"]);
    });

    it("filters by the search and doesn't change the input", () => {
        expect(names(railMeals(meals, "most", "o", null))).toEqual(["Bowl", "Oats"]);
        expect(names(meals)).toEqual(["Oats", "Bowl", "Shake", "Wrap"]);
    });
});

describe("railSections", () => {
    const now = Date.parse("2026-12-12T12:00:00Z");
    const meals = [
        meal(1, "Oats", 600, 1, "2026-12-01T08:00:00Z"),
        meal(2, "Bowl", 800, 3, "2026-11-01T08:00:00Z"),
        meal(3, "Shake", 160, 2, "2026-12-10T08:00:00Z"),
        meal(4, "Wrap", 500),
        meal(5, "Apple", 90),
    ];
    const names = (s: { top: SavedMeal[]; others: SavedMeal[] }) => [s.top.map((m) => m.name), s.others.map((m) => m.name)];

    it("frequent: planned twice or more on top, the rest by name", () => {
        expect(names(railSections(meals, "most", "", null, now))).toEqual([["Bowl", "Shake"], ["Apple", "Oats", "Wrap"]]);
    });
    it("recent: the last two weeks on top", () => {
        expect(names(railSections(meals, "recent", "", null, now))).toEqual([["Shake", "Oats"], ["Apple", "Bowl", "Wrap"]]);
    });
    it("fits: the closest few on top; no target, none", () => {
        expect(railSections(meals, "fits", "", 550, now).top.map((m) => m.name)).toEqual(["Oats", "Wrap", "Bowl", "Shake", "Apple"]);
        expect(railSections(meals, "fits", "", null, now).top).toEqual([]);
    });
    it("a search is one list", () => {
        expect(names(railSections(meals, "most", "a", null, now))).toEqual([["Shake", "Oats", "Apple", "Wrap"], []]);
    });
});
