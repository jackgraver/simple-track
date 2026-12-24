import { describe, expect, it } from "vitest";
import type { DietLogsTodayResponse } from "~/api/diet/types";
import { dietWeek } from "~/pages/diet/home/domain/dietDay";
import {
    buildPlanDay,
    calorieSplit,
    runningTotals,
    sameSequenceDays,
    formatWeekSummary,
    moveId,
    planStatus,
    savedMealMacros,
    statusText,
    weekRangeLabel,
    weekSummary,
} from "./planWeek";

const food = (calories: number, protein: number) => ({ calories, protein, carbs: 0, fat: 0, fiber: 0 });

function response(meals: { id: number; order: number; kcal: number; protein: number }[], target = 2500, logged = 0) {
    return {
        day: {
            plan: { calories: target, protein: 180 },
            plannedMeals: meals.map((m) => ({
                ID: m.id,
                display_order: m.order,
                meal: { name: `M${m.id}`, items: [{ amount: 1, food: food(m.kcal, m.protein) }] },
            })),
            loggedMeals: [],
        },
        totalCalories: logged,
    } as unknown as DietLogsTodayResponse;
}

// Friday 20 Nov 2026, noon.
const NOW = new Date(2026, 10, 20, 12);
const week = dietWeek(0, NOW);

describe("planStatus", () => {
    it("bands planned kcal against the target", () => {
        expect(planStatus(0, 2500, 0)).toBe("empty");
        expect(planStatus(2000, 2500, 2)).toBe("under");
        expect(planStatus(2250, 2500, 2)).toBe("on");
        expect(planStatus(2625, 2500, 2)).toBe("on");
        expect(planStatus(2700, 2500, 2)).toBe("over");
        expect(planStatus(500, 0, 1)).toBe("none");
    });
});

describe("buildPlanDay", () => {
    it("sorts meals by display order and sums them", () => {
        const fri = week[5]!;
        const d = buildPlanDay(fri, response([
            { id: 2, order: 1, kcal: 689, protein: 72 },
            { id: 1, order: 0, kcal: 321, protein: 20 },
        ]));
        expect(d.meals.map((m) => m.id)).toEqual([1, 2]);
        expect(d.planned.calories).toBe(1010);
        expect(d.planned.protein).toBe(92);
        expect(d.status).toBe("under");
        expect(d.fill).toBeCloseTo(40.4);
        expect(d.isPast).toBe(false);
        expect(statusText(d)).toBe("1,490 kcal to plan");
    });

    it("counts logged meals, which the plan list leaves out", () => {
        const data = response([{ id: 3, order: 0, kcal: 500, protein: 40 }]);
        data.day.loggedMeals = [
            { ID: 9, CreatedAt: "2026-11-20T13:00:00Z", meal: { name: "Lunch", items: [{ amount: 1, food: food(800, 60) }] } },
            { ID: 8, CreatedAt: "2026-11-20T08:00:00Z", meal: { name: "Breakfast", items: [{ amount: 1, food: food(900, 50) }] } },
        ] as unknown as DietLogsTodayResponse["day"]["loggedMeals"];
        const d = buildPlanDay(week[5]!, data);
        expect(d.logged.map((m) => m.name)).toEqual(["Breakfast", "Lunch"]);
        expect(d.meals.map((m) => m.id)).toEqual([3]);
        expect(d.planned.calories).toBe(2200);
        expect(d.status).toBe("under");
    });

    it("a fully logged day is not empty", () => {
        const data = response([]);
        data.day.loggedMeals = [
            { ID: 1, meal: { name: "Dinner", items: [{ amount: 1, food: food(2400, 180) }] } },
        ] as unknown as DietLogsTodayResponse["day"]["loggedMeals"];
        const d = buildPlanDay(week[5]!, data);
        expect(d.meals).toEqual([]);
        expect(d.status).toBe("on");
        expect(d.fill).toBe(96);
    });

    it("runningTotals counts on from a start", () => {
        expect(runningTotals(buildPlanDay(week[5]!, response([{ id: 1, order: 0, kcal: 100, protein: 10 }])).meals, { calories: 50, protein: 5, carbs: 0, fat: 0, fiber: 0 })[0]!.calories).toBe(150);
    });

    it("is copyable with planned meals, or logged ones that came from the plan, but not quick logs alone", () => {
        expect(buildPlanDay(week[5]!, response([{ id: 1, order: 0, kcal: 100, protein: 10 }])).copyable).toBe(true);
        const logged = (planned_meal_id: number | null) => {
            const data = response([]);
            data.day.loggedMeals = [
                { ID: 1, planned_meal_id, meal: { name: "Lunch", items: [{ amount: 1, food: food(500, 30) }] } },
            ] as unknown as DietLogsTodayResponse["day"]["loggedMeals"];
            return buildPlanDay(week[5]!, data).copyable;
        };
        expect(logged(7)).toBe(true);
        expect(logged(null)).toBe(false);
        expect(buildPlanDay(week[5]!, undefined).copyable).toBe(false);
    });

    it("treats missing data as an empty day", () => {
        const d = buildPlanDay(week[0]!, undefined);
        expect(d.status).toBe("empty");
        expect(d.isPast).toBe(true);
        expect(d.fill).toBe(0);
    });
});

