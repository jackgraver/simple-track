import type { MaybeRefOrGetter, Ref } from "vue";
import { toValue } from "vue";
import { SEARCH_LIMIT, SEARCH_MAX_LIMIT, searchParams, useServerSearch } from "~/composables/useServerSearch";
import { searchRoute } from "./endpoints";
import { searchListKeys } from "./keys";

/**
 * A picker's server search on `path` (fuzzy, ranked by the server). The empty query lists the
 * recent/frequent rows, as many as the server allows. `tags` narrows the rows on routes that take it.
 */
export function useRouteSearch(
    path: MaybeRefOrGetter<string>,
    text: Ref<string>,
    enabled: () => boolean,
    tags: MaybeRefOrGetter<readonly string[]> = [],
) {
    return useServerSearch({
        key: () => searchListKeys.search(toValue(path), toValue(tags)),
        text,
        enabled,
        fetch: (query, signal) => {
            const selected = toValue(tags);
            return searchRoute(
                toValue(path),
                {
                    ...searchParams({ q: query, limit: query ? SEARCH_LIMIT : SEARCH_MAX_LIMIT }),
                    ...(selected.length ? { tags: selected.join(",") } : {}),
                },
                signal,
            );
        },
    });
}
