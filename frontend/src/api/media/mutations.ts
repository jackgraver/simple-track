import { useQueryClient } from "@tanstack/vue-query";
import { getApiErrorMessage } from "~/api/httpError";
import { patchFields, patchRow, reorderSlots, replaceRow, revertFields, revertRow } from "~/api/listCache";
import { type CachePatch, useOptimisticMutation, useServerMutation } from "~/api/optimistic";
import type {
    ComparisonInput,
    ComparisonOutcome,
    MediaCatalogInput,
    MediaComparison,
    MediaRanking,
    MediaInput,
    MediaItem,
    MediaListParams,
    MediaPersonalInput,
    MediaType,
    RankMoveInput,
} from "./types";
import {
    clearRankMove,
    createComparison,
    createMedia,
    deleteComparison,
    moveInRanking,
    deleteMedia,
    updateComparison,
    reorderPlannedMedia,
    saveCatalogItem,
    updateCatalogItem,
    updateMedia,
} from "./endpoints";
import { applyRankMove, type MediaQuickFields } from "./cache";
import { mediaKeys, mediaMutationKeys } from "./keys";

export type QuickUpdateVars = { id: number; fields: MediaQuickFields };

/**
 * Optimistic status / favourite / progress change (PATCH, idempotent).
 * Touches: detail(id) and every cached list that contains the item. Not patched: dates and stats
 * (server-derived), which refresh on settle. Rollback: snapshot, or field-wise revert when a sibling
 * also edited the entry. Per-item scope keeps two quick edits of one item in order.
 */
export function useQuickUpdateMedia() {
    const qc = useQueryClient();
    return useOptimisticMutation<QuickUpdateVars, MediaItem>({
        mutationKey: mediaMutationKeys.quickUpdate,
        mutationFn: ({ id, fields }) => updateMedia(id, fields),
        scope: ({ id }) => ({ id: `media:${id}` }),
        optimistic: ({ id }) => {
            const patches: CachePatch<QuickUpdateVars>[] = [
                {
                    queryKey: mediaKeys.detail(id),
                    apply: (old: MediaItem, v) => patchFields(old, v.fields),
                    revert: (cur: MediaItem, v, snap: MediaItem) => revertFields(cur, snap, v.fields),
                },
            ];
            for (const q of qc.getQueryCache().findAll({ queryKey: mediaKeys.lists })) {
                patches.push({
                    queryKey: q.queryKey,
                    apply: (old: MediaItem[], v) => patchRow(old, { id: v.id }, v.fields),
                    revert: (cur: MediaItem[], v, snap: MediaItem[]) => revertRow(cur, snap, { id: v.id }, v.fields),
                });
            }
            return patches;
        },
        reconcile: (item, { id }, client, { siblingsPending }) => {
            // Only replace wholesale when no other quick edit is in flight (it would be wiped).
            if (siblingsPending(mediaKeys.detail(id)) === 0) client.setQueryData(mediaKeys.detail(id), item);
            for (const q of client.getQueryCache().findAll({ queryKey: mediaKeys.lists })) {
                if (siblingsPending(q.queryKey) === 0) client.setQueryData<MediaItem[]>(q.queryKey, (l) => l && replaceRow(l, { id }, item));
            }
        },
        // The rollback puts back what was shown before, which may be an earlier edit that failed too.
        invalidate: ({ id }, saved) => [
            mediaKeys.stats, mediaKeys.lists, mediaKeys.preferences, ...(saved ? [] : [mediaKeys.detail(id)]),
        ],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to update"),
    });
}

export function useCreateMedia() {
    return useServerMutation<MediaInput, MediaItem>({
        mutationKey: mediaMutationKeys.create,
        mutationFn: createMedia,
        reconcile: (item, _v, qc) => qc.setQueryData(mediaKeys.detail(item.ID), item),
        invalidate: () => [mediaKeys.lists, mediaKeys.stats],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to save"),
    });
}

export function useUpdateMedia() {
    return useServerMutation<{ id: number; payload: MediaPersonalInput }, MediaItem>({
        mutationKey: mediaMutationKeys.update,
        mutationFn: ({ id, payload }) => updateMedia(id, payload),
        scope: ({ id }) => ({ id: `media:${id}` }),
        reconcile: (item, _v, qc) => qc.setQueryData(mediaKeys.detail(item.ID), item),
        invalidate: () => [mediaKeys.lists, mediaKeys.stats, mediaKeys.preferences],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to save"),
    });
}

