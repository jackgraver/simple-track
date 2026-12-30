import { computed, onScopeDispose, ref, toValue, watch, type MaybeRefOrGetter, type Ref } from "vue";
import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/vue-query";
import { useDelayedFlag } from "~/shared/ui/useDelayedFlag";

// One way for every picker to search through the server (ticket simple-track-16). The server ranks
// (fuzzy, typo-tolerant) and returns the top rows; an empty query returns recent/frequent rows.
// The client only debounces, cancels stale requests and keeps the last results on screen.

/** Wait this long after the last keystroke before asking the server. */
export const SEARCH_DEBOUNCE_MS = 120;
/** A request in flight longer than this dims the results (`isSlow`). */
export const SEARCH_SLOW_MS = 300;
/** Results for one query stay fresh this long, so retyping a query is instant. */
export const SEARCH_STALE_MS = 30_000;
/** Rows asked for per query (the server caps at 50). */
export const SEARCH_LIMIT = 20;
export const SEARCH_MAX_LIMIT = 50;

/** Dim results while a slow request is in flight (the pending convention for optimistic rows). */
export const SLOW_RESULTS_CLASS = "opacity-60";

/** The query as sent: trimmed, inner whitespace collapsed, lowercased (the server ignores case). */
export function normalizeSearchText(text: string): string {
    return text.trim().replace(/\s+/g, " ").toLowerCase();
}

/** Query-string params for a picker search endpoint: `q`, `limit`, `offset`, `exclude` (comma-separated ids). */
export function searchParams(o: {
    q: string;
    limit?: number;
    offset?: number;
    exclude?: readonly (number | string)[];
}): Record<string, string | number> {
    const params: Record<string, string | number> = {};
    if (o.q) params.q = o.q;
    if (o.limit !== undefined) params.limit = Math.min(o.limit, SEARCH_MAX_LIMIT);
    if (o.offset) params.offset = o.offset;
    if (o.exclude?.length) params.exclude = o.exclude.join(",");
    return params;
}

/**
 * `text` normalized and settled: it follows `text` once typing has paused for `ms`. Clearing the
 * box applies at once (the empty query is the recent list, usually cached).
 */
export function useDebouncedSearchText(text: MaybeRefOrGetter<string>, ms: MaybeRefOrGetter<number> = SEARCH_DEBOUNCE_MS): Readonly<Ref<string>> {
    const current = () => normalizeSearchText(toValue(text));
    const settled = ref(current());
    let timer: ReturnType<typeof setTimeout> | undefined;
    watch(current, (q) => {
        clearTimeout(timer);
        const wait = toValue(ms);
        if (!q || wait <= 0) {
            settled.value = q;
            return;
        }
        timer = setTimeout(() => (settled.value = q), wait);
    });
    onScopeDispose(() => clearTimeout(timer));
    return settled;
}

type SearchOptions = {
    /** Base query key. The settled query is appended, so prefix invalidation of the base still works. */
    key: MaybeRefOrGetter<readonly unknown[]>;
    /** What the user typed (raw). */
    text: MaybeRefOrGetter<string>;
    enabled?: MaybeRefOrGetter<boolean>;
    /** Don't search until the settled query has this many characters (0: the empty query is a search too). */
    minLength?: number;
    staleTime?: number;
    debounceMs?: MaybeRefOrGetter<number>;
};

function useSearchState(opts: SearchOptions) {
    const q = useDebouncedSearchText(opts.text, opts.debounceMs);
    const enabled = computed(
        () => (opts.enabled === undefined || toValue(opts.enabled)) && q.value.length >= (opts.minLength ?? 0),
    );
    const queryKey = computed(() => [...toValue(opts.key), q.value] as const);
    /** Typed text the results don't reflect yet (still debouncing). */
    const isTyping = computed(() => normalizeSearchText(toValue(opts.text)) !== q.value);
    return { q, enabled, queryKey, isTyping };
}

const queryOf = (key: readonly unknown[]) => key[key.length - 1] as string;

/**
 * Server-side search for a picker: ~120ms debounce, the stale request is aborted (TanStack passes
 * `signal`, `fetch` must hand it to axios), the previous results stay on screen while the next
 * query loads (no blanking, no spinner), and `isSlow` turns on once a request has taken >300ms.
 * `data` is undefined while the search is disabled (e.g. below `minLength`).
 */
export function useServerSearch<T>(opts: SearchOptions & { fetch: (q: string, signal: AbortSignal) => Promise<T> }) {
    const { q, enabled, queryKey, isTyping } = useSearchState(opts);
    const query = useQuery({
        queryKey,
        queryFn: ({ queryKey: key, signal }) => opts.fetch(queryOf(key), signal),
        enabled,
        staleTime: opts.staleTime ?? SEARCH_STALE_MS,
        placeholderData: keepPreviousData,
    });
    const isSlow = useDelayedFlag(() => enabled.value && query.isFetching.value, SEARCH_SLOW_MS);
    return {
        ...query,
        data: computed(() => (enabled.value ? query.data.value : undefined)),
        /** The query the results are (or will be) for. */
        q,
        isSlow,
        /** True while what's typed isn't settled into results yet (debouncing or fetching). */
        isSearching: computed(() => isTyping.value || (enabled.value && query.isFetching.value)),
    };
}

/**
 * `useServerSearch` with offset paging (for browse views: the empty query lists everything in
 * recent/frequent order and scrolls on). A page shorter than `limit`, or `total` reached, ends it.
 */
export function useServerSearchPages<TPage, TItem>(
    opts: SearchOptions & {
        limit?: number;
        fetch: (q: string, offset: number, limit: number, signal: AbortSignal) => Promise<TPage>;
        items: (page: TPage) => TItem[];
        total?: (page: TPage) => number | undefined;
    },
) {
    const { q, enabled, queryKey, isTyping } = useSearchState(opts);
    const limit = Math.min(opts.limit ?? SEARCH_LIMIT, SEARCH_MAX_LIMIT);
    const query = useInfiniteQuery({
        queryKey,
        queryFn: ({ queryKey: key, pageParam, signal }) => opts.fetch(queryOf(key), pageParam, limit, signal),
        initialPageParam: 0,
        getNextPageParam: (last: TPage, all: TPage[]) => {
            const loaded = all.reduce((n, p) => n + opts.items(p).length, 0);
            if (opts.items(last).length < limit) return undefined;
            const total = opts.total?.(last);
            if (total != null && loaded >= total) return undefined;
            return loaded;
        },
        enabled,
        staleTime: opts.staleTime ?? SEARCH_STALE_MS,
        placeholderData: keepPreviousData,
    });
    const isSlow = useDelayedFlag(
        () => enabled.value && query.isFetching.value && !query.isFetchingNextPage.value,
        SEARCH_SLOW_MS,
    );
    const items = computed<TItem[]>(() =>
        enabled.value ? (query.data.value?.pages.flatMap((p) => opts.items(p)) ?? []) : [],
    );
    return {
        ...query,
        items,
        q,
        isSlow,
        isSearching: computed(() => isTyping.value || (enabled.value && query.isFetching.value)),
    };
}
