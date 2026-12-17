import { api } from "~/api/client";
import type {
    CatalogEntry,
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

export async function updateCatalogItem(catalogId: number, payload: MediaCatalogInput) {
    const response = await api.patch<{ item: CatalogEntry }>(`/media/catalog/${catalogId}`, payload);
    return response.data.item;
}

export async function getMediaStats() {
    const response = await api.get<{ stats: MediaStats }>("/media/stats");
    return response.data.stats;
}

export async function lookupMedia(type: MediaType, q: string, signal?: AbortSignal) {
    const response = await api.get<{ results: LookupResult[] }>(
        "/media/lookup",
        { params: { type, q }, signal },
    );
    return response.data.results;
}

/** Every type with an online source at once; a failed source is listed in `failed`, the rest still return. */
export async function lookupAllMedia(q: string, signal?: AbortSignal) {
    const response = await api.get<LookupSearch>("/media/lookup", { params: { q }, signal });
    return response.data;
}

export async function lookupMediaDetails(source: string, id: string) {
    const response = await api.get<{ result: LookupResult }>(
        "/media/lookup/details",
        { params: { source, id } },
    );
    return response.data.result;
}
