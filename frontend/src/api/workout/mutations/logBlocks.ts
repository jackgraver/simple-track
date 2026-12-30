import { useQueryClient } from '@tanstack/vue-query';
import { httpStatus } from '~/api/httpError';
import * as endpoints from '~/api/workout/endpoints';
import { useOptimisticMutation, useServerMutation } from '~/api/optimistic';
import type { Cardio, LoggedExercise, WorkoutLogsPreviousResponse } from '~/api/workout/types';
import {
    addBlockExercise,
    type AddLogBlockVars,
    appendLogBlock,
    applyAddedBlockExercise,
    applySavedBlock,
    type BlockCardioVars,
    type BlockDoneVars,
    type BlockExerciseVars,
    type BlockMobilityItemsVars,
    type BlockMobilityVars,
    blockSkips,
    type BlockSkips,
    type BlockSkipVars,
    findBlock,
    removeBlockExercise,
    restoreBlockExercise,
    revertAddedBlockExercise,
    type SavedLogBlock,
    setBlockCardio,
    setBlockDone,
    setBlockMobility,
    setBlockMobilityItems,
    setBlockSkips,
    withBlock,
    withBlockCardio,
    withBlockDoneAt,
    withBlockMobility,
    withBlockSkips,
} from '~/api/workout/cache/block';
import { workoutKeys } from '~/api/workout/keys';
import { setsScope } from '~/api/workout/mutations/sets';
import { upsertChain } from '~/api/workout/upsertChain';
import type { Ymd } from '~/utils/day';

type Day = WorkoutLogsPreviousResponse;

const activityKeys = () => [workoutKeys.activity.all];
const chainOf = (v: { date: Ymd; blockId: number }) => `${v.date}:${v.blockId}`;

export function useSetLogBlockDone() {
    const qc = useQueryClient();
    const key = workoutKeys.mutations.blockDone();
    const chain = upsertChain<string | null, BlockDoneVars>(qc, key, chainOf);
    return useOptimisticMutation<BlockDoneVars, SavedLogBlock>({
        mutationKey: key,
        mutationFn: (v) => endpoints.patchLogBlock(v.blockId, { done: v.done }),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day) => setBlockDone(day, v),
                revert: (day: Day, vars, snapshot: Day) => {
                    const r = chain.rollback(vars, findBlock(snapshot, v.blockId)?.done_at ?? null);
                    return r.keep ? day : withBlockDoneAt(day, v.blockId, r.value);
                },
                alwaysRevert: true,
            },
        ],
        reconcile: (block, v, client, { siblingsPending }) => {
            chain.confirmed(v, block.done_at);
            const dayKey = workoutKeys.days.day(v.date);
            if (siblingsPending(dayKey) > 0) return;
            client.setQueryData<Day>(dayKey, (day) => (day ? applySavedBlock(day, block) : day));
        },
        scope: (v) => ({ id: `block-done:${chainOf(v)}` }),
        errorMessage: () => 'Couldn’t save the block',
        retry: 2,
        queryClient: qc,
    });
}

export function useSetLogBlockSkips() {
    const qc = useQueryClient();
    const key = workoutKeys.mutations.blockSkip();
    const chain = upsertChain<BlockSkips, BlockSkipVars>(qc, key, chainOf);
    return useOptimisticMutation<BlockSkipVars, SavedLogBlock>({
        mutationKey: key,
        mutationFn: (v) =>
            endpoints.patchLogBlock(v.blockId, {
                ...(v.skipped !== undefined ? { skipped: v.skipped } : {}),
                ...(v.skippedExerciseIds !== undefined ? { skipped_exercise_ids: v.skippedExerciseIds } : {}),
            }),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day) => setBlockSkips(day, v),
                revert: (day: Day, vars, snapshot: Day) => {
                    const r = chain.rollback(vars, blockSkips(findBlock(snapshot, v.blockId)));
                    return r.keep ? day : withBlockSkips(day, v.blockId, r.value);
                },
                alwaysRevert: true,
            },
        ],
        reconcile: (block, v, client, { siblingsPending }) => {
            chain.confirmed(v, blockSkips(block as never));
            const dayKey = workoutKeys.days.day(v.date);
            if (siblingsPending(dayKey) > 0) return;
            client.setQueryData<Day>(dayKey, (day) => (day ? withBlockSkips(day, v.blockId, blockSkips(block as never)) : day));
        },
        scope: (v) => ({ id: `block-skip:${chainOf(v)}` }),
        errorMessage: () => 'Couldn’t save the skip',
        retry: 2,
        queryClient: qc,
    });
}

export function useSetLogBlockMobility() {
    const qc = useQueryClient();
    const key = workoutKeys.mutations.blockMobility();
    const chain = upsertChain<string[] | undefined, BlockMobilityVars>(qc, key, chainOf);
    return useOptimisticMutation<BlockMobilityVars, SavedLogBlock>({
        mutationKey: key,
        mutationFn: (v) => endpoints.setLogBlockMobility(v.blockId, v.checked),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day) => setBlockMobility(day, v),
                revert: (day: Day, vars, snapshot: Day) => {
                    const r = chain.rollback(vars, findBlock(snapshot, v.blockId)?.mobility_checked);
                    return r.keep ? day : withBlockMobility(day, v.blockId, r.value);
                },
                alwaysRevert: true,
            },
        ],
        reconcile: (block, v, client, { siblingsPending }) => {
            chain.confirmed(v, block.mobility_checked);
            const dayKey = workoutKeys.days.day(v.date);
            if (siblingsPending(dayKey) > 0) return;
            client.setQueryData<Day>(dayKey, (day) =>
                day ? withBlock(day, v.blockId, (b) => ({ ...b, mobility_checked: block.mobility_checked ?? [] })) : day,
            );
        },
        invalidate: () => activityKeys(),
        scope: (v) => ({ id: `block-mobility:${chainOf(v)}` }),
        errorMessage: () => 'Couldn’t save mobility',
        retry: 2,
        queryClient: qc,
    });
}

