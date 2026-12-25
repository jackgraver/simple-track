import { describe, expect, it } from "vitest";
import type { WorkoutPlan, WorkoutProgram } from "~/api/workout/types";
import {
    assignedDays,
    buildWeek,
    formatWeekSummary,
    isPlanSetUp,
    logPlans,
    pickDefaultProgram,
    planNames,
    planMeta,
    plansOnDay,
    weekSummary,
} from "./week";

const ex = (n: number) => Array.from({ length: n }, (_, i) => ({ ID: i + 1, name: `E${i}`, rep_rollover: 12, cues: "" }));

function plan(id: number, name: string, days: number[] | null, exercises = 4, extra: Partial<WorkoutPlan> = {}): WorkoutPlan {
    return {
        ID: id,
        name,
        day_of_week: days?.[0] ?? null,
        assigned_days: days ?? undefined,
        exercises: ex(exercises),
        blocks: [{ id: id * 10, workout_plan_id: id, position: 0, type: "lifts", label: "" }],
        ...extra,
    } as WorkoutPlan;
}

const ppl = [plan(1, "Push", [1]), plan(2, "Pull", [3], 4, {
        blocks: [
            { id: 20, workout_plan_id: 2, position: 0, type: "lifts", label: "" },
            { id: 21, workout_plan_id: 2, position: 1, type: "cardio", label: "", cardio_type: "Bike", cardio_minutes: 15 },
        ],
    }), plan(3, "Legs", [5])];

describe("every-N-days routines", () => {
    it("stay off the week board even with weekday rows", () => {
        const days = plan(9, "Conditioning", [1], 2, { schedule_kind: "every_n_days", schedule_every: 3 });
        expect(plansOnDay([...ppl, days], 1).map((p) => p.ID)).toEqual([1]);
    });
});

describe("assignedDays", () => {
    it("prefers assigned_days and falls back to day_of_week", () => {
        expect(assignedDays(plan(1, "A", [2, 4]))).toEqual([2, 4]);
        expect(assignedDays({ ...plan(1, "A", null), day_of_week: 6 })).toEqual([6]);
        expect(assignedDays(plan(1, "A", null))).toEqual([]);
    });
});

describe("buildWeek", () => {
    it("lays routines on a Sunday-first week and marks today", () => {
        const week = buildWeek(ppl, 4);
        expect(week.map((s) => s.plans[0]?.name ?? "-")).toEqual(["-", "Push", "-", "Pull", "-", "Legs", "-"]);
        expect(week.filter((s) => s.isToday).map((s) => s.short)).toEqual(["Thu"]);
    });

    it("puts a routine on every day it is assigned", () => {
        const week = buildWeek([plan(1, "Full body", [1, 3, 5])], 0);
        expect(week.filter((s) => s.plans.length).map((s) => s.dow)).toEqual([1, 3, 5]);
    });

    it("orders a shared day by when each routine was added to it", () => {
        const push = plan(1, "Push", [1, 4], 4, { assigned_at: { 1: "2026-03-02T10:00:00Z", 4: "2026-03-01T10:00:00Z" } });
        const core = plan(2, "Core", [1, 4], 4, { assigned_at: { 1: "2026-03-01T10:00:00Z", 4: "2026-03-02T10:00:00Z" } });
        expect(plansOnDay([push, core], 1).map((p) => p.name)).toEqual(["Core", "Push"]);
        expect(plansOnDay([push, core], 4).map((p) => p.name)).toEqual(["Push", "Core"]);
        expect(plansOnDay([core, plan(3, "Legs", [1])], 1).map((p) => p.name)).toEqual(["Legs", "Core"]);
    });

    it("lists every routine on a shared day", () => {
        const week = buildWeek([plan(1, "Push", [1]), plan(2, "Core", [1, 4])], 0);
        expect(week[1]!.plans.map((p) => p.name)).toEqual(["Push", "Core"]);
        expect(week[4]!.plans.map((p) => p.name)).toEqual(["Core"]);
    });
});

describe("weekSummary", () => {
    it("counts sessions, exercises per session and rest days", () => {
        const s = weekSummary(buildWeek(ppl, 0));
        expect(s).toEqual({ sessions: 3, exercises: 12, restDays: 4 });
        expect(formatWeekSummary(s)).toBe("3 sessions · 12 exercises · 4 rest days");
    });

    it("counts a day with two routines as one session", () => {
        const s = weekSummary(buildWeek([plan(1, "Push", [1]), plan(2, "Core", [1], 2)], 0));
        expect(s).toEqual({ sessions: 1, exercises: 6, restDays: 6 });
    });

    it("says so when nothing is scheduled", () => {
        expect(formatWeekSummary(weekSummary(buildWeek([], 0)))).toBe("No training days scheduled yet");
    });

    it("uses singulars", () => {
        expect(formatWeekSummary({ sessions: 1, exercises: 1, restDays: 6 })).toBe("1 session · 1 exercise · 6 rest days");
    });
});

describe("planMeta", () => {
    it("describes exercises and cardio", () => {
        expect(planMeta(ppl[1]!)).toEqual(["4 exercises", "Bike 15 min"]);
        expect(planMeta(plan(9, "X", [], 1))).toEqual(["1 exercise"]);
    });

    it("says nothing about a routine with no blocks", () => {
        expect(planMeta(plan(9, "X", [], 0, { blocks: [] }))).toEqual([]);
    });
});

describe("isPlanSetUp", () => {
    it("needs at least one block", () => {
        expect(isPlanSetUp(ppl[0]!)).toBe(true);
        expect(isPlanSetUp(plan(9, "X", [], 0, { blocks: [] }))).toBe(false);
        expect(isPlanSetUp(plan(9, "X", [], 0, { blocks: undefined }))).toBe(false);
    });
});

describe("pickDefaultProgram", () => {
    const prog = (ID: number, is_active: boolean, plans: WorkoutPlan[]) => ({ ID, name: `P${ID}`, is_active, plans }) as WorkoutProgram;

    it("prefers an active program that has routines", () => {
        expect(pickDefaultProgram([prog(1, true, []), prog(2, true, ppl), prog(3, false, [])])?.ID).toBe(2);
    });

    it("falls back to any active, then the first, then null", () => {
        expect(pickDefaultProgram([prog(1, false, ppl), prog(2, true, [])])?.ID).toBe(2);
        expect(pickDefaultProgram([prog(1, false, []), prog(2, false, [])])?.ID).toBe(1);
        expect(pickDefaultProgram([])).toBeNull();
    });
});

describe("logPlans", () => {
    it("prefers workout_plans and falls back to workout_plan", () => {
        expect(logPlans({ workout_plans: [ppl[0]!, ppl[1]!] }).map((p) => p.name)).toEqual(["Push", "Pull"]);
        expect(logPlans({ workout_plan: ppl[2]! }).map((p) => p.name)).toEqual(["Legs"]);
        expect(logPlans({ workout_plan: null })).toEqual([]);
        expect(logPlans(undefined)).toEqual([]);
    });

    it("joins names", () => {
        expect(planNames([ppl[0]!, ppl[2]!])).toBe("Push + Legs");
        expect(planNames([])).toBe("");
    });
});
