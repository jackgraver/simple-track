import { apiDELETE, apiPATCH, apiPOST, apiPUT } from "~/api/client";
import { useOptimisticMutation, useServerMutation, type CachePatch } from "~/api/optimistic";
import { workoutKeys } from "~/api/workout/keys";
import { useQueryClient } from "@tanstack/vue-query";
import { getApiErrorMessage } from "~/api/httpError";
import {
    ASSIGN_FIELDS,
    BLOCK_FIELDS,
    addBlockExercise,
    assignDay,
    findPlan,
    insertBlock,
    patchRoutine,
    removeBlock,
    removeBlockExercise,
    reorderBlockExercises,
    reorderBlocks,
    restoreFields,
    unassignDay,
    updateBlock,
    type ProgramsData,
} from "~/api/workout/routinePatches";
import { searchListKeys } from "~/shared/searchListKeys";
import type { BlockType, Exercise, ExerciseLoadType, MachineSetting, PlanBlock, WorkoutPlan } from "~/types/workout";

/**
 * Mutations for routines (a `WorkoutPlan` inside a program) and the exercises they hold.
 *
 * Optimistic edits patch the programs cache (`workoutKeys.programs`), roll back on error and
 * invalidate on settle. Routine edits change what today's workout is built from, so every settle
 * refreshes programs, the plans list and the day views (`days.all`). Requests for one routine are
 * serialised (`scope`) so rapid taps reach the server in order.
 */

const PROGRAMS = workoutKeys.programs;
const settleKeys = () => [PROGRAMS, workoutKeys.plans.all, workoutKeys.days.all];
const scope = (v: { planId: number }) => ({ id: `routine:${v.planId}` });

/** A patch of one routine in the programs cache whose revert restores `fields` from the snapshot. */
function routinePatch<V extends { planId: number }>(
    _vars: V,
    patch: (p: WorkoutPlan, v: V) => WorkoutPlan,
    fields: (keyof WorkoutPlan)[],
): CachePatch<V, ProgramsData> {
    return {
        queryKey: PROGRAMS,
        apply: (old, v) => patchRoutine(old, v.planId, (p) => patch(p, v)),
        revert: (cur, v, snap) => restoreFields(cur, snap, [v.planId], fields),
    };
}

export function useRenameRoutine() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "renameRoutine"],
        mutationFn: ({ planId, name }: { planId: number; name: string }) =>
            apiPATCH<{ plan: WorkoutPlan }>(`/workout/plans/${planId}`, { name }),
        optimistic: (v) => [routinePatch(v, (p) => ({ ...p, name: v.name }), ["name"])],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t rename the routine",
    });
}

/** Soft delete: the backend keeps the routine so `useRestoreRoutine` can undo it. Waits for the server. */
export function useDeleteRoutine() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "deleteRoutine"],
        mutationFn: (planId: number) => apiDELETE(`/workout/plans/${planId}`),
        invalidate: settleKeys,
        errorMessage: false,
    });
}

export function useRestoreRoutine() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "restoreRoutine"],
        mutationFn: (planId: number) => apiPOST<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/restore`),
        invalidate: settleKeys,
        errorMessage: false,
    });
}

type BlockConfig = {
    label?: string;
    mobility_items?: string[];
    cardio_type?: string;
    cardio_minutes?: number;
};

export type CreateBlockVars = BlockConfig & {
    planId: number;
    type: BlockType;
    /** Insert here (0 = first); omitted appends. With `exercise_ids` this recreates a deleted block. */
    position?: number;
    exercise_ids?: number[];
};

/** Waits for the server (the block needs its id before it can be edited), then inserts it into the cache. */
export function useCreatePlanBlock() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "createPlanBlock"],
        mutationFn: ({ planId, ...body }: CreateBlockVars) =>
            apiPOST<{ plan: WorkoutPlan; block: PlanBlock }>(`/workout/plans/${planId}/blocks`, body),
        reconcile: (data, v, qc) => {
            const block = data.plan.blocks?.find((b) => b.id === data.block.id) ?? data.block;
            qc.setQueryData<ProgramsData>(PROGRAMS, (old) => old && patchRoutine(old, v.planId, (p) => insertBlock(p, block)));
        },
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t add the block",
    });
}

type UpdateBlockVars = BlockConfig & { planId: number; blockId: number };

export function useUpdatePlanBlock() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "updatePlanBlock"],
        mutationFn: ({ planId, blockId, ...body }: UpdateBlockVars) =>
            apiPATCH<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/blocks/${blockId}`, body),
        optimistic: (v) => [
            routinePatch(v, (p, x) => {
                const { planId: _p, blockId, ...patch } = x;
                return updateBlock(p, blockId, patch);
            }, BLOCK_FIELDS),
        ],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t save the block",
    });
}