export function useUpsertLogBlockCardio() {
    const qc = useQueryClient();
    const key = workoutKeys.mutations.blockCardio();
    const chain = upsertChain<Cardio | null | undefined, BlockCardioVars>(qc, key, chainOf);
    return useOptimisticMutation<BlockCardioVars, Cardio>({
        mutationKey: key,
        mutationFn: (v) =>
            endpoints.upsertLogBlockCardio(v.blockId, {
                minutes: v.minutes,
                ...(v.type ? { type: v.type } : {}),
                ...(v.notes !== undefined ? { notes: v.notes } : {}),
            }),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day) => setBlockCardio(day, v),
                revert: (day: Day, vars, snapshot: Day) => {
                    const r = chain.rollback(vars, findBlock(snapshot, v.blockId)?.cardio);
                    return r.keep ? day : withBlockCardio(day, v.blockId, r.value);
                },
                alwaysRevert: true,
            },
        ],
        reconcile: (cardio, v, client, { siblingsPending }) => {
            chain.confirmed(v, cardio);
            const dayKey = workoutKeys.days.day(v.date);
            if (siblingsPending(dayKey) > 0) return;
            client.setQueryData<Day>(dayKey, (day) => (day ? withBlockCardio(day, v.blockId, cardio) : day));
        },
        invalidate: () => activityKeys(),
        scope: (v) => ({ id: `block-cardio:${chainOf(v)}` }),
        errorMessage: () => 'Couldn’t save cardio',
        retry: 2,
        queryClient: qc,
    });
}

/** Shares the exercise's set scope, so a first set logged right away can't overtake the add. */
export function useAddExerciseToLogBlock() {
    const qc = useQueryClient();
    return useOptimisticMutation<BlockExerciseVars, LoggedExercise>({
        mutationKey: workoutKeys.mutations.blockAddExercise(),
        mutationFn: (v) => endpoints.addLogBlockExercise(v.blockId, v.exerciseId),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day, vars: BlockExerciseVars) => addBlockExercise(day, vars),
                revert: (day: Day, vars: BlockExerciseVars, snapshot: Day) => revertAddedBlockExercise(day, snapshot, vars),
            },
        ],
        reconcile: (logged, v, client, { siblingsPending }) => {
            const dayKey = workoutKeys.days.day(v.date);
            const keepSets = siblingsPending(dayKey) > 0;
            client.setQueryData<Day>(dayKey, (day) => (day ? applyAddedBlockExercise(day, v, logged, keepSets) : day));
        },
        invalidate: (v) => [workoutKeys.days.day(v.date), ...activityKeys()],
        scope: (v) => setsScope({ date: v.date, exercise_id: v.exerciseId }),
        errorMessage: () => 'Couldn’t add the exercise',
        queryClient: qc,
    });
}

/** A 404 (nothing logged in that block) counts as success. */
export function useRemoveExerciseFromLogBlock() {
    const qc = useQueryClient();
    return useOptimisticMutation<BlockExerciseVars, { success?: boolean }>({
        mutationKey: workoutKeys.mutations.blockRemoveExercise(),
        mutationFn: async (v) => {
            try {
                return await endpoints.removeLogBlockExercise(v.blockId, v.exerciseId);
            } catch (err) {
                if (httpStatus(err) === 404) return { success: true };
                throw err;
            }
        },
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day, vars: BlockExerciseVars) => removeBlockExercise(day, vars),
                revert: (day: Day, vars: BlockExerciseVars, snapshot: Day) => restoreBlockExercise(day, snapshot, vars),
            },
        ],
        invalidate: (v) => [workoutKeys.days.day(v.date), ...activityKeys()],
        scope: (v) => setsScope({ date: v.date, exercise_id: v.exerciseId }),
        errorMessage: () => 'Couldn’t remove the exercise',
        retry: 1,
        queryClient: qc,
    });
}

export function useAddLogBlock() {
    const qc = useQueryClient();
    return useServerMutation<AddLogBlockVars, SavedLogBlock>({
        mutationKey: workoutKeys.mutations.blockAdd(),
        mutationFn: (v) => endpoints.addLogBlock(v.date, v.type),
        reconcile: (block, v, client) => {
            client.setQueryData<Day>(workoutKeys.days.day(v.date), (day) => (day ? appendLogBlock(day, block) : day));
        },
        invalidate: (v) => [workoutKeys.days.day(v.date)],
        errorMessage: () => 'Couldn’t add the block',
        queryClient: qc,
    });
}

export function useSetLogBlockMobilityItems() {
    const qc = useQueryClient();
    return useOptimisticMutation<BlockMobilityItemsVars, SavedLogBlock>({
        mutationKey: workoutKeys.mutations.blockMobilityItems(),
        mutationFn: (v) => endpoints.patchLogBlock(v.blockId, { mobility_items: v.items }),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day) => setBlockMobilityItems(day, v),
            },
        ],
        reconcile: (block, v, client, { siblingsPending }) => {
            const dayKey = workoutKeys.days.day(v.date);
            if (siblingsPending(dayKey) > 0) return;
            client.setQueryData<Day>(dayKey, (day) => (day ? applySavedBlock(day, block) : day));
        },
        scope: (v) => ({ id: `block-mobility:${chainOf(v)}` }),
        errorMessage: () => 'Couldn’t save the moves',
        retry: 2,
        queryClient: qc,
    });
}
