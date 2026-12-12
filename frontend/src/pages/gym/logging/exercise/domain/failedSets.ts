import type { SetRowStatus } from "~/api/workout/cache/sets";
import type { SetSide } from "~/api/workout/types";
import { hasSides, pairSets, sideLabel, type SidedSet } from "./unilateral";

export type NumberedSet = { key: string; label: string; number: number; status: SetRowStatus };

export const MAX_FAILED_ROWS = 4;

export type UnsavedSetCounts = { failed: number; pending: number };

export function countUnsavedSets(rows: readonly { status: SetRowStatus }[]): UnsavedSetCounts {
    let failed = 0;
    let pending = 0;
    for (const row of rows) {
        if (row.status === "error") failed++;
        else if (row.status === "pending") pending++;
    }
    return { failed, pending };
}

type StatusRow = SidedSet & { status: SetRowStatus };

/** Sets numbered as in the logging list: by pair when any set has a side, else by row. */
function numberedSets(rows: readonly StatusRow[]): NumberedSet[] {
    const numbered: { index: number; number: number; side: SetSide | null }[] = [];
    if (hasSides(rows)) {
        pairSets(rows).forEach((pair, p) => {
            for (const entry of [pair.left, pair.right, pair.both]) {
                if (entry) numbered.push({ index: entry.index, number: p + 1, side: entry.set.side ?? null });
            }
        });
    } else {
        rows.forEach((_, index) => numbered.push({ index, number: index + 1, side: null }));
    }
    return numbered.map(({ index, number, side }) => {
        const row = rows[index]!;
        const sideText = side ? ` · ${sideLabel(side)}` : "";
        return {
            key: row.key ?? String(index),
            number,
            status: row.status,
            label: `Set ${number}${sideText} · ${row.weight} × ${row.reps}`,
        };
    });
}

export const failedSets = (rows: readonly StatusRow[]) => numberedSets(rows).filter((s) => s.status === "error");

export const unsavedSets = (rows: readonly StatusRow[]) => numberedSets(rows).filter((s) => s.status !== "success");

export function setsWithKeys(rows: readonly StatusRow[], keys: readonly string[]): NumberedSet[] {
    const wanted = new Set(keys);
    return numberedSets(rows).filter((s) => wanted.has(s.key));
}

/** One status for a combined row: failed beats saving beats saved. */
export function combinedStatus(sets: readonly { status: SetRowStatus }[]): SetRowStatus {
    if (sets.some((s) => s.status === "error")) return "error";
    return sets.some((s) => s.status === "pending") ? "pending" : "success";
}

/** "Sets 2–4, 6": the distinct set numbers, runs collapsed. */
export function setNumbersLabel(numbers: readonly number[]): string {
    const sorted = [...new Set(numbers)].sort((a, b) => a - b);
    const runs: string[] = [];
    for (let i = 0; i < sorted.length; ) {
        let j = i;
        while (j + 1 < sorted.length && sorted[j + 1] === sorted[j]! + 1) j++;
        runs.push(j > i ? `${sorted[i]}–${sorted[j]}` : String(sorted[i]));
        i = j + 1;
    }
    return `${sorted.length === 1 ? "Set" : "Sets"} ${runs.join(", ")}`;
}

export function unsavedSetsTitle(sets: readonly { status: SetRowStatus }[]): string {
    const n = sets.length;
    const noun = n === 1 ? "set" : "sets";
    if (sets.every((s) => s.status === "error")) return `${n} ${noun} didn't save`;
    return `${n} ${noun} ${n === 1 ? "isn't" : "aren't"} saved`;
}
