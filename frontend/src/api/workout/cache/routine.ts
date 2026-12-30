import type { Exercise, Frequency, PlanBlock, WorkoutPlan, WorkoutProgram } from "~/api/workout/types";

/**
 * Pure cache patches for routine (workout plan) edits, applied to the cached
 * `GET /workout/programs` response. Each has a matching `revert*` used when another mutation also
 * patched the entry and a snapshot restore would wipe its change.
 */
export type ProgramsData = { programs: WorkoutProgram[] };

/** Days a routine is on. Older rows only have `day_of_week`. */
function daysOf(p: WorkoutPlan): number[] {
    if (p.assigned_days?.length) return p.assigned_days;
    return p.day_of_week === null || p.day_of_week === undefined ? [] : [p.day_of_week];
}

function withDays(p: WorkoutPlan, days: number[]): WorkoutPlan {
    const sorted = [...new Set(days)].sort((a, b) => a - b);
    return { ...p, assigned_days: sorted, day_of_week: sorted[0] ?? null };
}

function mapPlans(data: ProgramsData, fn: (p: WorkoutPlan, program: WorkoutProgram) => WorkoutPlan): ProgramsData {
    return { ...data, programs: data.programs.map((prog) => ({ ...prog, plans: prog.plans.map((p) => fn(p, prog)) })) };
}

export function patchRoutine(data: ProgramsData, planId: number, patch: (p: WorkoutPlan) => WorkoutPlan): ProgramsData {
    return mapPlans(data, (p) => (p.ID === planId ? patch(p) : p));
}

export function removeProgram(data: ProgramsData, programId: number): ProgramsData {
    return { ...data, programs: data.programs.filter((prog) => prog.ID !== programId) };
}

export function assignDay(data: ProgramsData, planId: number, dow: number): ProgramsData {
    return patchRoutine(data, planId, (p) =>
        daysOf(p).includes(dow)
            ? p
            : { ...withDays(p, [...daysOf(p), dow]), assigned_at: { ...p.assigned_at, [dow]: new Date().toISOString() } },
    );
}

export function moveDay(data: ProgramsData, planId: number, from: number, to: number): ProgramsData {
    return unassignDay(assignDay(data, planId, to), planId, from);
}

export function unassignDay(data: ProgramsData, planId: number, dow: number): ProgramsData {
    return patchRoutine(data, planId, (p) => withDays(p, daysOf(p).filter((d) => d !== dow)));
}

/** Copy `fields` of the routines `ids` from `snapshot` into `current` (leaves everything else alone). */
export function restoreFields(
    current: ProgramsData,
    snapshot: ProgramsData,
    ids: number[],
    fields: (keyof WorkoutPlan)[],
): ProgramsData {
    const before = new Map(snapshot.programs.flatMap((prog) => prog.plans).map((p) => [p.ID, p]));
    return mapPlans(current, (p) => {
        const old = before.get(p.ID);
        if (!old || !ids.includes(p.ID)) return p;
        const next = { ...p } as Record<string, unknown>;
        for (const f of fields) next[f] = old[f];
        return next as unknown as WorkoutPlan;
    });
}

export const ASSIGN_FIELDS: (keyof WorkoutPlan)[] = ["assigned_days", "day_of_week", "assigned_at"];

/** Sets the blocks and rebuilds `exercises` from the lifts blocks, in block order. */
export function withBlocks(p: WorkoutPlan, blocks: PlanBlock[]): WorkoutPlan {
    const ordered = blocks.map((b, position) => (b.position === position ? b : { ...b, position }));
    return { ...p, blocks: ordered, exercises: ordered.flatMap((b) => (b.type === "lifts" ? (b.exercises ?? []) : [])) };
}

function mapBlock(p: WorkoutPlan, blockId: number, fn: (b: PlanBlock) => PlanBlock): WorkoutPlan {
    return withBlocks(p, (p.blocks ?? []).map((b) => (b.id === blockId ? fn(b) : b)));
}

export function updateBlock(p: WorkoutPlan, blockId: number, patch: Partial<PlanBlock>): WorkoutPlan {
    return mapBlock(p, blockId, (b) => ({ ...b, ...patch }));
}

export function setBlockExerciseFrequency(p: WorkoutPlan, blockId: number, exerciseId: number, frequency: Frequency): WorkoutPlan {
    return mapBlock(p, blockId, (b) => ({
        ...b,
        exercises: (b.exercises ?? []).map((e) => (e.ID === exerciseId ? { ...e, frequency } : e)),
    }));
}

export function removeBlock(p: WorkoutPlan, blockId: number): WorkoutPlan {
    return withBlocks(p, (p.blocks ?? []).filter((b) => b.id !== blockId));
}

/** Puts `block` at its `position` (past the end appends). No-op if a block with its id is there. */
export function insertBlock(p: WorkoutPlan, block: PlanBlock): WorkoutPlan {
    const blocks = [...(p.blocks ?? [])];
    if (blocks.some((b) => b.id === block.id)) return p;
    blocks.splice(Math.min(Math.max(block.position, 0), blocks.length), 0, block);
    return withBlocks(p, blocks);
}

/** Ids not in the plan are ignored; blocks not listed are dropped (the request replaces the order). */
export function reorderBlocks(p: WorkoutPlan, blockIds: number[]): WorkoutPlan {
    const blocks = p.blocks ?? [];
    return withBlocks(p, blockIds.flatMap((id) => blocks.filter((b) => b.id === id)));
}

/** At `index` (default the end). No-op if the exercise is anywhere in the plan, as the backend refuses it. */
export function addBlockExercise(p: WorkoutPlan, blockId: number, exercise: Exercise, index?: number): WorkoutPlan {
    if ((p.blocks ?? []).some((b) => b.exercises?.some((e) => e.ID === exercise.ID))) return p;
    return mapBlock(p, blockId, (b) => {
        const exercises = [...(b.exercises ?? [])];
        exercises.splice(index ?? exercises.length, 0, exercise);
        return { ...b, exercises };
    });
}

export function removeBlockExercise(p: WorkoutPlan, blockId: number, exerciseId: number): WorkoutPlan {
    return mapBlock(p, blockId, (b) => ({ ...b, exercises: (b.exercises ?? []).filter((e) => e.ID !== exerciseId) }));
}

export function reorderBlockExercises(p: WorkoutPlan, blockId: number, exerciseIds: number[]): WorkoutPlan {
    return mapBlock(p, blockId, (b) => {
        const exercises = b.exercises ?? [];
        return { ...b, exercises: exerciseIds.flatMap((id) => exercises.filter((e) => e.ID === id)) };
    });
}

export const BLOCK_FIELDS: (keyof WorkoutPlan)[] = ["blocks", "exercises"];

export function findPlan(data: ProgramsData | undefined, planId: number): WorkoutPlan | undefined {
    return data?.programs.flatMap((prog) => prog.plans).find((p) => p.ID === planId);
}
