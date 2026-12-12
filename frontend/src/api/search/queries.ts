import type { MaybeRefOrGetter, Ref } from "vue";
import { toValue } from "vue";
import { SEARCH_LIMIT, SEARCH_MAX_LIMIT, searchParams, useServerSearch } from "~/composables/useServerSearch";
import { searchRoute } from "./endpoints";
import { searchListKeys } from "./keys";

/**
 * A picker's server search on `path` (fuzzy, ranked by the server). The empty query lists the
 * recent/frequent rows, as many as the server allows.
 */
export function useRouteSearch(path: MaybeRefOrGetter<string>, text: Ref<string>, enabled: () => boolean) {
    return useServerSearch({
        key: () => searchListKeys.search(toValue(path)),
        text,
        enabled,
        fetch: (query, signal) =>
            searchRoute(
                toValue(path),
                searchParams({ q: query, limit: query ? SEARCH_LIMIT : SEARCH_MAX_LIMIT }),
                signal,
            ),
    });
}
