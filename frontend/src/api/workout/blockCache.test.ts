import { describe, expect, it } from "vitest";
import type { LogBlock, WorkoutLogsPreviousResponse } from "~/api/workout/api";
import type { Exercise, LoggedExercise } from "~/types/workout";
import {
    addBlockExercise,
    appendLogBlock,
    removeLogBlock,
    restoreLogBlock,
    setBlockMobilityItems,
    applyAddedBlockExercise,
    removeBlockExercise,
    restoreBlockExercise,
    setBlockCardio,
    setBlockDone,
    setBlockMobility,
} from "./blockCache";

const ex = (id: number): Exercise => ({ ID: id, name: `Ex ${id}`, rep_rollover: 10, cues: "", created_at: "", updated_at: "" });
const lg = (id: number, over: Partial<LoggedExercise> = {}): LoggedExercise => ({
    ID: 90 + id,
    workout_log_id: 3,
    log_block_id: 11,
    exercise_id: id,
    exercise: ex(id),
    sets: [],
    notes: "",
    created_at: "",
    updated_at: "",
    ...over,
});
const block = (over: Partial<LogBlock>): LogBlock => ({
    id: 11,
    workout_log_id: 3,
    plan_block_id: null,
    position: 0,
    type: "lifts",
    label: "",
    done_at: null,
    ...over,
});
const day = (blocks: LogBlock[]) => ({ blocks }) as unknown as WorkoutLogsPreviousResponse;
const DATE = "2026-12-02";

describe("block done", () => {
    it("keeps the first done time and clears it on undo", () => {
        const d = day([block({})]);
        const done = setBlockDone(d, { date: DATE, blockId: 11, done: true, at: "t1" });
        expect(done.blocks[0].done_at).toBe("t1");
        expect(setBlockDone(done, { date: DATE, blockId: 11, done: true, at: "t2" })).toBe(done);
        expect(setBlockDone(done, { date: DATE, blockId: 11, done: false, at: "t3" }).blocks[0].done_at).toBeNull();
    });
    it("leaves the day alone for an unknown block", () => {
        const d = day([block({})]);
        expect(setBlockDone(d, { date: DATE, blockId: 99, done: true, at: "t" })).toBe(d);
    });
});

describe("mobility and cardio", () => {
    it("replaces the ticked items of one block", () => {
        const d = day([block({ id: 1, type: "mobility", mobility_items: ["a", "b"] }), block({ id: 2, type: "mobility" })]);
        const out = setBlockMobility(d, { date: DATE, blockId: 1, checked: ["b"] });
        expect(out.blocks[0].mobility_checked).toEqual(["b"]);
        expect(out.blocks[1]).toBe(d.blocks[1]);
    });
    it("logs cardio with the planned type when none is given", () => {
        const d = day([block({ id: 5, type: "cardio", planned_cardio: { type: "Bike", minutes: 20 } })]);
        const out = setBlockCardio(d, { date: DATE, blockId: 5, minutes: 18 });
        expect(out.blocks[0].cardio).toMatchObject({ minutes: 18, type: "Bike", log_block_id: 5 });
    });
});

describe("block exercises", () => {
    it("adds to the given block only, and the saved row replaces the temporary one", () => {
        const d = day([block({ id: 11, exercises: [] }), block({ id: 12, exercises: [] })]);
        const v = { date: DATE, blockId: 12, exerciseId: 7, exercise: ex(7) };
        const added = addBlockExercise(d, v);
        expect(added.blocks[0].exercises).toEqual([]);
        expect(added.blocks[1].exercises?.[0].logged).toMatchObject({ ID: 0, exercise_id: 7, log_block_id: 12 });
        expect(applyAddedBlockExercise(added, v, lg(7)).blocks[1].exercises?.[0].logged?.ID).toBe(97);
    });
    it("keeps a planned exercise as planned on remove, and restores it from the snapshot", () => {
        const d = day([block({ exercises: [{ planned: ex(1), logged: lg(1) }, { logged: lg(2) }] })]);
        const removed = removeBlockExercise(removeBlockExercise(d, { blockId: 11, exerciseId: 1 }), { blockId: 11, exerciseId: 2 });
        expect(removed.blocks[0].exercises).toEqual([{ planned: ex(1) }]);
        const back = restoreBlockExercise(restoreBlockExercise(removed, d, { blockId: 11, exerciseId: 1 }), d, { blockId: 11, exerciseId: 2 });
        expect(back.blocks[0].exercises).toEqual(d.blocks[0].exercises);
    });
});

describe("adding and removing log blocks", () => {
    it("appends a saved block with empty contents, once", () => {
        const d = day([block({ id: 11 })]);
        const saved = block({ id: 12, type: "cardio", position: 1 });
        const added = appendLogBlock(d, saved);
        expect(added.blocks.map((b) => b.id)).toEqual([11, 12]);
        expect(added.blocks[1].exercises).toEqual([]);
        expect(added.blocks[1].cardio).toBeNull();
        expect(appendLogBlock(added, saved)).toBe(added);
    });
    it("removes a block and puts it back in its place", () => {
        const snap = day([block({ id: 11 }), block({ id: 12 }), block({ id: 13 })]);
        const removed = removeLogBlock(snap, 12);
        expect(removed.blocks.map((b) => b.id)).toEqual([11, 13]);
        expect(removeLogBlock(removed, 12)).toBe(removed);
        expect(restoreLogBlock(removed, snap, 12).blocks.map((b) => b.id)).toEqual([11, 12, 13]);
    });
    it("restores next to the blocks still there when others changed meanwhile", () => {
        const snap = day([block({ id: 11 }), block({ id: 12 }), block({ id: 13 })]);
        const cur = day([block({ id: 13 }), block({ id: 14 })]);
        expect(restoreLogBlock(cur, snap, 12).blocks.map((b) => b.id)).toEqual([12, 13, 14]);
        expect(restoreLogBlock(snap, snap, 12)).toBe(snap);
    });
});

describe("mobility items", () => {
    it("sets the items and drops ticks of items no longer listed", () => {
        const d = day([block({ type: "mobility", mobility_items: ["A", "B"], mobility_checked: ["A", "B"] })]);
        const next = setBlockMobilityItems(d, { date: DATE, blockId: 11, items: ["B", "C"] });
        expect(next.blocks[0].mobility_items).toEqual(["B", "C"]);
        expect(next.blocks[0].mobility_checked).toEqual(["B"]);
    });
});
