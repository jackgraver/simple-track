import type { SetRowStatus } from "~/api/workout/setsCache";
import type { SetSide } from "~/types/workout";
import { hasSides, pairSets, sideLabel, type SidedSet } from "./unilateral";

export type FailedSet = { key: string; label: string; number: number };

export const MAX_FAILED_ROWS = 4;

/** Failed sets numbered as in the logging list: by pair when any set has a side, else by row. */
export function failedSets(rows: readonly (SidedSet & { status: SetRowStatus })[]): FailedSet[] {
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
    return numbered
        .filter(({ index }) => rows[index]?.status === "error")
        .map(({ index, number, side }) => {
            const row = rows[index]!;
            const sideText = side ? ` · ${sideLabel(side)}` : "";
            return { key: row.key ?? String(index), number, label: `Set ${number}${sideText} · ${row.weight} × ${row.reps}` };
        });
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

export const failedSetsTitle = (count: number) => `${count} ${count === 1 ? "set" : "sets"} didn't save`;
