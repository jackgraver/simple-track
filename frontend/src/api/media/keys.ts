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
    lookupDetails: (source: string, id: string) => ["media", "lookup-details", source, id] as const,
};

export const mediaMutationKeys = {
    quickUpdate: ["media", "mutation", "quick-update"] as const,
    create: ["media", "mutation", "create"] as const,
    update: ["media", "mutation", "update"] as const,
    remove: ["media", "mutation", "remove"] as const,
    reorderPlanned: ["media", "mutation", "reorder-planned"] as const,
    saveCatalog: ["media", "mutation", "save-catalog"] as const,
    updateCatalog: ["media", "mutation", "update-catalog"] as const,
};
