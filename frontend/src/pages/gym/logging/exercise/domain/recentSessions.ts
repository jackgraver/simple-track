import type { ProgressionEntry } from "~/api/workout/types";
import { progressionDayKeyFromApi, roundWeightHalfLb } from "~/pages/gym/progression/useProgressionCharts";

export type RecentSession = { dayKey: string; sets: string[] };

const setText = (e: Pick<ProgressionEntry, "weight" | "reps">) => `${roundWeightHalfLb(Number(e.weight))} × ${e.reps}`;
const sideText = (e: ProgressionEntry) => `${e.side === "left" ? "L" : "R"} ${setText(e)}`;

/** A day's sets in order; a unilateral pair reads "L 50 × 8 · R 50 × 9". */
function daySets(entries: ProgressionEntry[]): string[] {
    const out: string[] = [];
    const pairAt = new Map<string, number>();
    for (const e of entries) {
        if (!e.side) {
            out.push(setText(e));
            continue;
        }
        const at = e.pair_id ? pairAt.get(e.pair_id) : undefined;
        if (at == null) {
            if (e.pair_id) pairAt.set(e.pair_id, out.length);
            out.push(sideText(e));
        } else {
            out[at] = e.side === "left" ? `${sideText(e)} · ${out[at]}` : `${out[at]} · ${sideText(e)}`;
        }
    }
    return out;
}

/** The latest `count` days logged before `before` (YYYY-MM-DD), newest first. */
export function recentSessions(entries: readonly ProgressionEntry[], before: string, count: number): RecentSession[] {
    const byDay = new Map<string, ProgressionEntry[]>();
    for (const e of entries) {
        const key = progressionDayKeyFromApi(e.date);
        if (key >= before) continue;
        const list = byDay.get(key);
        if (list) list.push(e);
        else byDay.set(key, [e]);
    }
    return [...byDay.keys()]
        .sort()
        .reverse()
        .slice(0, count)
        .map((dayKey) => ({ dayKey, sets: daySets(byDay.get(dayKey)!) }));
}
