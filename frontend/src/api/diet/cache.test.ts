import { describe, expect, it } from "vitest";

import type { DayLog, Food, Meal, PlannedMeal, SavedMeal } from "~/api/diet/types";
import type { DietLogsTodayResponse } from "./types";
import {
    applyAddPlanned,
    applyCopyPlanned,
    applyDeletePlanned,
    applyLogPlanned,
    applyQuickLog,
    applyReorder,
    applyRestorePlanned,
    applySkipPlanned,
    applyUnlog,
    isTempId,
    plannedRef,
    replacesMeal,
    resolveLoggedMealId,
    revertAddPlanned,
    revertCopyPlanned,
    revertDeletePlanned,
    revertLogPlanned,
    revertQuickLog,
    revertReorder,
    revertRestorePlanned,
    revertSkipPlanned,
    revertUnlog,
} from "./cache";

const base = { created_at: "", updated_at: "" };
const food = (ID: number, calories: number, protein = 0): Food => ({
    ...base, ID, name: "f" + ID, serving_type: "g", serving_amount: 1, calories, protein, fiber: 0, carbs: 0, fat: 0,
});
const meal = (ID: number, f: Food, amount = 1): Meal => ({
    ...base, ID, name: "m" + ID, items: [{ ...base, ID: ID * 10, meal_id: ID, food_id: f.ID, food: f, amount }],
});
const planned = (ID: number, m: Meal, order: number): PlannedMeal => ({
    ...base, ID, day_id: 1, meal_id: m.ID, meal: m, display_order: order,
});
const logged = (ID: number, m: Meal): DayLog => ({ ...base, ID, day_id: 1, meal_id: m.ID, meal: m });

function day(): DietLogsTodayResponse {
    const m1 = meal(11, food(1, 200, 10));
    const m2 = meal(12, food(2, 300, 20), 2); // 600 kcal, 40 g
    const l = logged(5, m1);
    return {
        day: {
            ...base, ID: 1, date: "2026-11-22",
            plan: { ...base, ID: 1, name: "p", calories: 2000, protein: 150, fiber: 30, carbs: 200, fat: 60 },
            plannedMeals: [planned(101, m1, 1), planned(102, m2, 2)],
            loggedMeals: [l],
        },
        totalCalories: 200, totalProtein: 10, totalFiber: 0, totalCarbs: 0, totalFat: 0,
    };
}

describe("restore planned (undo a delete)", () => {
    const withoutBoth = () => applyDeletePlanned(applyDeletePlanned(day(), 101), 102);

    it("puts the same rows back once, with their place", () => {
        const rows = day().day.plannedMeals;
        const next = applyRestorePlanned(withoutBoth(), rows);
        expect(next.day.plannedMeals).toEqual(rows);
        expect(applyRestorePlanned(next, rows)).toBe(next);
    });

    it("a failed undo takes back only the rows it restored", () => {
        const row = day().day.plannedMeals[1]!;
        const next = applyRestorePlanned(applyDeletePlanned(day(), 102), [row]);
        expect(revertRestorePlanned(next, [row]).day.plannedMeals.map((p) => p.ID)).toEqual([101]);
    });
});

describe("log planned", () => {
    it("adds a logged row and the meal's macros, and is idempotent", () => {
        const next = applyLogPlanned(day(), 12);
        expect(next.day.loggedMeals.map((l) => l.meal_id)).toEqual([11, 12]);
        expect(isTempId(next.day.loggedMeals[1].ID)).toBe(true);
        expect(next.day.loggedMeals[1].planned_meal_id).toBe(day().day.plannedMeals.find((p) => p.meal_id === 12)?.ID);
        expect(next.totalCalories).toBe(800);
        expect(next.totalProtein).toBe(50);
        expect(applyLogPlanned(next, 12)).toBe(next);
    });
    it("ignores a meal that is not planned", () => {
        const d = day();
        expect(applyLogPlanned(d, 999)).toBe(d);
    });
    it("moves the meal out of the planned list at once", () => {
        const next = applyLogPlanned(day(), 12);
        expect(next.day.plannedMeals.map((p) => p.meal_id)).toEqual([11]);
    });
    it("revert removes only the temp row and its macros, and re-plans the meal", () => {
        const next = applyLogPlanned(day(), 12);
        expect(revertLogPlanned(next, 12, day())).toEqual(day());
        // Without a snapshot (or already re-planned) the planned list is left alone.
        expect(revertLogPlanned(next, 12).day.plannedMeals.map((p) => p.meal_id)).toEqual([11]);
        const back = revertLogPlanned(next, 12, day());
        expect(revertLogPlanned(back, 12, day())).toEqual(back);
    });
});

