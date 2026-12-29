import { api } from "~/api/client";
import type { Ymd } from "~/utils/day";
import type { CopyPair, CopyResult, TimeBlock, TimeBlockInput, TimeCategory, TimeCategoryInput } from "./types";

export async function listTimeCategories() {
    const response = await api.get<{ categories: TimeCategory[] }>("/time/categories");
    return response.data.categories;
}

export async function createTimeCategory(payload: TimeCategoryInput) {
    const response = await api.post<{ category: TimeCategory }>("/time/categories", payload);
    return response.data.category;
}

export async function updateTimeCategory(id: number, payload: TimeCategoryInput) {
    const response = await api.patch<{ category: TimeCategory }>(`/time/categories/${id}`, payload);
    return response.data.category;
}

/** Both kinds, in time order, for the days `from` to `to` inclusive. */
export async function listTimeBlocks(from: Ymd, to: Ymd) {
    const response = await api.get<{ blocks: TimeBlock[] }>("/time/blocks", { params: { from, to } });
    return response.data.blocks;
}

export async function createTimeBlock(payload: TimeBlockInput) {
    const response = await api.post<{ block: TimeBlock }>("/time/blocks", payload);
    return response.data.block;
}

export async function updateTimeBlock(id: number, payload: TimeBlockInput) {
    const response = await api.put<{ block: TimeBlock }>(`/time/blocks/${id}`, payload);
    return response.data.block;
}

export async function deleteTimeBlock(id: number) {
    await api.delete(`/time/blocks/${id}`);
}

export async function copyTimePlan(pairs: CopyPair[]) {
    const response = await api.post<CopyResult>("/time/plan/copy", { pairs });
    return response.data;
}

export async function undoCopyTimePlan(createdIds: number[]) {
    await api.post("/time/plan/copy/undo", { created_ids: createdIds });
}

/** Adds a planned block again on the days `byDays` away, around what is planned there. Returns the new blocks. */
export async function repeatTimeBlock(id: number, byDays: number[]) {
    const response = await api.post<{ blocks: TimeBlock[] }>(`/time/blocks/${id}/repeat`, { by_days: byDays });
    return response.data.blocks;
}
