import { describe, expect, it } from "vitest";
import type { Exercise, PlanBlock, WorkoutPlan } from "~/api/workout/types";
import {
    ASSIGN_FIELDS,
    BLOCK_FIELDS,
    addBlockExercise,
    assignDay,
    findPlan,
    insertBlock,
    moveDay,
    removeBlock,
    removeBlockExercise,
    removeProgram,
    reorderBlockExercises,
    reorderBlocks,
    restoreFields,
    unassignDay,
    updateBlock,
    withBlocks,
    type ProgramsData,
} from "./routine";

const plan = (ID: number, days: number[], ex: number[] = []) =>
    ({ ID, name: `p${ID}`, day_of_week: days[0] ?? null, assigned_days: days, exercises: ex.map((e) => ({ ID: e })) }) as unknown as WorkoutPlan;
const data = (): ProgramsData => ({
    programs: [
        { ID: 1, name: "A", is_active: true, plans: [plan(1, [1]), plan(2, [3, 5])] } as never,
        { ID: 2, name: "B", is_active: false, plans: [plan(3, [3])] } as never,
    ],
});
const days = (d: ProgramsData, id: number) => d.programs.flatMap((g) => g.plans).find((p) => p.ID === id)?.assigned_days;

describe("assignDay", () => {
    it("adds the day and leaves other routines on it", () => {
        const next = assignDay(data(), 1, 3);
        expect(days(next, 1)).toEqual([1, 3]);
        expect(days(next, 2)).toEqual([3, 5]);
        expect(days(next, 3)).toEqual([3]);
    });
    it("stamps when the routine joined the day", () => {
        const plan1 = assignDay(data(), 1, 3).programs[0]!.plans[0]!;
        expect(Date.parse(plan1.assigned_at?.[3] ?? "")).toBeGreaterThan(0);
    });
    it("adds a day the routine already has only once", () => {
        expect(days(assignDay(data(), 2, 3), 2)).toEqual([3, 5]);
    });
    it("does not mutate its input", () => {
        const d = data();
        assignDay(d, 1, 3);
        expect(days(d, 2)).toEqual([3, 5]);
    });
});

describe("unassignDay", () => {
    it("removes the day and nulls the legacy day_of_week when empty", () => {
        const next = unassignDay(data(), 1, 1);
        expect(days(next, 1)).toEqual([]);
        expect(next.programs[0]!.plans[0]!.day_of_week).toBeNull();
    });
});

describe("moveDay", () => {
    it("swaps one day for the other and keeps the routine's other days", () => {
        const next = moveDay(data(), 2, 3, 1);
        expect(days(next, 2)).toEqual([1, 5]);
        expect(days(next, 1)).toEqual([1]);
        expect(restoreFields(next, data(), [2], ASSIGN_FIELDS).programs[0]!.plans[1]!.assigned_days).toEqual([3, 5]);
    });
});

describe("revert", () => {
    it("restores only the affected routines' assignment, keeping other changes", () => {
        const snap = data();
        let cur = assignDay(snap, 1, 3);
        cur = { programs: cur.programs.map((g) => ({ ...g, plans: g.plans.map((p) => (p.ID === 3 ? { ...p, name: "renamed" } : p)) })) };
        const back = restoreFields(cur, snap, [1], ASSIGN_FIELDS);
        expect(days(back, 1)).toEqual([1]);
        expect(days(back, 2)).toEqual([3, 5]);
        expect(back.programs[1]!.plans[0]!.name).toBe("renamed");
    });
});

const ex = (ID: number) => ({ ID, name: `E${ID}` }) as Exercise;
const block = (id: number, type: PlanBlock["type"], exercises: number[] = []): PlanBlock => ({
    id,
    workout_plan_id: 1,
    position: 0,
    type,
    label: "",
    ...(type === "lifts" ? { exercises: exercises.map(ex) } : {}),
});
const withBlocksPlan = (...blocks: PlanBlock[]) =>
    withBlocks({ ID: 1, name: "p1", day_of_week: null, exercises: [] } as unknown as WorkoutPlan, blocks);
