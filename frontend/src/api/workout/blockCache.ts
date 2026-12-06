import type { BlockType, ExerciseGroup, LogBlock, WorkoutLogsPreviousResponse } from "~/api/workout/api";
import { groupMatches } from "~/api/workout/setsCache";
import type { Cardio, Exercise, LoggedExercise } from "~/types/workout";

type Day = WorkoutLogsPreviousResponse;

export type BlockDoneVars = { date: string; blockId: number; done: boolean; at: string };
export type BlockSkipVars = { date: string; blockId: number; skipped?: boolean; skippedExerciseIds?: number[]; at: string };
export type BlockSkips = Pick<LogBlock, "skipped_at" | "skipped_exercise_ids">;
export type BlockMobilityVars = { date: string; blockId: number; checked: string[] };
export type BlockCardioVars = { date: string; blockId: number; minutes: number; type?: string; notes?: string };
export type BlockExerciseVars = { date: string; blockId: number; exerciseId: number; exercise?: Exercise };

export type SavedLogBlock = Omit<LogBlock, "exercises" | "planned_cardio" | "cardio">;

export function findBlock(day: Day | undefined, blockId: number): LogBlock | undefined {
    return day?.blocks?.find((b) => b.id === blockId);
}

export function withBlock(day: Day, blockId: number, fn: (b: LogBlock) => LogBlock): Day {
    const blocks = day.blocks ?? [];
    const i = blocks.findIndex((b) => b.id === blockId);
    if (i < 0) return day;
    const next = fn(blocks[i]);
    if (next === blocks[i]) return day;
    const out = [...blocks];
    out[i] = next;
    return { ...day, blocks: out };
}

export function setBlockDone(day: Day, v: BlockDoneVars): Day {
    return withBlock(day, v.blockId, (b) => {
        const done_at = v.done ? (b.done_at ?? v.at) : null;
        return done_at === b.done_at ? b : { ...b, done_at };
    });
}

export function withBlockDoneAt(day: Day, blockId: number, done_at: string | null): Day {
    return withBlock(day, blockId, (b) => (b.done_at === done_at ? b : { ...b, done_at }));
}

export function setBlockSkips(day: Day, v: BlockSkipVars): Day {
    return withBlock(day, v.blockId, (b) => ({
        ...b,
        ...(v.skipped !== undefined ? { skipped_at: v.skipped ? (b.skipped_at ?? v.at) : null } : {}),
        ...(v.skippedExerciseIds !== undefined ? { skipped_exercise_ids: v.skippedExerciseIds } : {}),
    }));
}

export const blockSkips = (b: LogBlock | undefined): BlockSkips => ({
    skipped_at: b?.skipped_at ?? null,
    skipped_exercise_ids: b?.skipped_exercise_ids ?? [],
});

export function withBlockSkips(day: Day, blockId: number, skips: BlockSkips): Day {
    return withBlock(day, blockId, (b) => ({ ...b, ...skips }));
}

export function setBlockMobility(day: Day, v: BlockMobilityVars): Day {
    return withBlock(day, v.blockId, (b) => ({ ...b, mobility_checked: v.checked }));
}

export function withBlockMobility(day: Day, blockId: number, checked: string[] | undefined): Day {
    return withBlock(day, blockId, (b) => ({ ...b, mobility_checked: checked ?? [] }));
}

export function applySavedBlock(day: Day, saved: SavedLogBlock): Day {
    return withBlock(day, saved.id, (b) => ({ ...b, ...saved, exercises: b.exercises, planned_cardio: b.planned_cardio, cardio: b.cardio }));
}

/** Empty/omitted `type` keeps the logged or planned type, like the server. */
export function setBlockCardio(day: Day, v: BlockCardioVars): Day {
    return withBlock(day, v.blockId, (b) => {
        const prev = b.cardio;
        const at = new Date().toISOString();
        const next: Cardio = {
            ID: prev?.ID ?? 0,
            workout_log_id: prev?.workout_log_id ?? b.workout_log_id,
            log_block_id: b.id,
            minutes: v.minutes,
            type: v.type ? v.type : (prev?.type || b.planned_cardio?.type || "Cardio"),
            notes: v.notes !== undefined ? v.notes : (prev?.notes ?? ""),
            created_at: prev?.created_at ?? at,
            updated_at: prev?.updated_at ?? at,
        };
        return { ...b, cardio: next };
    });
}

