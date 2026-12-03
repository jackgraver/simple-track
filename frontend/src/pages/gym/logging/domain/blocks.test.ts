import { describe, expect, it } from "vitest";
import type { LogBlock } from "~/api/workout/api";
import { blockDetail, blockName, blockStarted, buildBlockSteps, liftRows, nextBlockIndex } from "./blocks";

const block = (over: Partial<LogBlock>): LogBlock => ({
    id: 1,
    workout_log_id: 3,
    plan_block_id: null,
    position: 0,
    type: "lifts",
    label: "",
    done_at: null,
    ...over,
});
const set = (weight: number, reps: number) => ({ weight, reps }) as never;
const lift = (id: number, logged: [number, number][] = []) =>
    ({
        planned: { ID: id, name: `Lift ${id}`, rep_rollover: 10 },
        logged: logged.length ? { exercise_id: id, sets: logged.map(([w, r]) => set(w, r)) } : undefined,
    }) as never;

describe("blockName", () => {
    it("uses the label, else the cardio type, else the block type", () => {
        expect(blockName(block({ label: " Upper " }))).toBe("Upper");
        expect(blockName(block({ type: "cardio", planned_cardio: { type: "Bike", minutes: 10 } }))).toBe("Bike");
        expect(blockName(block({ type: "mobility" }))).toBe("Mobility");
    });
});

describe("blockDetail", () => {
    it("counts logged lifts and sets", () => {
        expect(blockDetail(block({ exercises: [] }))).toBe("No exercises yet");
        expect(blockDetail(block({ exercises: [lift(1), lift(2)] }))).toBe("2 exercises");
        expect(blockDetail(block({ exercises: [lift(1, [[100, 8], [100, 8]]), lift(2)] }))).toBe("1 of 2 exercises · 2 sets");
    });
    it("shows mobility progress and cardio minutes", () => {
        const mobility = block({ type: "mobility", mobility_items: ["a", "b", "c"], mobility_checked: ["b", "gone"] });
        expect(blockDetail(mobility)).toBe("1 of 3 done");
        expect(blockDetail(block({ type: "cardio", planned_cardio: { type: "Bike", minutes: 15 } }))).toBe("15 min planned");
        expect(blockDetail(block({ type: "cardio", cardio: { minutes: 12 } as never }))).toBe("12 min");
    });
});

describe("steps", () => {
    it("is done by done_at, and the next is the first not done (skipped ones included)", () => {
        const steps = buildBlockSteps([
            block({ id: 1, done_at: "t" }),
            block({ id: 2 }),
            block({ id: 3, done_at: "t" }),
        ]);
        expect(steps.map((s) => s.done)).toEqual([true, false, true]);
        expect(nextBlockIndex(steps)).toBe(1);
        expect(nextBlockIndex(steps.filter((s) => s.done))).toBe(-1);
    });
});

describe("liftRows", () => {
    it("shows today's sets once logged, else last session", () => {
        const rows = liftRows(block({ id: 4, exercises: [lift(1, [[100, 8]]), lift(2)] }));
        expect(rows.map((r) => [r.logged, r.detail])).toEqual([
            [true, "100 lb × 8"],
            [false, "No history"],
        ]);
        expect(rows[0].key).not.toBe(liftRows(block({ id: 5, exercises: [lift(1)] }))[0].key);
    });
});

describe("blockStarted", () => {
    it("is true once anything is logged or the block is done", () => {
        expect(blockStarted(block({ exercises: [lift(1)] }))).toBe(false);
        expect(blockStarted(block({ exercises: [lift(1, [[100, 5]])] }))).toBe(true);
        expect(blockStarted(block({ type: "mobility", mobility_items: ["a"], mobility_checked: ["a"] }))).toBe(true);
        expect(blockStarted(block({ type: "cardio", done_at: "t" }))).toBe(true);
    });
});
