import * as endpoints from "~/api/workout/endpoints";
import { type CachePatch, useOptimisticMutation, useServerMutation } from "~/api/optimistic";
import { workoutKeys } from "~/api/workout/keys";
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { getApiErrorMessage } from "~/api/httpError";
import {
    addBlockExercise,
    ASSIGN_FIELDS,
    assignDay,
    BLOCK_FIELDS,
    findPlan,
    insertBlock,
    moveDay,
    patchRoutine,
    type ProgramsData,
    removeBlock,
    removeBlockExercise,
    removeProgram,
    reorderBlockExercises,
    setBlockExerciseFrequency,
    reorderBlocks,
    restoreFields,
    unassignDay,
    updateBlock,
} from "~/api/workout/cache/routine";
import { searchListKeys } from "~/api/search/keys";
import type {
    CreatePlanBlockBody,
    Exercise,
    ExerciseInput,
    ExerciseSettings,
    Frequency,
    PlanBlockConfig,
    PlanSchedule,
    WorkoutPlan,
} from "~/api/workout/types";
import { keepOwner } from "~/api/owner";
import { CALLER_TOASTS } from "~/api/queryClient";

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
            endpoints.renamePlan(planId, name),
        optimistic: (v) => [routinePatch(v, (p) => ({ ...p, name: v.name }), ["name"])],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t rename the routine",
    });
}

const SCHEDULE_FIELDS: (keyof WorkoutPlan)[] = ["schedule_kind", "schedule_every", "schedule_anchor"];

export function useSetRoutineSchedule() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "setRoutineSchedule"],
        mutationFn: ({ planId, schedule }: { planId: number; schedule: PlanSchedule }) =>
            endpoints.setPlanSchedule(planId, schedule),
        optimistic: (v) => [
            routinePatch(
                v,
                (p) => ({ ...p, schedule_kind: v.schedule.kind, schedule_every: v.schedule.every, schedule_anchor: v.schedule.anchor }),
                SCHEDULE_FIELDS,
            ),
        ],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t change how often the routine runs",
    });
}

/** Soft delete: the backend keeps the routine so `useRestoreRoutine` can undo it. Waits for the server. */
export function useDeleteRoutine() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "deleteRoutine"],
        mutationFn: (planId: number) => endpoints.deletePlan(planId),
        invalidate: settleKeys,
        errorMessage: false,
    });
}

export function useRestoreRoutine() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "restoreRoutine"],
        mutationFn: (planId: number) => endpoints.restorePlan(planId),
        invalidate: settleKeys,
        errorMessage: false,
    });
}

export type CreateBlockVars = CreatePlanBlockBody & { planId: number };

/** Waits for the server (the block needs its id before it can be edited), then inserts it into the cache. */
export function useCreatePlanBlock() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "createPlanBlock"],
        mutationFn: ({ planId, ...body }: CreateBlockVars) =>
            endpoints.createPlanBlock(planId, body),
        reconcile: (data, v, qc) => {
            const block = data.plan.blocks?.find((b) => b.id === data.block.id) ?? data.block;
            qc.setQueryData<ProgramsData>(PROGRAMS, (old) => old && patchRoutine(old, v.planId, (p) => insertBlock(p, block)));
        },
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t add the block",
    });
}

type UpdateBlockVars = PlanBlockConfig & { planId: number; blockId: number };

export function useUpdatePlanBlock() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "updatePlanBlock"],
        mutationFn: ({ planId, blockId, ...body }: UpdateBlockVars) =>
            endpoints.updatePlanBlock(planId, blockId, body),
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

type ExerciseFrequencyVars = { planId: number; blockId: number; exerciseId: number; frequency: Frequency };

export function useSetPlanExerciseFrequency() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "setPlanExerciseFrequency"],
        mutationFn: ({ planId, blockId, exerciseId, frequency }: ExerciseFrequencyVars) =>
            endpoints.setPlanExerciseFrequency(planId, blockId, exerciseId, frequency),
        optimistic: (v) => [
            routinePatch(v, (p, x) => setBlockExerciseFrequency(p, x.blockId, x.exerciseId, x.frequency), BLOCK_FIELDS),
        ],
        invalidate: settleKeys,
        scope,
        errorMessage: () => "Couldn’t change how often the exercise comes up",
    });
}