export function useDeletePlanBlock() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "deletePlanBlock"],
        mutationFn: ({ planId, blockId }: { planId: number; blockId: number }) =>
            apiDELETE(`/workout/plans/${planId}/blocks/${blockId}`),
        optimistic: (v) => [routinePatch(v, (p, x) => removeBlock(p, x.blockId), BLOCK_FIELDS)],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t delete the block",
    });
}

export function useReorderPlanBlocks() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "reorderPlanBlocks"],
        mutationFn: ({ planId, blockIds }: { planId: number; blockIds: number[] }) =>
            apiPUT(`/workout/plans/${planId}/blocks/reorder`, { block_ids: blockIds }),
        optimistic: (v) => [routinePatch(v, (p, x) => reorderBlocks(p, x.blockIds), BLOCK_FIELDS)],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t reorder the blocks",
    });
}

export function useReorderBlockExercises() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "reorderBlockExercises"],
        mutationFn: ({ planId, blockId, exerciseIds }: { planId: number; blockId: number; exerciseIds: number[] }) =>
            apiPUT(`/workout/plans/${planId}/blocks/${blockId}/exercises/reorder`, { exercise_ids: exerciseIds }),
        optimistic: (v) => [routinePatch(v, (p, x) => reorderBlockExercises(p, x.blockId, x.exerciseIds), BLOCK_FIELDS)],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t reorder the exercises",
    });
}

export function useRemoveBlockExercise() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "removeBlockExercise"],
        mutationFn: ({ planId, blockId, exerciseId }: { planId: number; blockId: number; exerciseId: number }) =>
            apiDELETE(`/workout/plans/${planId}/blocks/${blockId}/exercises/${exerciseId}`),
        optimistic: (v) => [routinePatch(v, (p, x) => removeBlockExercise(p, x.blockId, x.exerciseId), BLOCK_FIELDS)],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t remove the exercise",
    });
}

type AddExerciseVars = { planId: number; blockId: number; exercise: Exercise; /** Put it back here (Undo of a remove). */ index?: number };

/**
 * Shown at once (the picker has the full row); a failure rolls it back with Retry. The backend
 * appends, so a given `index` is sent as a reorder in the same call. A replay after a lost answer
 * gets "already in plan", which means it worked.
 */
export function useAddBlockExercise() {
    const qc = useQueryClient();
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "addBlockExercise"],
        mutationFn: async ({ planId, blockId, exercise, index }: AddExerciseVars) => {
            try {
                await apiPOST(`/workout/plans/${planId}/blocks/${blockId}/exercises`, { exercise_id: exercise.ID });
            } catch (err) {
                if (!/already in plan/i.test(getApiErrorMessage(err, ""))) throw err;
            }
            if (index === undefined) return;
            const block = findPlan(qc.getQueryData<ProgramsData>(PROGRAMS), planId)?.blocks?.find((b) => b.id === blockId);
            const order = block?.exercises?.map((e) => e.ID);
            if (order) await apiPUT(`/workout/plans/${planId}/blocks/${blockId}/exercises/reorder`, { exercise_ids: order });
        },
        optimistic: () => [
            {
                queryKey: PROGRAMS,
                apply: (old: ProgramsData, x: AddExerciseVars) =>
                    patchRoutine(old, x.planId, (p) => addBlockExercise(p, x.blockId, x.exercise, x.index)),
                revert: (cur: ProgramsData, x: AddExerciseVars) =>
                    patchRoutine(cur, x.planId, (p) => removeBlockExercise(p, x.blockId, x.exercise.ID)),
            } satisfies CachePatch<AddExerciseVars, ProgramsData>,
        ],
        invalidate: settleKeys,
        scope,
        errorMessage: (_e, v) => `Couldn’t add ${v.exercise.name}`,
        queryClient: qc,
    });
}

