import { tempIdFor } from "~/api/ids";
import type { BodyWeightLog, DrinkSizePreset, StepLog, WaterLog } from "~/api/tracking/types";
import type { Ymd } from "~/utils/day";

// TODO(simple-track-142.6): Ymd for the water dates below once the diet pages type their day.
export type AddWaterVars = {
    client_id: string;
    date: string;
    amountOz: number;
    presetId?: number;
    /** Cached preset, so the optimistic row can show it before the server answers. */
    preset?: DrinkSizePreset | null;
};
/** `client_id` (when the entry has one) lets a delete target an entry that is still being created. */
export type DeleteWaterVars = { id: number; date: string; client_id?: string | null };

/** Path ref for `DELETE /tracking/water/:ref`: the client_id when known, else the id. */
export function waterPathRef(v: DeleteWaterVars): string {
    return v.client_id ?? String(v.id);
}

export function optimisticWaterLog(v: AddWaterVars, now = new Date()): WaterLog {
    return {
        ID: tempIdFor(v.client_id),
        client_id: v.client_id,
        date: v.date as Ymd,
        amount_oz: v.amountOz,
        preset_id: v.presetId ?? null,
        preset: v.preset ?? null,
        CreatedAt: now.toISOString(),
    };
}

/** Replace the row for `date` (keeping its other fields) or insert one; list stays newest-first. */
export function upsertByDay<T extends { date: Ymd }>(old: T[], date: Ymd, make: (existing: T | undefined) => T): T[] {
    const existing = old.find((r) => r.date === date);
    const next = existing ? old.map((r) => (r === existing ? make(existing) : r)) : [...old, make(undefined)];
    return existing ? next : next.sort((a, b) => b.date.localeCompare(a.date));
}

/** Restore the day's row from the snapshot (or remove it if it had none) without touching other days. */
export function revertUpsertByDay<T extends { date: Ymd }>(cur: T[], date: Ymd, snapshot: T[]): T[] {
    const before = snapshot.find((r) => r.date === date);
    if (!before) return cur.filter((r) => r.date !== date);
    return cur.some((r) => r.date === date)
        ? cur.map((r) => (r.date === date ? before : r))
        : [...cur, before].sort((a, b) => b.date.localeCompare(a.date));
}

export const saveWeightPatch = (old: BodyWeightLog[], v: { date: Ymd; weightLbs: number }): BodyWeightLog[] =>
    upsertByDay(old, v.date, (e) => ({ ...(e ?? { ID: 0, date: v.date }), weight_lbs: v.weightLbs }));

export const saveStepsPatch = (old: StepLog[], v: { date: Ymd; steps: number }): StepLog[] =>
    upsertByDay(old, v.date, (e) => ({ ...(e ?? { ID: 0, date: v.date }), steps: v.steps }));

/** Write the server row for the day over the optimistic one. */
export function reconcileByDay<T extends { date: Ymd }>(cur: T[], saved: T): T[] {
    return upsertByDay(cur, saved.date, () => saved);
}
