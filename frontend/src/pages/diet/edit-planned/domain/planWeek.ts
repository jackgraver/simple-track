import { plannedRef } from "~/api/diet/cache";
import type { DayLog, DietLogsTodayResponse, Meal, PlannedMeal, PlannedRef, SavedMeal } from "~/api/diet/types";
import { formatInt, mealMacros, type DietWeekDay, type Macros } from "~/pages/diet/home/domain/dietDay";
import { formatYmd, parseYmd, type Ymd } from "~/utils/day";

/**
 * How a day's plan sits against its kcal target.
 * - empty: nothing planned
 * - under: planned below ON_TARGET_LOW of the target
 * - on: within the band
 * - over: above ON_TARGET_HIGH
 * - none: meals planned but the day has no kcal target
 */
export type PlanStatus = "empty" | "under" | "on" | "over" | "none";

/** Within 90–105% of the kcal target reads as planned. */
export const ON_TARGET_LOW = 0.9;
export const ON_TARGET_HIGH = 1.05;

export type PlanMealRow = {
    id: number;
    name: string;
    macros: Macros;
    meal: Meal;
};

/** `ref` is null while the server has no name for the row yet. */
export type PlannedRow = PlanMealRow & { ref: PlannedRef | null };

/** The gym routine(s) on a day: scheduled, or what was logged on a past day. Empty names: rest day. */
export type DayWorkout = { names: string; trained: boolean };

export type PlanDay = DietWeekDay & {
    isPast: boolean;
    /** Still to eat: the editable plan. */
    meals: PlannedRow[];
    /** Already logged, planned or not. Read-only here. */
    logged: PlanMealRow[];
    /** Logged and still-planned meals together. */
    planned: Macros;
    target: Macros;
    /** Logged kcal (only meaningful for today and past days). */
    loggedKcal: number;
    status: PlanStatus;
    /** Planned kcal as a share of the target, 0–100 for the bar. */
    fill: number;
    /** Has meals a copy takes: still planned, or logged from the plan (quick logs aren't copied). */
    copyable: boolean;
};

const ZERO: Macros = { calories: 0, protein: 0, carbs: 0, fat: 0, fiber: 0 };

export function sumMacros(list: Macros[]): Macros {
    return list.reduce(
        (a, m) => ({
            calories: a.calories + m.calories,
            protein: a.protein + m.protein,
            carbs: a.carbs + m.carbs,
            fat: a.fat + m.fat,
            fiber: a.fiber + m.fiber,
        }),
        { ...ZERO },
    );
}

export function savedMealMacros(sm: SavedMeal): Macros {
    const m: Macros = { ...ZERO };
    for (const item of sm.items ?? []) {
        const a = Number(item.amount) || 0;
        m.calories += (item.food?.calories ?? 0) * a;
        m.protein += (item.food?.protein ?? 0) * a;
        m.carbs += (item.food?.carbs ?? 0) * a;
        m.fat += (item.food?.fat ?? 0) * a;
        m.fiber += (item.food?.fiber ?? 0) * a;
    }
    return m;
}

export function planStatus(planned: number, target: number, mealCount: number): PlanStatus {
    if (mealCount === 0) return "empty";
    if (target <= 0) return "none";
    if (planned < target * ON_TARGET_LOW) return "under";
    if (planned > target * ON_TARGET_HIGH) return "over";
    return "on";
}

export function sortPlanned(planned: PlannedMeal[]): PlannedMeal[] {
    return [...planned].sort((a, b) => (a.display_order ?? 0) - (b.display_order ?? 0) || a.ID - b.ID);
}

export function plannedKcal(planned: PlannedMeal[]): number {
    return planned.reduce((s, p) => s + mealMacros(p.meal).calories, 0);
}

const toRow = (p: PlannedMeal | DayLog): PlanMealRow => ({
    id: p.ID,
    name: p.meal?.name ?? "Meal",
    macros: mealMacros(p.meal),
    meal: p.meal,
});

export function buildPlanDay(day: DietWeekDay, data: DietLogsTodayResponse | undefined): PlanDay {
    const meals = sortPlanned(data?.day.plannedMeals ?? []).map((p): PlannedRow => ({ ...toRow(p), ref: plannedRef(p) }));
    const logged = [...(data?.day.loggedMeals ?? [])]
        .sort((a, b) => (a.CreatedAt ?? "").localeCompare(b.CreatedAt ?? "") || a.ID - b.ID)
        .map(toRow);
    const count = meals.length + logged.length;
    const planned = sumMacros([...logged, ...meals].map((m) => m.macros));
    const plan = data?.day.plan;
    const target: Macros = {
        calories: plan?.calories ?? 0,
        protein: plan?.protein ?? 0,
        carbs: plan?.carbs ?? 0,
        fat: plan?.fat ?? 0,
        fiber: plan?.fiber ?? 0,
    };
    return {
        ...day,
        isPast: day.offset > 0,
        meals,
        logged,
        planned,
        target,
        loggedKcal: data?.totalCalories ?? 0,
        status: planStatus(planned.calories, target.calories, count),
        fill: target.calories > 0 ? Math.min(100, (planned.calories / target.calories) * 100) : count ? 100 : 0,
        copyable: meals.length > 0 || (data?.day.loggedMeals ?? []).some((l) => l.planned_meal_id != null),
    };
}

