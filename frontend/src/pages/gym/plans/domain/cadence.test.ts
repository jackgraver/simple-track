import { describe, expect, it } from "vitest";
import type { PlanSchedule, WorkoutPlan } from "~/api/workout/types";
import { cadenceChoice, cadenceLabel, isWeekdayRoutine, nextDue, scheduleForChoice, scheduleOf } from "./cadence";

const plan = (over: Partial<WorkoutPlan> = {}): WorkoutPlan => ({ ID: 1, name: "Push", day_of_week: null, exercises: [], ...over });

describe("cadence", () => {
    it("treats a row without schedule fields as plain weekly", () => {
        expect(scheduleOf(plan())).toEqual({ kind: "weekly", every: 1, anchor: null });
        expect(cadenceLabel(plan())).toBe("");
        expect(isWeekdayRoutine(plan())).toBe(true);
    });

    it("labels each kind", () => {
        expect(cadenceLabel(plan({ schedule_kind: "weekly", schedule_every: 2 }))).toBe("Every 2 weeks");
        expect(cadenceLabel(plan({ schedule_kind: "every_n_days", schedule_every: 3 }))).toBe("Every 3 days");
        expect(cadenceLabel(plan({ schedule_kind: "every_n_days", schedule_every: 1 }))).toBe("Every day");
        expect(cadenceLabel(plan({ schedule_kind: "monthly", schedule_every: 1, assigned_days: [1] }))).toBe("1st Mon of the month");
        expect(cadenceLabel(plan({ schedule_kind: "monthly", schedule_every: 2, assigned_days: [1, 4] }))).toBe("2nd Mon/Thu of the month");
        expect(cadenceLabel(plan({ schedule_kind: "monthly", schedule_every: 5 }))).toBe("5th of the month");
    });

    it("maps the weekly kind to two choices by every", () => {
        expect(cadenceChoice({ kind: "weekly", every: 1, anchor: null })).toBe("weekly");
        expect(cadenceChoice({ kind: "weekly", every: 3, anchor: "2026-12-06" })).toBe("weeks");
        expect(cadenceChoice({ kind: "monthly", every: 1, anchor: null })).toBe("monthly");
        expect(cadenceChoice({ kind: "every_n_days", every: 2, anchor: "2026-12-06" })).toBe("days");
    });

    it("switching choices fills sensible defaults and keeps what still applies", () => {
        const weekly = { kind: "weekly" as const, every: 1, anchor: null };
        expect(scheduleForChoice("days", weekly, "2026-12-12")).toEqual({ kind: "every_n_days", every: 2, anchor: "2026-12-12" });
        expect(scheduleForChoice("weeks", weekly, "2026-12-12")).toEqual({ kind: "weekly", every: 2, anchor: "2026-12-12" });
        expect(scheduleForChoice("monthly", weekly, "2026-12-12")).toEqual({ kind: "monthly", every: 1, anchor: null });
        const days: PlanSchedule = { kind: "every_n_days", every: 4, anchor: "2026-12-01" };
        expect(scheduleForChoice("days", days, "2026-12-12")).toEqual(days);
        expect(scheduleForChoice("weeks", days, "2026-12-12")).toEqual({ kind: "weekly", every: 2, anchor: "2026-12-01" });
        expect(scheduleForChoice("weekly", days, "2026-12-12")).toEqual(weekly);
        expect(isWeekdayRoutine(plan({ schedule_kind: "every_n_days" }))).toBe(false);
    });

    it("finds the next due date in a schedule range", () => {
        const days = { "2026-12-11": [1], "2026-12-12": [2], "2026-12-13": [1, 2], "2026-12-14": [] };
        expect(nextDue(days, 1, "2026-12-12")).toBe("2026-12-13");
        expect(nextDue(days, 2, "2026-12-12")).toBe("2026-12-12");
        expect(nextDue(days, 3, "2026-12-12")).toBeNull();
        expect(nextDue(undefined, 1, "2026-12-12")).toBeNull();
    });
});
