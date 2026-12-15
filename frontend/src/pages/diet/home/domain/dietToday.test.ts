import { describe, expect, it } from "vitest";
import type { DayLog, Meal, PlannedMeal } from "~/api/diet/types";
import { checklistRows, inVisitOrder, kcalAfter, leftOf, nextPlanned, plannedLeft, projection, projectionValue } from "./dietToday";

function meal(id: number, kcal = 100, opts: { quick?: boolean; clientId?: string } = {}): Meal {
    return {
        ID: id,
        name: `Meal ${id}`,
        client_id: opts.clientId ?? null,
        items: [
            {
                ID: id,
                meal_id: id,
                food_id: id,
                amount: 1,
                food: {
                    ID: id, name: "f", serving_type: "g", serving_amount: 1,
                    calories: kcal, protein: kcal / 10, carbs: 0, fat: 0, fiber: 0,
                    quick_entry: opts.quick,
                },
            },
        ],
    };
}

const planned = (id: number, mealId: number, order: number, kcal = 100): PlannedMeal => ({
    ID: id, day_id: 1, meal_id: mealId, meal: meal(mealId, kcal), display_order: order,
});

const log = (id: number, m: Meal, at: string, plannedMealId?: number): DayLog => ({
    ID: id, day_id: 1, meal_id: m.ID, meal: m, CreatedAt: `2026-12-13T${at}:00Z`, planned_meal_id: plannedMealId ?? null,
});

describe("checklistRows", () => {
    it("flags a logged planned meal whose items differ from the plan as edited", () => {
        const plan = [planned(1, 10, 0)];
        const same = checklistRows(plan, [log(1, meal(10), "08:00", 1)]);
        expect(same[0]).toMatchObject({ logged: true, edited: false });
        const changed = meal(10);
        changed.items[0]!.amount = 1.5;
        expect(checklistRows(plan, [log(1, changed, "08:00", 1)])[0]).toMatchObject({ edited: true });
    });

    it("lists planned meals to go in plan order, then everything logged in time order", () => {
        const rows = checklistRows(
            [planned(3, 30, 2), planned(2, 20, 1)],
            [
                log(12, meal(40, 300, { quick: true }), "11:05"),
                log(10, meal(10), "08:10", 1),
                log(11, meal(50), "10:30"),
            ],
        );
        expect(rows.map((r) => [r.key, r.kind, r.logged])).toEqual([
            ["p2", "planned", false],
            ["p3", "planned", false],
            ["p1", "planned", true],
            ["l11", "unplanned", true],
            ["l12", "quick", true],
        ]);
    });

    it("matches an older log to its planned meal by meal row", () => {
        const rows = checklistRows([planned(1, 10, 0)], [log(5, meal(10), "09:00")]);
        expect(rows).toHaveLength(1);
        expect(rows[0]).toMatchObject({ key: "p1", kind: "planned", logged: true });
    });

    it("keys a quick log by client_id so the saved row keeps its place", () => {
        const rows = checklistRows([], [log(-3, meal(-3, 100, { quick: true, clientId: "abc" }), "09:00")]);
        expect(rows[0]!.key).toBe("labc");
    });
});

describe("inVisitOrder", () => {
    it("keeps rows where the visit started them after a tick, and adds new ones at the end", () => {
        const start = checklistRows([planned(1, 10, 0), planned(2, 20, 1)], []);
        const order = start.map((r) => r.key);
        // Logging the first one would move it below the second; the visit order keeps it on top.
        const after = checklistRows([planned(2, 20, 1)], [log(9, meal(10), "12:00", 1), log(8, meal(70), "12:01")]);
        expect(after.map((r) => r.key)).toEqual(["p2", "p1", "l8"]);
        const rows = inVisitOrder(after, order);
        expect(rows.map((r) => r.key)).toEqual(["p1", "p2", "l8"]);
        expect(nextPlanned(rows)?.key).toBe("p2");
    });

    it("drops rows that are gone", () => {
        const rows = checklistRows([planned(2, 20, 1)], []);
        expect(inVisitOrder(rows, ["p1", "p2"]).map((r) => r.key)).toEqual(["p2"]);
    });
});

