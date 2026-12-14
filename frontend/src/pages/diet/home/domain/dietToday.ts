import type { DayLog, DietLogsTodayResponse, Meal, PlannedMeal } from "~/api/diet/types";
import { mealHasQuickEntryFood } from "~/utils/dietMealQuickLog";
import { formatInt, isMeaningfullyOver, type MacroKey, type Macros, mealMacros } from "./dietDay";

export type ChecklistRow =
    | { key: string; kind: "planned"; logged: false; meal: Meal; planned: PlannedMeal }
    | { key: string; kind: "planned"; logged: true; meal: Meal; log: DayLog; plannedMealId: number }
    | { key: string; kind: "unplanned" | "quick"; logged: true; meal: Meal; log: DayLog };

const plannedKey = (plannedMealId: number) => `p${plannedMealId}`;

// A quick log keeps its client_id from the optimistic row to the saved one, while its ID changes.
const logKey = (l: DayLog) => `l${l.meal?.client_id ?? l.ID}`;

const byPlanOrder = (a: PlannedMeal, b: PlannedMeal) => (a.display_order ?? 0) - (b.display_order ?? 0) || a.ID - b.ID;

const loggedAt = (l: DayLog) => (l.CreatedAt ? Date.parse(l.CreatedAt) : Number.POSITIVE_INFINITY);

/**
 * Every meal of the day as one list: planned meals not logged yet (in plan order), then everything
 * logged (in the order it was logged). A day log points at its planned meal through
 * `planned_meal_id`; older logs only match by meal row, and the server still lists those as planned.
 */
export function checklistRows(planned: PlannedMeal[], logged: DayLog[]): ChecklistRow[] {
    const plannedByMeal = new Map(planned.map((p) => [p.meal_id, p]));
    const loggedRows: ChecklistRow[] = [];
    const takenPlanned = new Set<number>();
    for (const l of [...logged].sort((a, b) => loggedAt(a) - loggedAt(b) || a.ID - b.ID)) {
        const plannedMealId = l.planned_meal_id ?? plannedByMeal.get(l.meal_id)?.ID;
        if (plannedMealId != null) {
            takenPlanned.add(plannedMealId);
            loggedRows.push({ key: plannedKey(plannedMealId), kind: "planned", logged: true, meal: l.meal, log: l, plannedMealId });
        } else {
            const kind = mealHasQuickEntryFood(l.meal) ? "quick" : "unplanned";
            loggedRows.push({ key: logKey(l), kind, logged: true, meal: l.meal, log: l });
        }
    }
    const todo: ChecklistRow[] = [...planned]
        .filter((p) => !takenPlanned.has(p.ID))
        .sort(byPlanOrder)
        .map((p) => ({ key: plannedKey(p.ID), kind: "planned", logged: false, meal: p.meal, planned: p }));
    return [...todo, ...loggedRows];
}

/**
 * Rows in the order the visit started with, so ticking a meal doesn't move it. Rows that appeared
 * since (a quick log, a meal logged elsewhere) go at the end; rows that are gone drop out.
 */
export function inVisitOrder(rows: ChecklistRow[], order: string[]): ChecklistRow[] {
    const at = new Map(order.map((k, i) => [k, i]));
    const known = rows.filter((r) => at.has(r.key)).sort((a, b) => at.get(a.key)! - at.get(b.key)!);
    return [...known, ...rows.filter((r) => !at.has(r.key))];
}

export function nextPlanned(rows: ChecklistRow[]): Extract<ChecklistRow, { logged: false }> | null {
    for (const r of rows) if (!r.logged) return r;
    return null;
}

export function plannedLeft(rows: ChecklistRow[]): Macros {
    const sum: Macros = { calories: 0, protein: 0, carbs: 0, fat: 0, fiber: 0 };
    for (const r of rows) {
        if (r.logged) continue;
        const m = mealMacros(r.meal);
        for (const k of Object.keys(sum) as MacroKey[]) sum[k] += m[k];
    }
    return sum;
}

export function eatenTotals(data: DietLogsTodayResponse | undefined): Macros {
    return {
        calories: data?.totalCalories ?? 0,
        protein: data?.totalProtein ?? 0,
        carbs: data?.totalCarbs ?? 0,
        fat: data?.totalFat ?? 0,
        fiber: data?.totalFiber ?? 0,
    };
}

export type Projection = {
    eaten: number;
    planned: number;
    target: number;
    /** Bar segments in %, together at most 100. */
    eatenWidth: number;
    plannedWidth: number;
    /** Eaten alone is meaningfully over the target. */
    over: boolean;
    /** Eaten plus what is still planned would be meaningfully over the target. */
    projectedOver: boolean;
    noTarget: boolean;
};

export function projection(eaten: number, planned: number, target: number): Projection {
    const e = Math.max(0, eaten || 0);
    const p = Math.max(0, planned || 0);
    const t = Math.max(0, target || 0);
    // Without a target the bar is scaled to the day's own total, so it still shows the split.
    const scale = t > 0 ? Math.max(t, e + p) : e + p;
    const width = (n: number) => (scale > 0 ? (n / scale) * 100 : 0);
    const eatenWidth = Math.min(100, width(e));
    return {
        eaten: e,
        planned: p,
        target: t,
        eatenWidth,
        plannedWidth: Math.min(100 - eatenWidth, width(p)),
        over: isMeaningfullyOver(e, t),
        projectedOver: isMeaningfullyOver(e + p, t),
        noTarget: t === 0,
    };
}

/** "91 → 190 / 180", or "91 / 180" with nothing planned. */
export function projectionValue(p: Projection, unit = ""): string {
    const u = unit ? ` ${unit}` : "";
    const target = p.noTarget ? "" : ` / ${formatInt(p.target)}`;
    if (p.planned <= 0) return `${formatInt(p.eaten)}${target}${u}`;
    return `${formatInt(p.eaten)} → ${formatInt(p.eaten + p.planned)}${target}${u}`;
}

/** What logging this meal would leave of the kcal target: "→ 1,010", "→ 120 over". Null without a target. */
export function kcalAfter(eatenKcal: number, targetKcal: number, meal: Meal): string | null {
    if (!(targetKcal > 0)) return null;
    const left = targetKcal - eatenKcal - mealMacros(meal).calories;
    return left >= 0 ? `→ ${formatInt(left)}` : `→ ${formatInt(-left)} over`;
}

/** What's left of a target, or how far over it; with no target, what's been eaten. */
export function leftOf(p: Projection): { value: number; word: "left" | "over" | "eaten" } {
    if (p.noTarget) return { value: p.eaten, word: "eaten" };
    if (Math.round(p.eaten - p.target) > 0) return { value: p.eaten - p.target, word: "over" };
    return { value: p.target - p.eaten, word: "left" };
}
