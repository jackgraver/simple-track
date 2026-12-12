import type { WorkoutPlan, WorkoutProgram } from "~/api/workout/types";

/** 0 = Sunday, matching `day_of_week` from the API and the /gym week strip. */
export const DAY_NAMES = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"] as const;
export const DAY_SHORT = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"] as const;

export type DaySlot = {
    dow: number;
    name: string;
    short: string;
    plans: WorkoutPlan[];
    isToday: boolean;
};

/** Days a routine is on. Older rows only have `day_of_week`. */
export function assignedDays(plan: WorkoutPlan): number[] {
    if (plan.assigned_days?.length) return plan.assigned_days;
    return plan.day_of_week === null || plan.day_of_week === undefined ? [] : [plan.day_of_week];
}

const assignedTime = (p: WorkoutPlan, dow: number) => Date.parse(p.assigned_at?.[dow] ?? "") || 0;

/** Every-N-days routines keep their weekday rows (so switching back restores them) but ignore them. */
export function plansOnDay(plans: WorkoutPlan[], dow: number): WorkoutPlan[] {
    return plans
        .filter((p) => p.schedule_kind !== "every_n_days" && assignedDays(p).includes(dow))
        .sort((a, b) => assignedTime(a, dow) - assignedTime(b, dow) || a.ID - b.ID);
}

export function logPlans(log: { workout_plan?: WorkoutPlan | null; workout_plans?: WorkoutPlan[] } | null | undefined): WorkoutPlan[] {
    if (log?.workout_plans) return log.workout_plans;
    return log?.workout_plan ? [log.workout_plan] : [];
}

export function planNames(plans: WorkoutPlan[]): string {
    return plans.map((p) => p.name).join(" + ");
}

/**
 * The program to show first: an active one that has routines, else any active one, else the first.
 * Several programs can come back active (see the backend note in the plans page), and /gym picks the
 * same way, so the two pages agree.
 */
export function pickDefaultProgram(programs: WorkoutProgram[]): WorkoutProgram | null {
    return (
        programs.find((p) => p.is_active && p.plans?.length) ??
        programs.find((p) => p.is_active) ??
        programs[0] ??
        null
    );
}

export function buildWeek(plans: WorkoutPlan[], todayDow: number): DaySlot[] {
    return DAY_NAMES.map((name, dow) => ({
        dow,
        name,
        short: DAY_SHORT[dow] ?? name.slice(0, 3),
        plans: plansOnDay(plans, dow),
        isToday: dow === todayDow,
    }));
}


export type WeekSummary = { sessions: number; exercises: number; restDays: number };

/** A session is a training day. Exercises are counted per day, so a routine on two days counts twice. */
export function weekSummary(week: DaySlot[]): WeekSummary {
    const sessions = week.filter((s) => s.plans.length).length;
    const exercises = week.reduce((n, s) => n + s.plans.reduce((m, p) => m + p.exercises.length, 0), 0);
    return { sessions, exercises, restDays: week.length - sessions };
}

export function plural(n: number, word: string): string {
    return `${n} ${word}${n === 1 ? "" : "s"}`;
}

export function formatWeekSummary(s: WeekSummary): string {
    if (s.sessions === 0) return "No training days scheduled yet";
    return [plural(s.sessions, "session"), plural(s.exercises, "exercise"), plural(s.restDays, "rest day")].join(" · ");
}

/** A routine with no blocks has nothing to log yet: lists flag it and starting it offers setup. */
export function isPlanSetUp(plan: WorkoutPlan): boolean {
    return (plan.blocks?.length ?? 0) > 0;
}

/** Short facts about a routine: "4 exercises", "Bike 15 min". */
export function planMeta(plan: WorkoutPlan): string[] {
    if (!isPlanSetUp(plan)) return [];
    const parts = [plural(plan.exercises.length, "exercise")];
    for (const b of plan.blocks ?? []) {
        const cardio = b.type === "cardio" ? b.cardio_type?.trim() : "";
        if (cardio) parts.push(b.cardio_minutes ? `${cardio} ${b.cardio_minutes} min` : cardio);
    }
    return parts;
}
