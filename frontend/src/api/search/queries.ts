import type { MaybeRefOrGetter } from "vue";
import { toValue } from "vue";
import { SEARCH_LIMIT, SEARCH_MAX_LIMIT, searchParams, useServerSearch } from "~/composables/useServerSearch";
import { searchRoute } from "./endpoints";
import { searchListKeys } from "./keys";

/**
 * A picker's server search on `path` (fuzzy, ranked by the server). The empty query lists the
 * recent/frequent rows, as many as the server allows. `filters` are extra request parameters that narrow the rows.
 */
export function useRouteSearch(
    path: MaybeRefOrGetter<string>,
    text: MaybeRefOrGetter<string>,
    enabled: () => boolean,
    filters: MaybeRefOrGetter<Readonly<Record<string, string>>> = {},
    debounceMs?: MaybeRefOrGetter<number>,
) {
    return useServerSearch({
        key: () => searchListKeys.search(toValue(path), toValue(filters)),
        text,
        debounceMs,
        enabled,
        fetch: (query, signal) =>
            searchRoute(
                toValue(path),
                { ...searchParams({ q: query, limit: query ? SEARCH_LIMIT : SEARCH_MAX_LIMIT }), ...toValue(filters) },
                signal,
            ),
    });
}
