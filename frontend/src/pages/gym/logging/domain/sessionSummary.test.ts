import { describe, expect, it } from "vitest";
import type { ExerciseGroup, LogBlock } from "~/api/workout/types";
import { buildSessionSummary, formatMinutes, lastTimeSets, liftDelta, minutesSoFar, topSet, topSetText, workoutMinutes, type LiftGain } from "./sessionSummary";

const sets = (...s: [number, number][]) => s.map(([weight, reps]) => ({ weight, reps }));
const group = (id: number, today?: [number, number][], prev?: [number, number][], max?: [number, number][]) =>
    ({
        planned: { ID: id, name: `Lift ${id}` },
        logged: today ? { exercise_id: id, sets: sets(...today) } : undefined,
        previous: prev ? { sets: sets(...prev) } : undefined,
        max: max ? { sets: sets(...max) } : undefined,
    }) as unknown as ExerciseGroup;

describe("topSet", () => {
    it("picks the heaviest set, then the most reps", () => {
        expect(topSet(sets([100, 10], [110, 5], [110, 6]))).toEqual({ weight: 110, reps: 6 });
        expect(topSet([])).toBeNull();
    });
});

describe("buildSessionSummary", () => {
    it("totals logged lifts and compares with last time and the best so far", () => {
        const s = buildSessionSummary([
            group(1, [[105, 10], [105, 8]], [[100, 10], [100, 8]], [[100, 10]]), // +5 lb, PR
            group(2, [[50, 12]], [[50, 10]], [[60, 8]]), // same weight, +2 reps, no PR
            group(3, undefined, [[80, 8]]), // not logged today: ignored
            group(4, [[20, 10]]), // first time: no comparison
        ]);
        expect(s.sets).toBe(4);
        expect(s.reps).toBe(40);
        expect(s.lifts.map((l) => [l.deltaWeight, l.deltaReps, l.isPR])).toEqual([
            [5, null, true],
            [0, 2, false],
            [null, null, false],
        ]);
        expect(s.prCount).toBe(1);
    });

    it("is empty before anything is logged", () => {
        const s = buildSessionSummary([group(1, undefined, [[100, 10]])]);
        expect(s.lifts).toEqual([]);
    });
});

describe("workoutMinutes", () => {
    const at = (hm: string) => new Date(`2026-12-05T${hm}:00`).toISOString();
    const day = (setTimes: string[], cardioAt?: string) =>
        [
            { type: "lifts", exercises: [{ logged: { sets: setTimes.map((t, i) => (i % 2 ? { CreatedAt: at(t) } : { created_at: at(t) })) } }] },
            ...(cardioAt ? [{ type: "cardio", cardio: { minutes: 10, CreatedAt: at(cardioAt) } }] : []),
        ] as unknown as LogBlock[];
    it("spans the first to the last set or cardio", () => {
        expect(workoutMinutes(day(["10:00", "10:20", "10:45"]), "2026-12-05")).toBe(45);
        expect(workoutMinutes(day(["10:00", "10:20"], "11:05"), "2026-12-05")).toBe(65);
    });
    it("is null for bulk entry, a single set, or a backfilled day", () => {
        expect(workoutMinutes(day(["10:00", "10:00"]))).toBeNull();
        expect(workoutMinutes(day(["10:00"]))).toBeNull();
        expect(workoutMinutes(day(["10:00", "10:30"]), "2026-12-01")).toBeNull();
    });
    it("counts minutes so far from the first set, on the same day only", () => {
        expect(minutesSoFar(day(["10:00", "10:20"]), new Date(`2026-12-05T10:42:00`), "2026-12-05")).toBe(42);
        expect(minutesSoFar(day([]), new Date(`2026-12-05T10:42:00`))).toBeNull();
        expect(minutesSoFar(day(["10:00"]), new Date(`2026-12-05T10:42:00`), "2026-12-04")).toBeNull();
    });
    it("formats minutes and hours", () => {
        expect(formatMinutes(48)).toBe("48 min");
        expect(formatMinutes(72)).toBe("1 h 12 min");
        expect(formatMinutes(120)).toBe("2 h");
    });
});

describe("lastTimeSets", () => {
    it("adds up last time's sets on today's lifts", () => {
        const g = (n: number) => ({ previous: n ? { sets: Array.from({ length: n }, () => ({ weight: 100, reps: 8 })) } : undefined }) as never;
        expect(lastTimeSets([g(3), g(0), g(4)])).toBe(7);
    });
});

describe("liftDelta", () => {
    const gain = (deltaWeight: number | null, deltaReps: number | null = null): LiftGain =>
        ({ key: "k", name: "Row", top: { weight: 0, reps: 8 }, deltaWeight, deltaReps, isPR: false });
    it("says the weight change first, then reps at the same weight", () => {
        expect([gain(null), gain(40), gain(-5), gain(0, 1), gain(0, -2), gain(0, 0)].map(liftDelta)).toEqual([
            { text: "First time", tone: "flat" },
            { text: "+40 lb", tone: "up" },
            { text: "−5 lb", tone: "down" },
            { text: "+1 rep", tone: "up" },
            { text: "−2 reps", tone: "down" },
            { text: "Same as last", tone: "flat" },
        ]);
        expect(topSetText(gain(null))).toBe("Top set BW × 8");
    });
});