export type WeekSummary = {
    /** Today and later with nothing planned. */
    unplanned: number;
    /** Today and later planned below the band. */
    under: number;
    /** Today and later inside the band. */
    onTarget: number;
    upcoming: number;
};

export function weekSummary(days: PlanDay[]): WeekSummary {
    const upcoming = days.filter((d) => !d.isPast);
    return {
        unplanned: upcoming.filter((d) => d.status === "empty").length,
        under: upcoming.filter((d) => d.status === "under").length,
        onTarget: upcoming.filter((d) => d.status === "on").length,
        upcoming: upcoming.length,
    };
}

function plural(n: number, word: string): string {
    return `${n} ${word}${n === 1 ? "" : "s"}`;
}

/** One line for the header: what still needs doing this week. Null for a fully past week. */
export function formatWeekSummary(s: WeekSummary): { text: string; tone: "warn" | "success" | "neutral" } | null {
    if (s.upcoming === 0) return null;
    const parts: string[] = [];
    if (s.unplanned) parts.push(`${plural(s.unplanned, "day")} with nothing planned`);
    if (s.under) parts.push(`${s.under} under target`);
    if (parts.length) return { text: parts.join(" · "), tone: "warn" };
    if (s.onTarget === s.upcoming) return { text: "Every day ahead is on target", tone: "success" };
    return { text: "Every day ahead has meals", tone: "neutral" };
}

/** "Sat 21" */
export function shortDayLabel(day: Ymd): string {
    return `${weekdayShort(day)} ${parseYmd(day).getDate()}`;
}

/** "Nov 16 – 22" or "Nov 30 – Dec 6" */
export function weekRangeLabel(first: Ymd, last: Ymd): string {
    const month = (d: Ymd) => formatYmd(d, { month: "short" });
    const n = (d: Ymd) => parseYmd(d).getDate();
    return month(first) === month(last)
        ? `${month(first)} ${n(first)} – ${n(last)}`
        : `${month(first)} ${n(first)} – ${month(last)} ${n(last)}`;
}

/** Short status for screen readers and badges. */
export function statusText(day: PlanDay): string {
    switch (day.status) {
        case "empty":
            return "Nothing planned";
        case "under":
            return `${formatInt(day.target.calories - day.planned.calories)} kcal to plan`;
        case "over":
            return `${formatInt(day.planned.calories - day.target.calories)} kcal over`;
        case "on":
            return "On target";
        default:
            return "";
    }
}

/** Swap two neighbours; null when the move would leave the list. */
export function moveId(ids: number[], index: number, dir: -1 | 1): number[] | null {
    const j = index + dir;
    if (index < 0 || index >= ids.length || j < 0 || j >= ids.length) return null;
    const next = [...ids];
    [next[index], next[j]] = [next[j]!, next[index]!];
    return next;
}

/** The day's totals after each meal, in order, counting on from `start`. */
export function runningTotals(meals: PlanMealRow[], start: Macros = ZERO): Macros[] {
    let total: Macros = { ...start };
    return meals.map((m) => (total = { calories: total.calories + m.macros.calories, protein: total.protein + m.macros.protein, carbs: total.carbs + m.macros.carbs, fat: total.fat + m.macros.fat, fiber: total.fiber + m.macros.fiber }));
}

export type CalorieSplit = { protein: number; carbs: number; fat: number };

/** Share of the kcal from each macro (4/4/9 kcal per gram), whole percents. All 0 for no kcal. */
export function calorieSplit(m: Macros): CalorieSplit {
    const p = m.protein * 4;
    const c = m.carbs * 4;
    const f = m.fat * 9;
    const total = p + c + f;
    if (total <= 0) return { protein: 0, carbs: 0, fat: 0 };
    return { protein: Math.round((p / total) * 100), carbs: Math.round((c / total) * 100), fat: Math.round((f / total) * 100) };
}

/** Below this, a meal is flagged in the protein column. */
export const LOW_PROTEIN_MEAL = 25;

/** Other days in the list planned with the same meals in the same order. */
export function sameSequenceDays(days: PlanDay[], day: PlanDay): PlanDay[] {
    if (!day.meals.length) return [];
    const key = (d: PlanDay) => d.meals.map((m) => m.name).join("\u0000");
    const k = key(day);
    return days.filter((d) => d.key !== day.key && d.meals.length > 0 && key(d) === k);
}

/** "Mon", for compact lists of days. */
export function weekdayShort(day: Ymd): string {
    return formatYmd(day, { weekday: "short" });
}

/** "Wednesday, Dec 16" */
export function longDayLabel(day: Ymd): string {
    return formatYmd(day, { weekday: "long", month: "short", day: "numeric" });
}
