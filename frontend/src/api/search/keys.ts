/**
 * Query keys used by `SearchList.vue`. Every search for a route sits under `path(route)`, so
 * invalidating `path(route)` (or `all`) refreshes every query and exclusion set for it.
 */
export const searchListKeys = {
    all: ['searchList'] as const,
    path: (route: string) => ['searchList', route] as const,
    /** Base key of one route + filter set; `useServerSearch` appends the query. */
    search: (route: string, filters: Readonly<Record<string, string>> = {}) => ['searchList', route, filters] as const,
};
