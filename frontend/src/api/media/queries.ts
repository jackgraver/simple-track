import { type QueryClient, queryOptions, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import { STALE } from "~/api/queryClient";
import type { LookupSearch, MediaItem, MediaListParams, MediaType } from "./types";
import {
    getMedia,
    getMediaRanking,
    getPlacement,
    getNextComparison,
    listComparisons,
    getMediaStats,
    listMedia,
    lookupAllMedia,
    lookupMedia,
    lookupMediaDetails,
    searchCatalog,
    searchMedia,
} from "./endpoints";
import { mediaKeys } from "./keys";
import { searchParams, useServerSearch } from "~/composables/useServerSearch";

/** Single source for hooks and route prefetch. */
export const mediaQueries = {
    list: (params: MediaListParams = {}) =>
        queryOptions({
            queryKey: mediaKeys.list(params),
            queryFn: () => listMedia(params),
            staleTime: STALE.default,
        }),
    stats: () =>
        queryOptions({
            queryKey: mediaKeys.stats,
            queryFn: getMediaStats,
            staleTime: STALE.default,
        }),
    ranking: (type: MediaType) =>
        queryOptions({
            queryKey: mediaKeys.ranking(type),
            queryFn: () => getMediaRanking(type),
            staleTime: STALE.default,
        }),
    lookup: (type: MediaType, q: string) =>
        queryOptions({
            queryKey: mediaKeys.lookup(type, q),
            queryFn: () => lookupMedia(type, q),
            staleTime: STALE.default,
            retry: false,
        }),
    lookupDetails: (source: string, id: string, refresh = false) =>
        queryOptions({
            queryKey: mediaKeys.lookupDetails(source, id, refresh),
            queryFn: () => lookupMediaDetails(source, id, refresh),
            staleTime: STALE.default,
            retry: false,
        }),
};

export function useMediaList(params: MaybeRefOrGetter<MediaListParams>, enabled: MaybeRefOrGetter<boolean> = true) {
    return useQuery({
        queryKey: computed(() => mediaKeys.list(toValue(params))),
        enabled: () => toValue(enabled),
        queryFn: () => listMedia(toValue(params)),
        staleTime: STALE.default,
        placeholderData: (previous) => previous,
    });
}

/** The newest cached copy of an item from any list query, with when that list was fetched. */
function findInLists(qc: QueryClient, id: number): { item: MediaItem; updatedAt: number } | undefined {
    let best: { item: MediaItem; updatedAt: number } | undefined;
    for (const q of qc.getQueryCache().findAll({ queryKey: mediaKeys.lists })) {
        const item = (q.state.data as MediaItem[] | undefined)?.find((it) => it.ID === id);
        if (item && (!best || q.state.dataUpdatedAt > best.updatedAt)) best = { item, updatedAt: q.state.dataUpdatedAt };
    }
    return best;
}

/** Detail seeded from the list cache (shown instantly), then refetched in the background. */
export function useMediaItem(id: MaybeRefOrGetter<number>) {
    const qc = useQueryClient();
    return useQuery({
        queryKey: computed(() => mediaKeys.detail(toValue(id))),
        queryFn: () => getMedia(toValue(id)),
        enabled: computed(() => Number.isFinite(toValue(id))),
        staleTime: STALE.default,
        initialData: () => findInLists(qc, toValue(id))?.item,
        initialDataUpdatedAt: () => findInLists(qc, toValue(id))?.updatedAt,
    });
}

export function useMediaStats() {
    return useQuery({
        queryKey: mediaKeys.stats,
        queryFn: getMediaStats,
        staleTime: STALE.default,
    });
}

/**
 * Search the shared catalog (what everyone has added), ranked by the server. Off until 2 characters
 * are typed; debounced, and the last matches stay up while the next search loads.
 */
export function useCatalogSearch(q: MaybeRefOrGetter<string>, type: MaybeRefOrGetter<MediaType | undefined>) {
    return useServerSearch({
        key: () => mediaKeys.catalog(toValue(type)),
        text: q,
        minLength: 2,
        fetch: (query, signal) => searchCatalog(query, toValue(type), signal),
    });
}

export function useMediaRanking(type: MaybeRefOrGetter<MediaType>, enabled: MaybeRefOrGetter<boolean> = true) {
    return useQuery({
        queryKey: computed(() => mediaKeys.ranking(toValue(type))),
        queryFn: () => getMediaRanking(toValue(type)),
        enabled: () => toValue(enabled),
        staleTime: STALE.default,
        placeholderData: (previous) => previous,
    });
}

/** Always fetched fresh: the pick depends on every answer so far. */
export function useNextComparison(type: MaybeRefOrGetter<MediaType>, skip: MaybeRefOrGetter<[number, number][]>) {
    return useQuery({
        queryKey: computed(() => mediaKeys.nextPair(toValue(type), toValue(skip))),
        queryFn: () => getNextComparison(toValue(type), toValue(skip)),
        staleTime: 0,
        gcTime: 0,
    });
}

/** One fresh read of a placement, outside a component (e.g. to decide whether to offer it). */
export function fetchPlacement(qc: QueryClient, id: number) {
    return qc.fetchQuery({ queryKey: mediaKeys.placement(id, []), queryFn: () => getPlacement(id, []), staleTime: 0 });
}

/** Always fetched fresh, like the next pair: it is derived from every answer about the item. */
export function usePlacement(id: MaybeRefOrGetter<number>, skip: MaybeRefOrGetter<number[]>) {
    return useQuery({
        queryKey: computed(() => mediaKeys.placement(toValue(id), toValue(skip))),
        queryFn: () => getPlacement(toValue(id), toValue(skip)),
        staleTime: 0,
        gcTime: 0,
        placeholderData: (previous) => previous,
    });
}

export function useMediaComparisons(type: MaybeRefOrGetter<MediaType>) {
    return useQuery({
        queryKey: computed(() => mediaKeys.comparisons(toValue(type))),
        queryFn: () => listComparisons(toValue(type)),
        staleTime: STALE.default,
        placeholderData: (previous) => previous,
    });
}

/** Search your own saves (server-ranked, top `limit`). Off until 2 characters; debounced like every picker. */
export function useMediaSearch(q: MaybeRefOrGetter<string>, limit: number) {
    return useServerSearch({
        key: () => mediaKeys.search,
        text: q,
        minLength: 2,
        fetch: (query, signal) => searchMedia(searchParams({ q: query, limit }), signal),
    });
}

/** Online lookup (TMDB, Open Library, ...) as you type: slower and rate-limited upstream, so a longer debounce and 3 characters. */
export function useLookupSearch(
    q: MaybeRefOrGetter<string>,
    type: MaybeRefOrGetter<MediaType | "all">,
    enabled: MaybeRefOrGetter<boolean>,
) {
    return useServerSearch<LookupSearch>({
        key: () => mediaKeys.lookupSearch(toValue(type)),
        text: q,
        enabled,
        minLength: 3,
        debounceMs: 350,
        staleTime: STALE.default,
        fetch: async (query, signal) => {
            const t = toValue(type);
            if (t === "all") return lookupAllMedia(query, signal);
            const results = await lookupMedia(t, query, signal);
            return { results: results.map((r) => ({ ...r, type: t })), failed: [] };
        },
    });
}