describe("nextPlanned and plannedLeft", () => {
    it("is null when everything planned is logged", () => {
        expect(nextPlanned(checklistRows([], [log(1, meal(1), "08:00", 4)]))).toBeNull();
    });
    it("skips skipped meals for next and the planned total, and lists them last", () => {
        const skipped = { ...planned(1, 10, 0, 500), skipped: true };
        const rows = checklistRows([skipped, planned(2, 20, 1, 250)], [log(9, meal(30, 900), "08:00", 3)]);
        expect(rows.map((r) => r.key)).toEqual(["p2", "p3", "p1"]);
        expect(nextPlanned(rows)?.key).toBe("p2");
        expect(plannedLeft(rows)).toMatchObject({ calories: 250 });
        expect(nextPlanned(checklistRows([skipped], []))).toBeNull();
    });
    it("moves a meal skipped during the visit to the bottom", () => {
        const order = checklistRows([planned(1, 10, 0), planned(2, 20, 1)], [log(9, meal(30), "08:00")]).map((r) => r.key);
        const rows = checklistRows([{ ...planned(1, 10, 0), skipped: true }, planned(2, 20, 1)], [log(9, meal(30), "08:00")]);
        expect(inVisitOrder(rows, order).map((r) => r.key)).toEqual(["p2", "l9", "p1"]);
    });
    it("sums only what is still planned", () => {
        const rows = checklistRows([planned(1, 10, 0, 500), planned(2, 20, 1, 250)], [log(9, meal(30, 900), "08:00", 3)]);
        expect(plannedLeft(rows)).toMatchObject({ calories: 750, protein: 75 });
    });
});

describe("projection", () => {
    it("splits the bar into eaten and planned against the target", () => {
        const p = projection(500, 1000, 2000);
        expect([p.eatenWidth, p.plannedWidth, p.over, p.projectedOver]).toEqual([25, 50, false, false]);
        expect(projectionValue(p, "kcal")).toBe("500 → 1,500 / 2,000 kcal");
    });
    it("fills to the end when the plan goes over, and flags it", () => {
        const p = projection(91, 99, 180);
        expect(p.projectedOver).toBe(true);
        expect(p.over).toBe(false);
        expect(Math.round(p.eatenWidth + p.plannedWidth)).toBe(100);
        expect(projectionValue(p)).toBe("91 → 190 / 180");
    });
    it("keeps the eaten fill where it is when planned meals go away", () => {
        expect(projection(1500, 900, 2000).eatenWidth).toBe(75);
        expect(projection(1500, 0, 2000).eatenWidth).toBe(75);
    });
    it("scales to eaten once eaten itself is over", () => {
        const p = projection(2500, 300, 2000);
        expect([p.eatenWidth, p.plannedWidth, p.over]).toEqual([100, 0, true]);
    });
    it("stays on target within the tolerance", () => {
        expect(projection(100, 104, 200).projectedOver).toBe(false);
    });
    it("shows eaten / target with nothing planned, and works without a target", () => {
        expect(projectionValue(projection(40, 0, 100), "g")).toBe("40 / 100 g");
        const none = projection(40, 60, 0);
        expect([none.noTarget, none.eatenWidth, none.plannedWidth]).toEqual([true, 40, 60]);
        expect(projectionValue(none)).toBe("40 → 100");
    });
});

describe("kcalAfter", () => {
    it("says what logging a meal would leave, or how far over", () => {
        expect(kcalAfter(1000, 2300, meal(1, 290))).toBe("→ 1,010");
        expect(kcalAfter(2200, 2300, meal(1, 220))).toBe("→ 120 over");
        expect(kcalAfter(100, 0, meal(1))).toBeNull();
    });
});

describe("leftOf", () => {
    it("is what's left under the target", () => {
        expect(leftOf(projection(91, 99, 180))).toEqual({ value: 89, word: "left" });
    });
    it("is how far over once eaten passes the target", () => {
        expect(leftOf(projection(200, 0, 180))).toEqual({ value: 20, word: "over" });
    });
    it("rounds a sliver over to 0 left, not 0 over", () => {
        expect(leftOf(projection(35.2, 0, 35)).word).toBe("left");
    });
    it("is what's eaten without a target", () => {
        expect(leftOf(projection(40, 10, 0))).toEqual({ value: 40, word: "eaten" });
    });
});