describe("weekSummary", () => {
    it("only counts today and later", () => {
        const days = week.map((w, i) =>
            buildPlanDay(w, i === 6 ? response([{ id: 1, order: 0, kcal: 2400, protein: 150 }]) : response([])),
        );
        const s = weekSummary(days);
        expect(s).toEqual({ unplanned: 1, under: 0, onTarget: 1, upcoming: 2 });
        expect(formatWeekSummary(s)).toEqual({ text: "1 day with nothing planned", tone: "warn" });
    });

    it("is null for a past week and success when all on target", () => {
        expect(formatWeekSummary({ unplanned: 0, under: 0, onTarget: 0, upcoming: 0 })).toBeNull();
        expect(formatWeekSummary({ unplanned: 0, under: 0, onTarget: 3, upcoming: 3 })?.tone).toBe("success");
    });
});

describe("helpers", () => {
    it("moves ids within bounds", () => {
        expect(moveId([1, 2, 3], 0, 1)).toEqual([2, 1, 3]);
        expect(moveId([1, 2, 3], 0, -1)).toBeNull();
        expect(moveId([1, 2, 3], 2, 1)).toBeNull();
    });

    it("labels week ranges across months", () => {
        expect(weekRangeLabel(new Date(2026, 10, 15), new Date(2026, 10, 21))).toMatch(/15 – 21$/);
        expect(weekRangeLabel(new Date(2026, 10, 29), new Date(2026, 11, 5))).toMatch(/29 – .+ 5$/);
    });

    it("sums saved meal items", () => {
        const m = savedMealMacros({ items: [{ amount: 2, food: food(100, 10) }] } as never);
        expect(m.calories).toBe(200);
        expect(m.protein).toBe(20);
    });
});

describe("day view helpers", () => {
    const day = (i: number, ids: number[]) =>
        buildPlanDay(week[i]!, response(ids.map((id, order) => ({ id, order, kcal: 100 * id, protein: 10 }))));

    it("runningTotals adds up in order", () => {
        const totals = runningTotals(day(1, [3, 1, 2]).meals);
        expect(totals.map((t) => t.calories)).toEqual([300, 400, 600]);
        expect(totals.map((t) => t.protein)).toEqual([10, 20, 30]);
        expect(runningTotals([])).toEqual([]);
    });

    it("calorieSplit uses 4/4/9 kcal per gram", () => {
        expect(calorieSplit({ calories: 0, protein: 50, carbs: 100, fat: 20, fiber: 0 })).toEqual({ protein: 26, carbs: 51, fat: 23 });
        expect(calorieSplit({ calories: 0, protein: 0, carbs: 0, fat: 0, fiber: 0 })).toEqual({ protein: 0, carbs: 0, fat: 0 });
    });

    it("sameSequenceDays matches names in order, never itself or empty days", () => {
        const days = [day(0, [1, 2]), day(1, [1, 2]), day(2, [2, 1]), day(3, []), day(4, [1, 2])];
        expect(sameSequenceDays(days, days[0]!).map((d) => d.key)).toEqual([days[1]!.key, days[4]!.key]);
        expect(sameSequenceDays(days, days[3]!)).toEqual([]);
    });
});