const ids = (p: WorkoutPlan) => (p.blocks ?? []).map((b) => b.id);
const exIds = (p: WorkoutPlan, blockId?: number) =>
    (blockId === undefined ? p.exercises : (p.blocks?.find((b) => b.id === blockId)?.exercises ?? [])).map((e) => e.ID);

describe("blocks", () => {
    const p = withBlocksPlan(block(1, "mobility"), block(2, "lifts", [10, 11]), block(3, "lifts", [12]), block(4, "cardio"));

    it("reorders, removes and renumbers positions", () => {
        const r = reorderBlocks(p, [4, 1, 3, 2]);
        expect(ids(r)).toEqual([4, 1, 3, 2]);
        expect(r.blocks!.map((b) => b.position)).toEqual([0, 1, 2, 3]);
        expect(exIds(r)).toEqual([12, 10, 11]);
        expect(ids(removeBlock(p, 2))).toEqual([1, 3, 4]);
        expect(exIds(removeBlock(p, 2))).toEqual([12]);
    });

    it("inserts at a position, appends past the end, and skips a block already there", () => {
        expect(ids(insertBlock(p, { ...block(5, "cardio"), position: 1 }))).toEqual([1, 5, 2, 3, 4]);
        expect(ids(insertBlock(p, { ...block(5, "cardio"), position: 99 }))).toEqual([1, 2, 3, 4, 5]);
        expect(insertBlock(p, block(2, "lifts"))).toBe(p);
        expect(ids(insertBlock(withBlocksPlan(), block(5, "lifts")))).toEqual([5]);
    });

    it("updates one block", () => {
        const next = updateBlock(p, 1, { label: "Warmup", mobility_items: ["Hips"] });
        expect(next.blocks![0]).toMatchObject({ id: 1, label: "Warmup", mobility_items: ["Hips"] });
        expect(next.blocks![1]).toBe(p.blocks![1]);
    });

    it("adds, removes and reorders exercises inside a block, keeping plan.exercises in step", () => {
        expect(exIds(addBlockExercise(p, 3, ex(13)), 3)).toEqual([12, 13]);
        expect(exIds(addBlockExercise(p, 3, ex(13)))).toEqual([10, 11, 12, 13]);
        expect(exIds(addBlockExercise(p, 2, ex(13), 0), 2)).toEqual([13, 10, 11]);
        expect(addBlockExercise(p, 3, ex(10))).toBe(p);
        expect(exIds(removeBlockExercise(p, 2, 10), 2)).toEqual([11]);
        expect(exIds(reorderBlockExercises(p, 2, [11, 10]))).toEqual([11, 10, 12]);
    });

    it("restores blocks from a snapshot", () => {
        const snap: ProgramsData = { programs: [{ ID: 1, name: "A", is_active: true, plans: [p] } as never] };
        const cur: ProgramsData = { programs: [{ ...snap.programs[0]!, plans: [removeBlock(p, 2)] }] };
        const back = restoreFields(cur, snap, [1], BLOCK_FIELDS).programs[0]!.plans[0]!;
        expect(ids(back)).toEqual([1, 2, 3, 4]);
        expect(exIds(back)).toEqual([10, 11, 12]);
    });
});

describe("removeProgram", () => {
    it("drops only that program, with its routines", () => {
        const data = { programs: [{ ID: 1, plans: [{ ID: 10 }] }, { ID: 2, plans: [{ ID: 20 }] }] } as unknown as ProgramsData;
        expect(removeProgram(data, 1).programs).toEqual([data.programs[1]]);
        expect(removeProgram(data, 3)).toEqual(data);
    });
});

describe("findPlan", () => {
    const plan = { ID: 1, exercises: [ex(1), ex(2)] } as WorkoutPlan;

    it("finds a plan across programs", () => {
        const progs = { programs: [{ ID: 9, plans: [plan] }] } as unknown as ProgramsData;
        expect(findPlan(progs, 1)).toBe(plan);
        expect(findPlan(progs, 2)).toBeUndefined();
        expect(findPlan(undefined, 1)).toBeUndefined();
    });
});