describe("unlog", () => {
    it("removes the row and subtracts, never below zero", () => {
        const d = day();
        const next = applyUnlog(d, 11);
        expect(next.day.loggedMeals).toEqual([]);
        expect(next.totalCalories).toBe(0);
        expect(applyUnlog({ ...d, totalCalories: 50 }, 11).totalCalories).toBe(0);
        expect(applyUnlog(next, 11)).toBe(next);
    });
    it("revert reinserts at the original index on top of another patch", () => {
        const d = applyLogPlanned(day(), 12); // sibling: logged 12 after 11
        const afterUnlog = applyUnlog(d, 11);
        const back = revertUnlog(afterUnlog, 11, d);
        expect(back.day.loggedMeals.map((l) => l.meal_id).sort()).toEqual([11, 12]);
        expect(back.totalCalories).toBe(800);
        expect(revertUnlog(back, 11, d)).toBe(back);
    });
    it("puts a logged planned meal back to planned at once, and revert takes it out again", () => {
        const d = day();
        const fromPlan = { ...d, day: { ...d.day, plannedMeals: [], loggedMeals: [{ ...d.day.loggedMeals[0]!, planned_meal_id: 101 }] } };
        const next = applyUnlog(fromPlan, 11);
        expect(next.day.plannedMeals.map((p) => [p.ID, p.meal_id])).toEqual([[101, 11]]);
        expect(revertUnlog(next, 11, fromPlan).day.plannedMeals).toEqual([]);
    });
});

describe("quick log", () => {
    const entry = { client_id: "c1", name: "Burger", calories: 700, protein: 30, carbs: 50, fat: 40, fiber: 2 };
    it("appends a quick-entry meal with exact totals, idempotent by client_id", () => {
        const next = applyQuickLog(day(), entry);
        const row = next.day.loggedMeals[1];
        expect(row.meal.client_id).toBe("c1");
        expect(row.meal.items[0].food?.quick_entry).toBe(true);
        expect(next.totalCalories).toBe(900);
        expect(next.totalFiber).toBe(2);
        expect(applyQuickLog(next, entry)).toBe(next);
    });
    it("revert removes by client_id", () => {
        expect(revertQuickLog(applyQuickLog(day(), entry), entry, day())).toEqual(day());
    });
    it("replace swaps the edited row in place and revert restores it", () => {
        const e = { ...entry, replace_meal_id: 11 };
        const d = day();
        const next = applyQuickLog(d, e);
        expect(next.day.loggedMeals).toHaveLength(1);
        expect(next.day.loggedMeals[0].meal.client_id).toBe("c1");
        expect(next.totalCalories).toBe(700);
        expect(revertQuickLog(next, e, d)).toEqual(d);
    });

    const edit = (d: DietLogsTodayResponse, client_id: string) => {
        const e = { ...entry, client_id, ...replacesMeal(d.day.loggedMeals[d.day.loggedMeals.length - 1]!.meal) };
        return { e, next: applyQuickLog(d, e) };
    };
    const clientIds = (d: DietLogsTodayResponse) => d.day.loggedMeals.map((l) => l.meal.client_id);

    it("an edit of a row still saving names every quick log it stands for", () => {
        const b = edit(day(), "b");
        const c = edit(b.next, "c");
        const d = edit(c.next, "d");
        expect(d.e).toMatchObject({ replace_meal_id: 11, replace_client_ids: ["b", "c"] });
        expect(clientIds(d.next)).toEqual(["d"]);
        expect(d.next.totalCalories).toBe(700);
        expect(revertQuickLog(d.next, d.e, c.next)).toEqual(c.next);
    });
    it("replaces the edited row by client_id once it has its real id", () => {
        const saving = applyQuickLog(day(), entry);
        const e = { ...entry, client_id: "b", ...replacesMeal(saving.day.loggedMeals[1]!.meal) };
        const saved = applyQuickLog(day(), entry);
        saved.day.loggedMeals[1] = logged(6, { ...meal(77, food(9, 700)), client_id: "c1" });
        expect(clientIds(applyQuickLog(saved, e))).toEqual([undefined, "b"]);
    });
    it("a failed edit that was edited again doesn't bring back the original beside the newer edit", () => {
        const b = edit(day(), "b");
        const c = edit(b.next, "c");
        expect(revertQuickLog(c.next, b.e, day())).toEqual(c.next);
    });
});

