import { describe, expect, it } from "vitest";
import type { LogBlock } from "~/api/workout/api";
import {
    blockDetail,
    blockName,
    blockRoutines,
    blockStarted,
    blockWorkDone,
    buildBlockSteps,
    finishPlan,
    liftRows,
    nextBlockIndex,
    skippedSummary,
} from "./blocks";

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

describe("skippedSummary", () => {
    const done = "2026-12-01T10:00:00Z";
    const bike = { type: "Bike", minutes: 15 };
    it("is null when every block is done", () => {
        expect(skippedSummary([block({ done_at: done })])).toBeNull();
    });
    it("lists the open blocks when more than one is left", () => {
        const s = skippedSummary([block({ id: 1, done_at: done }), block({ id: 2, type: "mobility" }), block({ id: 3, type: "cardio", planned_cardio: bike })]);
        expect(s?.heading).toBe("These 2 blocks aren't done:");
        expect(s?.items.map((i) => [i.name, i.kind])).toEqual([
            ["Mobility", ""],
            ["Bike", "Cardio"],
        ]);
    });
    it("lists the unfinished parts when one block is left", () => {
        const lifts = skippedSummary([block({ id: 1, type: "mobility", done_at: done }), block({ id: 2, exercises: [lift(1, [[100, 8]]), lift(2), lift(3)] })]);
        expect(lifts?.heading).toBe("Still left in Lifts:");
        expect(lifts?.items.map((i) => i.name)).toEqual(["Lift 2", "Lift 3"]);
        const mobility = skippedSummary([block({ type: "mobility", mobility_items: ["a", "b", "c"], mobility_checked: ["b"] })]);
        expect(mobility?.items.map((i) => [i.name, i.kind])).toEqual([
            ["a", "Move"],
            ["c", "Move"],
        ]);
        const cardio = skippedSummary([block({ type: "cardio", planned_cardio: bike })]);
        expect(cardio?.items.map((i) => [i.name, i.kind])).toEqual([["Bike", "Cardio"]]);
    });
    it("falls back to the block when its parts are done but it isn't marked done", () => {
        const s = skippedSummary([block({ exercises: [lift(1, [[100, 8]])] })]);
        expect(s?.heading).toBe("This block isn't marked done:");
        expect(s?.items.map((i) => i.name)).toEqual(["Lifts"]);
    });
});

describe("blockRoutines", () => {
    const plans = [
        { name: "Push", blocks: [{ id: 10 }, { id: 11 }] },
        { name: "Core", blocks: [{ id: 20 }] },
    ];
    it("names each block's routine when the day has several", () => {
        const blocks = [{ id: 1, plan_block_id: 10 }, { id: 2, plan_block_id: 20 }, { id: 3, plan_block_id: null }];
        expect(blockRoutines(plans, blocks)).toEqual({ 1: "Push", 2: "Core" });
    });
    it("names nothing for a single routine", () => {
        expect(blockRoutines([plans[0]!], [{ id: 1, plan_block_id: 10 }])).toEqual({});
    });
});

describe("blockWorkDone", () => {
    it("needs every lift logged, every move ticked, or cardio minutes", () => {
        expect(blockWorkDone(block({ exercises: [] }))).toBe(false);
        expect(blockWorkDone(block({ exercises: [lift(1, [[100, 8]]), lift(2)] }))).toBe(false);
        expect(blockWorkDone(block({ exercises: [lift(1, [[100, 8]])] }))).toBe(true);
        expect(blockWorkDone(block({ type: "mobility", mobility_items: [] }))).toBe(false);
        expect(blockWorkDone(block({ type: "mobility", mobility_items: ["a", "b"], mobility_checked: ["a"] }))).toBe(false);
        expect(blockWorkDone(block({ type: "mobility", mobility_items: ["a"], mobility_checked: ["a"] }))).toBe(true);
        expect(blockWorkDone(block({ type: "cardio", cardio: { minutes: 5 } as never }))).toBe(true);
    });
});

describe("finishPlan", () => {
    const at = "2026-12-04T10:00:00Z";
    it("a lone block with nothing logged just leaves", () => {
        expect(finishPlan([block({ exercises: [lift(1)] })])).toEqual({ confirm: null, markDone: null });
    });
    it("a lone block with its work done is marked done without asking", () => {
        expect(finishPlan([block({ id: 7, exercises: [lift(1, [[100, 8]])] })])).toEqual({ confirm: null, markDone: 7 });
    });
    it("a lone block with work left asks, listing it, then is marked done", () => {
        const p = finishPlan([block({ id: 7, exercises: [lift(1, [[100, 8]]), lift(2)] })]);
        expect(p.markDone).toBe(7);
        expect(p.confirm?.heading).toBe("Still left in Lifts:");
        expect(p.confirm?.items.map((i) => i.name)).toEqual(["Lift 2"]);
    });
    it("a lone block already done just leaves", () => {
        expect(finishPlan([block({ done_at: at, exercises: [lift(1, [[100, 8]])] })])).toEqual({ confirm: null, markDone: null });
    });
    it("several blocks ask only once one is done, and mark nothing", () => {
        const open = [block({ id: 1, exercises: [lift(1, [[100, 8]])] }), block({ id: 2, type: "mobility", mobility_items: ["a"] })];
        expect(finishPlan(open)).toEqual({ confirm: null, markDone: null });
        const p = finishPlan([{ ...open[0]!, done_at: at }, open[1]!]);
        expect(p.markDone).toBeNull();
        expect(p.confirm?.heading).toBe("Still left in Mobility:");
    });
});