type DayVars = { planId: number; dayOfWeek: number };

export function useAssignPlanDay() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "assignPlanDay"],
        mutationFn: ({ planId, dayOfWeek }: DayVars) =>
            apiPOST<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/assign-day`, { day_of_week: dayOfWeek }),
        optimistic: () => [
            {
                queryKey: PROGRAMS,
                apply: (old: ProgramsData, x: DayVars) => assignDay(old, x.planId, x.dayOfWeek),
                revert: (cur: ProgramsData, x: DayVars, snap: ProgramsData) =>
                    restoreFields(cur, snap, [x.planId], ASSIGN_FIELDS),
            } satisfies CachePatch<DayVars, ProgramsData>,
        ],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t change the day",
    });
}

export function useUnassignPlanDay() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "unassignPlanDay"],
        mutationFn: ({ planId, dayOfWeek }: DayVars) =>
            apiDELETE<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/assign-day`, { params: { day_of_week: dayOfWeek } }),
        optimistic: () => [
            {
                queryKey: PROGRAMS,
                apply: (old: ProgramsData, x: DayVars) => unassignDay(old, x.planId, x.dayOfWeek),
                revert: (cur: ProgramsData, x: DayVars, snap: ProgramsData) =>
                    restoreFields(cur, snap, [x.planId], ASSIGN_FIELDS),
            } satisfies CachePatch<DayVars, ProgramsData>,
        ],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t change the day",
    });
}

// ── Exercises (library) ─────────────────────────────────────────────────────────────────────────

/** Everything that embeds or lists exercises: library lists, search pickers, routines, today's day. */
export function exerciseKeys() {
    return [workoutKeys.exercises.all, searchListKeys.all, PROGRAMS, workoutKeys.plans.all, workoutKeys.days.all];
}

export type ExerciseInput = {
    name: string;
    rep_rollover: number;
    cues: string;
    load_type?: ExerciseLoadType;
    /** Update only: omitted keeps the current value. */
    unilateral?: boolean;
};

/** Unique names fail often, so this waits for the server; callers show the error inline. */
export function useCreateExercise() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "createExercise"],
        mutationFn: async (input: ExerciseInput) =>
            (await apiPOST<{ exercise: Exercise }>("/workout/exercises", input)).exercise,
        invalidate: exerciseKeys,
        errorMessage: false,
    });
}

/** The caller's own settings for a shared exercise. Omitted fields are left alone; an empty
 *  `machine_settings` clears them, a null weight resets it to the default. */
export type ExerciseSettingsInput = {
    id: number;
    machine_settings?: MachineSetting[];
    base_weight?: number | null;
    weight_step?: number | null;
};

export function useSaveExerciseSettings() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "saveExerciseSettings"],
        mutationFn: async ({ id, ...settings }: ExerciseSettingsInput) =>
            (await apiPUT<{ exercise: Exercise }>(`/workout/exercises/${id}/settings`, settings)).exercise,
        invalidate: exerciseKeys,
        errorMessage: false,
    });
}

export function useUpdateExercise() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "updateExercise"],
        mutationFn: async ({ id, ...input }: ExerciseInput & { id: number }) =>
            (await apiPUT<{ exercise: Exercise }>(`/workout/exercises/${id}`, input)).exercise,
        invalidate: exerciseKeys,
        errorMessage: false,
    });
}