describe("planned meals", () => {
    const saved: SavedMeal = {
        ...base, ID: 7, name: "Oats",
        items: [{ ...base, ID: 1, saved_meal_id: 7, food_id: 3, food: food(3, 100), amount: 2 }],
    };
    it("add appends with the next display order and client_id; revert removes it", () => {
        const next = applyAddPlanned(day(), saved, "c9");
        const row = next.day.plannedMeals[2];
        expect(row.client_id).toBe("c9");
        expect(row.display_order).toBe(3);
        expect(row.meal.items[0].amount).toBe(2);
        expect(next.totalCalories).toBe(200); // planned does not touch logged totals
        expect(applyAddPlanned(next, saved, "c9")).toBe(next);
        expect(revertAddPlanned(next, "c9")).toEqual(day());
    });
    it("delete removes by id; revert puts the snapshot row back", () => {
        const d = day();
        const next = applyDeletePlanned(d, 101);
        expect(next.day.plannedMeals.map((p) => p.ID)).toEqual([102]);
        const back = revertDeletePlanned(next, 101, d);
        expect(back.day.plannedMeals.map((p) => p.ID).sort()).toEqual([101, 102]);
        expect(revertDeletePlanned(back, 101, d)).toBe(back);
    });
    it("skip flags one planned meal; revert restores its flag", () => {
        const d = day();
        const next = applySkipPlanned(d, 101, true);
        expect(next.day.plannedMeals.map((p) => [p.ID, !!p.skipped])).toEqual([[101, true], [102, false]]);
        expect(revertSkipPlanned(next, 101, d).day.plannedMeals.every((p) => !p.skipped)).toBe(true);
        expect(applySkipPlanned(d, 999, true)).toBe(d);
    });
    it("reorder rewrites display_order and revert restores it", () => {
        const d = day();
        const next = applyReorder(d, [102, 101]);
        const order = (r: DietLogsTodayResponse) =>
            [...r.day.plannedMeals].sort((a, b) => a.display_order! - b.display_order!).map((p) => p.ID);
        expect(order(next)).toEqual([102, 101]);
        expect(order(revertReorder(next, d))).toEqual([101, 102]);
    });
    it("copy appends fresh copies after the day's meals, once; revert takes them all back", () => {
        const src = day().day.plannedMeals;
        const next = applyCopyPlanned(day(), src, "k1");
        const copies = next.day.plannedMeals.slice(2);
        expect(copies.map((p) => [p.client_id, p.display_order, p.meal.name])).toEqual([
            ["k1#0", 3, "m11"],
            ["k1#1", 4, "m12"],
        ]);
        expect(copies.every((p) => isTempId(p.ID) && isTempId(p.meal.ID) && p.meal.items.every((it) => it.meal_id === p.meal.ID))).toBe(true);
        expect(applyCopyPlanned(next, src, "k1")).toBe(next);
        expect(revertCopyPlanned(next, "k1")).toEqual(day());
    });
    it("reorder keeps rows it does not name after the named ones", () => {
        const next = applyReorder(day(), [102]);
        const sorted = [...next.day.plannedMeals].sort((a, b) => a.display_order! - b.display_order!);
        expect(sorted.map((p) => p.ID)).toEqual([102, 101]);
    });
});

describe("resolveLoggedMealId", () => {
    it("keeps a real id, maps a temp quick log to the saved meal by client_id, null when never saved", () => {
        expect(resolveLoggedMealId(11, undefined, [])).toBe(11);
        const saved = day();
        const quick = { ...meal(77, food(3, 100)), client_id: "q1" };
        saved.day.loggedMeals = [...(saved.day.loggedMeals ?? []), logged(9, quick)];
        expect(resolveLoggedMealId(-3, "q1", [undefined, saved])).toBe(77);
        expect(resolveLoggedMealId(-3, "q2", [saved])).toBeNull();
        expect(resolveLoggedMealId(-3, null, [saved])).toBeNull();
    });
});

describe('plannedRef', () => {
    it('names a saved row by id, one still saving by client_id, and a copy still saving not at all', () => {
        expect(plannedRef({ ID: 7, client_id: 'c1' })).toEqual({ id: 7 });
        expect(plannedRef({ ID: -1, client_id: 'c1' })).toEqual({ client_id: 'c1' });
        expect(plannedRef({ ID: -1, client_id: 'c1#0' })).toBeNull();
    });
});
