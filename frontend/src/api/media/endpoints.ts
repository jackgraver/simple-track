import { api } from "~/api/client";
import type {
    CatalogEntry,
    ComparisonInput,
    ComparisonOutcome,
    MediaComparison,
    MediaPlacement,
    MediaRanking,
    RankMoveInput,
    LookupResult,
    LookupSearch,
    MediaCatalogInput,
    MediaInput,
    MediaItem,
    MediaListParams,
    MediaPersonalInput,
    MediaStats,
    MediaType,
} from "./types";

export async function listMedia(params: MediaListParams = {}) {
    const response = await api.get<{ items: MediaItem[] }>("/media", {
        params,
    });
    return response.data.items;
}

/** Your saves ranked by the server's search (`q`, `limit`), for a picker. */
export async function searchMedia(params: Record<string, string | number>, signal?: AbortSignal) {
    const response = await api.get<{ items: MediaItem[] }>("/media", { params, signal });
    return response.data.items;
}

export async function getMedia(id: number) {
    const response = await api.get<{ item: MediaItem }>(`/media/${id}`);
    return response.data.item;
}

export async function createMedia(payload: MediaInput) {
    const response = await api.post<{ item: MediaItem }>("/media", payload);
    return response.data.item;
}

export async function updateMedia(id: number, payload: MediaPersonalInput) {
    const response = await api.patch<{ item: MediaItem }>(
        `/media/${id}`,
        payload,
    );
    return response.data.item;
}

export async function deleteMedia(id: number) {
    await api.delete(`/media/${id}`);
}

/** Rank planned saves, top first. A subset (a filtered view) swaps among the places it already holds. */
export async function reorderPlannedMedia(ids: number[]) {
    await api.put("/media/planned/order", { ids });
}

export async function searchCatalog(q: string, type?: MediaType, signal?: AbortSignal) {
    const response = await api.get<{ items: CatalogEntry[] }>("/media/catalog", {
        params: { q, type },
        signal,
    });
    return response.data.items;
}

/** Save an existing catalog entry to your list (status "planned"). Returns your save. */
export async function saveCatalogItem(catalogId: number) {
    const response = await api.post<{ item: MediaItem }>(`/media/catalog/${catalogId}/save`);
    return response.data.item;
}

/** Catalog edits and online lookups are the signed-in user's own (owner-only routes): `selfOnly`. */
export async function updateCatalogItem(catalogId: number, payload: MediaCatalogInput) {
    const response = await api.patch<{ item: CatalogEntry }>(`/media/catalog/${catalogId}`, payload, { selfOnly: true });
    return response.data.item;
}

export async function getMediaStats() {
    const response = await api.get<{ stats: MediaStats }>("/media/stats");
    return response.data.stats;
}

export async function lookupMedia(type: MediaType, q: string, signal?: AbortSignal) {
    const response = await api.get<{ results: LookupResult[] }>(
        "/media/lookup",
        { params: { type, q }, signal, selfOnly: true },
    );
    return response.data.results;
}

/** Every type with an online source at once; a failed source is listed in `failed`, the rest still return. */
export async function lookupAllMedia(q: string, signal?: AbortSignal) {
    const response = await api.get<LookupSearch>("/media/lookup", { params: { q }, signal, selfOnly: true });
    return response.data;
}

/** May answer from the shared catalog; `refresh` always asks the source, for replacing the catalog's data with it. */
export async function lookupMediaDetails(source: string, id: string, refresh = false) {
    const response = await api.get<{ result: LookupResult }>(
        "/media/lookup/details",
        { params: { source, id, refresh: refresh ? 1 : undefined }, selfOnly: true },
    );
    return response.data.result;
}

export async function getMediaRanking(type: MediaType) {
    const response = await api.get<{ ranking: MediaRanking }>("/media/ranking", { params: { type } });
    return response.data.ranking;
}

/** Move a save in its type's ranking by hand; returns the new ranking. */
export async function moveInRanking(payload: RankMoveInput) {
    const response = await api.post<{ ranking: MediaRanking }>("/media/ranking/moves", payload);
    return response.data.ranking;
}

/** Give save `id`'s place in the ranking back to its answers. */
export async function clearRankMove(id: number) {
    await api.delete(`/media/ranking/moves/${id}`);
}

/** The most informative pair to ask about next, or null. skip: save id pairs not to ask now. */
export async function getNextComparison(type: MediaType, skip: [number, number][]) {
    const response = await api.get<{ pair: [MediaItem, MediaItem] | null }>("/media/compare/next", {
        params: { type, skip: skip.map(([a, b]) => `${a}-${b}`).join(",") || undefined },
    });
    return response.data.pair;
}

/** Where save `id` belongs in its type's ranking so far, and who to compare it with next. skip: saves not to ask about now. */
export async function getPlacement(id: number, skip: number[]) {
    const response = await api.get<{ placement: MediaPlacement }>("/media/compare/place", {
        params: { id, skip: skip.join(",") || undefined },
    });
    return response.data.placement;
}

export async function listComparisons(type: MediaType) {
    const response = await api.get<{ items: MediaComparison[] }>("/media/comparisons", { params: { type } });
    return response.data.items;
}

export async function createComparison(payload: ComparisonInput) {
    const response = await api.post<{ item: MediaComparison }>("/media/comparisons", payload);
    return response.data.item;
}

export async function updateComparison(id: number, outcome: ComparisonOutcome) {
    const response = await api.patch<{ item: MediaComparison }>(`/media/comparisons/${id}`, { outcome });
    return response.data.item;
}

export async function deleteComparison(id: number) {
    await api.delete(`/media/comparisons/${id}`);
}