export function useDeletePlanBlock() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "deletePlanBlock"],
        mutationFn: ({ planId, blockId }: { planId: number; blockId: number }) =>
            endpoints.deletePlanBlock(planId, blockId),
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
            endpoints.reorderPlanBlocks(planId, blockIds),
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
            endpoints.reorderPlanBlockExercises(planId, blockId, exerciseIds),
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
            endpoints.removePlanBlockExercise(planId, blockId, exerciseId),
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
            const asOwner = keepOwner();
            try {
                await endpoints.addPlanBlockExercise(planId, blockId, exercise.ID);
            } catch (err) {
                if (!/already in plan/i.test(getApiErrorMessage(err, ""))) throw err;
            }
            if (index === undefined) return;
            const block = findPlan(qc.getQueryData<ProgramsData>(PROGRAMS), planId)?.blocks?.find((b) => b.id === blockId);
            const order = block?.exercises?.map((e) => e.ID);
            if (order) await asOwner(() => endpoints.reorderPlanBlockExercises(planId, blockId, order));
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
type MoveDayVars = { planId: number; fromDay: number; toDay: number };

export function useAssignPlanDay() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "assignPlanDay"],
        mutationFn: ({ planId, dayOfWeek }: DayVars) =>
            endpoints.assignPlanDay(planId, dayOfWeek),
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

/** One write, so a failure leaves the routine on the day it came from. */
export function useMovePlanDay() {
    return useOptimisticMutation({
        mutationKey: ["workout", "mutations", "movePlanDay"],
        mutationFn: ({ planId, fromDay, toDay }: MoveDayVars) => endpoints.assignPlanDay(planId, toDay, fromDay),
        optimistic: () => [
            {
                queryKey: PROGRAMS,
                apply: (old: ProgramsData, x: MoveDayVars) => moveDay(old, x.planId, x.fromDay, x.toDay),
                revert: (cur: ProgramsData, x: MoveDayVars, snap: ProgramsData) =>
                    restoreFields(cur, snap, [x.planId], ASSIGN_FIELDS),
            } satisfies CachePatch<MoveDayVars, ProgramsData>,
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
            endpoints.unassignPlanDay(planId, dayOfWeek),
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

/** Everything that embeds or lists exercises: library lists, search pickers, routines, today's day. */
export function exerciseKeys() {
    return [workoutKeys.exercises.all, searchListKeys.all, PROGRAMS, workoutKeys.plans.all, workoutKeys.days.all];
}

/** Unique names fail often, so this waits for the server; callers show the error inline. */
export function useCreateExercise() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "createExercise"],
        mutationFn: (input: ExerciseInput) => endpoints.createExercise(input),
        invalidate: exerciseKeys,
        errorMessage: false,
    });
}

export type ExerciseSettingsInput = ExerciseSettings & { id: number };

export function useSaveExerciseSettings() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "saveExerciseSettings"],
        mutationFn: ({ id, ...settings }: ExerciseSettingsInput) => endpoints.saveExerciseSettings(id, settings),
        invalidate: exerciseKeys,
        errorMessage: false,
    });
}

export function useUpdateExercise() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "updateExercise"],
        mutationFn: ({ id, ...input }: ExerciseInput & { id: number }) => endpoints.updateExercise(id, input),
        invalidate: exerciseKeys,
        errorMessage: false,
    });
}

function invalidateWorkoutPrograms(queryClient: ReturnType<typeof useQueryClient>) {
    queryClient.invalidateQueries({ queryKey: workoutKeys.programs });
    queryClient.invalidateQueries({ queryKey: workoutKeys.plans.all });
}

export function useCreateWorkoutProgram() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: (name: string) => endpoints.createWorkoutProgram(name),
        onSuccess: () => invalidateWorkoutPrograms(queryClient),
    });
}

export function useRenameWorkoutProgram() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: ({ id, name }: { id: number; name: string }) => endpoints.renameWorkoutProgram(id, name),
        onSuccess: () => invalidateWorkoutPrograms(queryClient),
    });
}

export function useDeleteWorkoutProgram() {
    return useServerMutation({
        mutationKey: ["workout", "mutations", "deleteWorkoutProgram"],
        mutationFn: (id: number) => endpoints.deleteWorkoutProgram(id),
        reconcile: (_data, id, qc) => {
            qc.setQueryData<ProgramsData>(PROGRAMS, (old) => old && removeProgram(old, id));
        },
        invalidate: settleKeys,
        errorMessage: false,
    });
}

export function useActivateWorkoutProgram() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: (id: number) => endpoints.activateWorkoutProgram(id),
        onSuccess: () => {
            invalidateWorkoutPrograms(queryClient);
            queryClient.invalidateQueries({ queryKey: workoutKeys.days.all });
        },
    });
}

export function useCreateWorkoutPlan() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: ({ programId, name, dayOfWeek }: { programId: number; name: string; dayOfWeek: number | null }) =>
            endpoints.createWorkoutPlan(programId, name, dayOfWeek),
        onSuccess: () => {
            invalidateWorkoutPrograms(queryClient);
            void queryClient.invalidateQueries({ queryKey: workoutKeys.days.all });
        },
    });
}
