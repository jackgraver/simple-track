import type { MediaListParams, MediaType } from "./types";

export const mediaKeys = {
    all: ["media"] as const,
    /** Prefix of every list query (any filter). */
    lists: ["media", "list"] as const,
    list: (params: MediaListParams) => ["media", "list", params] as const,
    /** Base key of a search of your saves (under `lists`, so edits patch and refresh it); `useServerSearch` appends the query. */
    search: ["media", "list", "search"] as const,
    details: ["media", "detail"] as const,
    detail: (id: number) => ["media", "detail", id] as const,
    stats: ["media", "stats"] as const,
    /** Prefix of every shared-catalog search. */
    catalogs: ["media", "catalog"] as const,
    /** Base key of a catalog search; `useServerSearch` appends the query. */
    catalog: (type?: MediaType) => ["media", "catalog", type ?? ""] as const,
    lookup: (type: MediaType, q: string) => ["media", "lookup", type, q] as const,
    /** Base key of a debounced online search; `useServerSearch` appends the query. */
    lookupSearch: (type: MediaType | "all") => ["media", "lookup-search", type] as const,
    lookupDetails: (source: string, id: string, refresh: boolean) => ["media", "lookup-details", source, id, refresh] as const,
    /** Prefix of everything derived from comparisons (rankings, next pairs, history). */
    preferences: ["media", "preferences"] as const,
    ranking: (type: MediaType) => ["media", "preferences", "ranking", type] as const,
    nextPair: (type: MediaType, skip: [number, number][]) => ["media", "preferences", "next", type, skip] as const,
    placement: (id: number, skip: number[]) => ["media", "preferences", "place", id, skip] as const,
    comparisons: (type: MediaType) => ["media", "preferences", "history", type] as const,
};

export const mediaMutationKeys = {
    quickUpdate: ["media", "mutation", "quick-update"] as const,
    create: ["media", "mutation", "create"] as const,
    update: ["media", "mutation", "update"] as const,
    remove: ["media", "mutation", "remove"] as const,
    reorderPlanned: ["media", "mutation", "reorder-planned"] as const,
    saveCatalog: ["media", "mutation", "save-catalog"] as const,
    updateCatalog: ["media", "mutation", "update-catalog"] as const,
    compare: ["media", "mutation", "compare"] as const,
    updateComparison: ["media", "mutation", "update-comparison"] as const,
    deleteComparison: ["media", "mutation", "delete-comparison"] as const,
    moveInRanking: ["media", "mutation", "move-in-ranking"] as const,
    clearRankMove: ["media", "mutation", "clear-rank-move"] as const,
};
