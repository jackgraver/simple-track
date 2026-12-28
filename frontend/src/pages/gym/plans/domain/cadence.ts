import type { PlanSchedule, WorkoutPlan } from "~/api/workout/types";
import type { Ymd } from "~/utils/day";
import { DAY_SHORT, assignedDays, planMeta } from "./week";

/** What the routine editor offers. "weekly" and "weeks" are both the weekly kind (every 1 vs every N > 1). */
export type CadenceChoice = "weekly" | "weeks" | "monthly" | "days";

export const CADENCE_OPTIONS: { label: string; value: CadenceChoice }[] = [
    { label: "Every week", value: "weekly" },
    { label: "Every few weeks", value: "weeks" },
    { label: "Once a month", value: "monthly" },
    { label: "Every few days", value: "days" },
];

export const MAX_EVERY = 365;
export const ORDINALS = ["1st", "2nd", "3rd", "4th", "5th"] as const;

export function scheduleOf(plan: WorkoutPlan): PlanSchedule {
    return { kind: plan.schedule_kind ?? "weekly", every: plan.schedule_every ?? 1, anchor: plan.schedule_anchor ?? null };
}

export function cadenceChoice(s: PlanSchedule): CadenceChoice {
    if (s.kind === "every_n_days") return "days";
    if (s.kind === "monthly") return "monthly";
    return s.every > 1 ? "weeks" : "weekly";
}

/** Every-N-days routines ignore weekdays, so they never sit on the week board. */
export function isWeekdayRoutine(plan: WorkoutPlan): boolean {
    return scheduleOf(plan).kind !== "every_n_days";
}

/** The schedule after picking `choice`, keeping what still applies and starting new ones from `today`. */
export function scheduleForChoice(choice: CadenceChoice, current: PlanSchedule, today: Ymd): PlanSchedule {
    const anchor = current.anchor ?? today;
    switch (choice) {
        case "weekly":
            return { kind: "weekly", every: 1, anchor: null };
        case "weeks":
            return { kind: "weekly", every: current.kind === "weekly" && current.every > 1 ? current.every : 2, anchor };
        case "monthly":
            return { kind: "monthly", every: current.kind === "monthly" ? current.every : 1, anchor: null };
        case "days":
            return { kind: "every_n_days", every: current.kind === "every_n_days" ? current.every : 2, anchor };
    }
}

/** "" for a plain weekly routine; otherwise "Every 2 weeks", "1st Mon of the month", "Every 3 days". */
export function cadenceLabel(plan: WorkoutPlan): string {
    const s = scheduleOf(plan);
    if (s.kind === "every_n_days") return s.every === 1 ? "Every day" : `Every ${s.every} days`;
    if (s.kind === "monthly") {
        const days = assignedDays(plan).map((d) => DAY_SHORT[d]).join("/");
        return `${ORDINALS[s.every - 1] ?? `${s.every}th`}${days ? ` ${days}` : ""} of the month`;
    }
    return s.every > 1 ? `Every ${s.every} weeks` : "";
}

/** The first date key on or after `from` that has `planId`, from a `GET /workout/schedule` range. */
export function nextDue(days: Record<Ymd, number[]> | undefined, planId: number, from: Ymd): Ymd | null {
    if (!days) return null;
    return (
        (Object.keys(days) as Ymd[])
            .filter((k) => k >= from && days[k]?.includes(planId))
            .sort()[0] ?? null
    );
}

export function routineFacts(plan: WorkoutPlan): string[] {
    return [cadenceLabel(plan), ...planMeta(plan)].filter(Boolean);
}