export function useDeleteMedia() {
    return useServerMutation<number, void>({
        mutationKey: mediaMutationKeys.remove,
        mutationFn: deleteMedia,
        reconcile: (_d, id, qc) => qc.removeQueries({ queryKey: mediaKeys.detail(id), exact: true }),
        invalidate: () => [mediaKeys.lists, mediaKeys.stats, mediaKeys.preferences],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to delete"),
    });
}

export type ReorderPlannedVars = { params: MediaListParams; ids: number[] };

/**
 * Rank the planned list, or a subset of it (one type's saves keep the slots they hold among the
 * others). Optimistic: the list on screen (`params`) takes the new order at once;
 * every list refetches on settle (other filters and sorts show the new ranks). One scope, so quick
 * successive moves reach the server in order.
 */
export function useReorderPlannedMedia() {
    return useOptimisticMutation<ReorderPlannedVars, void>({
        mutationKey: mediaMutationKeys.reorderPlanned,
        mutationFn: ({ ids }) => reorderPlannedMedia(ids),
        scope: () => ({ id: "media:planned-order" }),
        optimistic: ({ params }) => [
            {
                queryKey: mediaKeys.list(params),
                apply: (old: MediaItem[], v) => reorderSlots(old, v.ids),
            },
        ],
        invalidate: () => [mediaKeys.lists],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't reorder"),
    });
}

export function useSaveCatalogItem() {
    return useServerMutation<number, MediaItem>({
        mutationKey: mediaMutationKeys.saveCatalog,
        mutationFn: saveCatalogItem,
        reconcile: (item, _v, qc) => qc.setQueryData(mediaKeys.detail(item.ID), item),
        invalidate: () => [mediaKeys.lists, mediaKeys.stats, mediaKeys.catalogs],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to add"),
    });
}

/** Edit a catalog entry (its creator or an admin). Your list and the picker refresh. */
export function useUpdateCatalogItem() {
    return useServerMutation<{ id: number; payload: MediaCatalogInput }, unknown>({
        mutationKey: mediaMutationKeys.updateCatalog,
        mutationFn: ({ id, payload }) => updateCatalogItem(id, payload),
        invalidate: () => [mediaKeys.lists, mediaKeys.details, mediaKeys.catalogs],
        errorMessage: (err) => getApiErrorMessage(err, "Failed to save"),
    });
}

/** Record an answer; rankings, the next pair and the history refetch. */
export function useCompareMedia() {
    return useServerMutation<ComparisonInput, MediaComparison>({
        mutationKey: mediaMutationKeys.compare,
        mutationFn: createComparison,
        scope: () => ({ id: "media:compare" }),
        invalidate: () => [mediaKeys.preferences],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save your answer"),
    });
}

export function useUpdateComparison() {
    return useServerMutation<{ id: number; outcome: ComparisonOutcome }, MediaComparison>({
        mutationKey: mediaMutationKeys.updateComparison,
        mutationFn: ({ id, outcome }) => updateComparison(id, outcome),
        scope: () => ({ id: "media:compare" }),
        invalidate: () => [mediaKeys.preferences],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't change the answer"),
    });
}

export function useDeleteComparison() {
    return useServerMutation<number, void>({
        mutationKey: mediaMutationKeys.deleteComparison,
        mutationFn: deleteComparison,
        scope: () => ({ id: "media:compare" }),
        invalidate: () => [mediaKeys.preferences],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't delete the answer"),
    });
}

/**
 * Move a save in its type's ranking by hand. Optimistic: the row moves at once, then the server's
 * ranking replaces it. One scope with the answers, so they reach the server in order.
 */
export function useMoveInRanking() {
    return useOptimisticMutation<RankMoveInput & { type: MediaType }, MediaRanking>({
        mutationKey: mediaMutationKeys.moveInRanking,
        mutationFn: ({ id, above_id, below_id }) => moveInRanking({ id, above_id, below_id }),
        scope: () => ({ id: "media:compare" }),
        optimistic: ({ type }) => [
            {
                queryKey: mediaKeys.ranking(type),
                apply: (old: MediaRanking, v) => applyRankMove(old, v),
            },
        ],
        reconcile: (ranking, _v, qc, { siblingsPending }) => {
            if (siblingsPending(mediaKeys.ranking(ranking.type)) === 0) qc.setQueryData(mediaKeys.ranking(ranking.type), ranking);
        },
        invalidate: () => [mediaKeys.preferences],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't move it"),
    });
}

/** Give a save's place back to its answers; the ranking refetches. */
export function useClearRankMove() {
    return useServerMutation<number, void>({
        mutationKey: mediaMutationKeys.clearRankMove,
        mutationFn: clearRankMove,
        scope: () => ({ id: "media:compare" }),
        invalidate: () => [mediaKeys.preferences],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't reset it"),
    });
}