export function withBlockCardio(day: Day, blockId: number, cardio: Cardio | null | undefined): Day {
    return withBlock(day, blockId, (b) => ({ ...b, cardio: cardio ?? null }));
}

function emptyLogged(block: LogBlock, exercise: Exercise): LoggedExercise {
    const at = new Date().toISOString();
    return {
        ID: 0,
        workout_log_id: block.workout_log_id,
        log_block_id: block.id,
        exercise_id: exercise.ID,
        exercise,
        sets: [],
        notes: "",
        created_at: at,
        updated_at: at,
    };
}

export function addBlockExercise(day: Day, v: BlockExerciseVars): Day {
    if (!v.exercise) return day;
    const exercise = v.exercise;
    return withBlock(day, v.blockId, (b) => {
        const groups = b.exercises ?? [];
        const existing = groups.find((g) => groupMatches(g, v.exerciseId));
        if (existing?.logged) return b;
        if (existing) {
            return { ...b, exercises: groups.map((g) => (g === existing ? { ...g, logged: emptyLogged(b, exercise) } : g)) };
        }
        return { ...b, exercises: [...groups, { logged: emptyLogged(b, exercise) }] };
    });
}

/**
 * Server answer for add: the saved row replaces the temporary one. With `keepSets` (a first set
 * logged right after the add is still pending) the cached sets stay.
 */
export function applyAddedBlockExercise(day: Day, v: BlockExerciseVars, logged: LoggedExercise, keepSets = false): Day {
    return withBlock(day, v.blockId, (b) => {
        const groups = b.exercises ?? [];
        const i = groups.findIndex((g) => groupMatches(g, v.exerciseId));
        if (i < 0) return { ...b, exercises: [...groups, { logged }] };
        const cached = groups[i].logged;
        const next = keepSets && cached ? { ...logged, sets: cached.sets } : logged;
        const exercises = [...groups];
        exercises[i] = { ...groups[i], logged: next };
        return { ...b, exercises };
    });
}

export function removeBlockExercise(day: Day, v: Pick<BlockExerciseVars, "blockId" | "exerciseId">): Day {
    return withBlock(day, v.blockId, (b) => {
        const groups = b.exercises ?? [];
        const i = groups.findIndex((g) => groupMatches(g, v.exerciseId));
        if (i < 0 || !groups[i].logged) return b;
        const exercises = [...groups];
        if (groups[i].planned) {
            const { logged: _drop, ...rest } = groups[i];
            exercises[i] = rest;
        } else {
            exercises.splice(i, 1);
        }
        return { ...b, exercises };
    });
}

export function revertAddedBlockExercise(day: Day, snapshot: Day, v: BlockExerciseVars): Day {
    const before = findBlock(snapshot, v.blockId)?.exercises?.find((g) => groupMatches(g, v.exerciseId));
    return before?.logged ? day : removeBlockExercise(day, v);
}

export function restoreBlockExercise(cur: Day, snapshot: Day, v: Pick<BlockExerciseVars, "blockId" | "exerciseId">): Day {
    const snapGroups = findBlock(snapshot, v.blockId)?.exercises ?? [];
    const si = snapGroups.findIndex((g) => groupMatches(g, v.exerciseId));
    if (si < 0) return cur;
    return withBlock(cur, v.blockId, (b) => {
        const groups = b.exercises ?? [];
        const i = groups.findIndex((g) => groupMatches(g, v.exerciseId));
        const exercises = [...groups];
        if (i >= 0) exercises[i] = { ...groups[i], logged: snapGroups[si].logged };
        else exercises.splice(Math.min(si, exercises.length), 0, snapGroups[si] as ExerciseGroup);
        return { ...b, exercises };
    });
}

export type AddLogBlockVars = { date: string; type: BlockType };
export type BlockMobilityItemsVars = { date: string; blockId: number; items: string[] };

export function appendLogBlock(day: Day, block: SavedLogBlock): Day {
    const blocks = day.blocks ?? [];
    if (blocks.some((b) => b.id === block.id)) return day;
    return { ...day, blocks: [...blocks, { ...block, exercises: [], cardio: null }] };
}

export function setBlockMobilityItems(day: Day, v: BlockMobilityItemsVars): Day {
    return withBlock(day, v.blockId, (b) => {
        const listed = new Set(v.items);
        return { ...b, mobility_items: v.items, mobility_checked: (b.mobility_checked ?? []).filter((c) => listed.has(c)) };
    });
}
