import type { QueryClient } from "@tanstack/vue-query";
import { getApiErrorMessage } from "~/api/httpError";
import { useOptimisticMutation, useServerMutation } from "~/api/optimistic";
import type { Ymd } from "~/utils/day";
import { removeBlock, upsertBlock } from "./cache";
import { copyTimePlan, createTimeBlock, createTimeCategory, deleteTimeBlock, repeatTimeBlock, undoCopyTimePlan, updateTimeBlock, updateTimeCategory } from "./endpoints";
import { timeKeys, timeMutationKeys } from "./keys";
import type { CopyPair, CopyResult, TimeBlock, TimeBlockInput, TimeCategory, TimeCategoryInput } from "./types";

/** No id creates. */
type Save<T> = { id?: number; payload: T };

export function useSaveTimeCategory() {
    return useServerMutation<Save<TimeCategoryInput>, TimeCategory>({
        mutationKey: timeMutationKeys.saveCategory,
        mutationFn: ({ id, payload }) => (id ? updateTimeCategory(id, payload) : createTimeCategory(payload)),
        reconcile: (saved, _v, qc) =>
            qc.setQueryData<TimeCategory[]>(timeKeys.categories, (old) =>
                old?.some((c) => c.id === saved.id) ? old.map((c) => (c.id === saved.id ? saved : c)) : old && [...old, saved],
            ),
        invalidate: () => [timeKeys.categories],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save the category"),
    });
}

function patchBlocks(qc: QueryClient, patch: (list: TimeBlock[], from: Ymd, to: Ymd) => TimeBlock[]) {
    for (const [key, list] of qc.getQueriesData<TimeBlock[]>({ queryKey: timeKeys.allBlocks })) {
        const [, , from, to] = key as ReturnType<typeof timeKeys.blocks>;
        if (list) qc.setQueryData(key, patch(list, from, to));
    }
}

export function useSaveTimeBlock() {
    return useServerMutation<Save<TimeBlockInput>, TimeBlock>({
        mutationKey: timeMutationKeys.saveBlock,
        mutationFn: ({ id, payload }) => (id ? updateTimeBlock(id, payload) : createTimeBlock(payload)),
        reconcile: (saved, _v, qc) => patchBlocks(qc, (list, from, to) => upsertBlock(list, saved, from, to)),
        invalidate: () => [timeKeys.allBlocks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save that time"),
    });
}

/** A block dragged to new times, shown there at once in the cached list for the days `from` to `to`. One at a time per block, so quick drags land in order. */
export function useMoveTimeBlock() {
    return useOptimisticMutation<{ from: Ymd; to: Ymd; before: TimeBlock; after: TimeBlock }, TimeBlock>({
        mutationKey: timeMutationKeys.moveBlock,
        mutationFn: ({ after: { id, ...payload } }) => updateTimeBlock(id, payload),
        scope: ({ after }) => ({ id: `time:block:${after.id}` }),
        optimistic: ({ from, to }) => [
            {
                queryKey: timeKeys.blocks(from, to),
                apply: (old: TimeBlock[], { after }) => upsertBlock(old, after, from, to),
                revert: (current: TimeBlock[], { before }) => upsertBlock(current, before, from, to),
                alwaysRevert: true,
            },
        ],
        invalidate: () => [timeKeys.allBlocks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't move that block"),
    });
}

export function useDeleteTimeBlock() {
    return useServerMutation<number, void>({
        mutationKey: timeMutationKeys.removeBlock,
        mutationFn: deleteTimeBlock,
        reconcile: (_d, id, qc) => patchBlocks(qc, (list) => removeBlock(list, id)),
        invalidate: () => [timeKeys.allBlocks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't delete that time"),
    });
}

export function useCopyTimePlan() {
    return useServerMutation<CopyPair[], CopyResult>({
        mutationKey: timeMutationKeys.copyPlan,
        mutationFn: copyTimePlan,
        invalidate: () => [timeKeys.allBlocks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't copy the plan"),
    });
}

export function useRepeatTimeBlock() {
    return useServerMutation<{ id: number; byDays: number[] }, TimeBlock[]>({
        mutationKey: timeMutationKeys.repeatBlock,
        mutationFn: ({ id, byDays }) => repeatTimeBlock(id, byDays),
        reconcile: (created, _v, qc) => patchBlocks(qc, (list, from, to) => created.reduce((all, b) => upsertBlock(all, b, from, to), list)),
        invalidate: () => [timeKeys.allBlocks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't repeat that block"),
    });
}

export function useUndoCopyTimePlan() {
    return useServerMutation<number[], void>({
        mutationKey: timeMutationKeys.undoCopy,
        mutationFn: undoCopyTimePlan,
        invalidate: () => [timeKeys.allBlocks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't undo the copy"),
    });
}
