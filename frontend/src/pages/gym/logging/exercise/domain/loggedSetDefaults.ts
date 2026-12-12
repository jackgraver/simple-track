import type { PlateSetup } from "~/api/workout/types";
import { platesOfSet, type PlateCounts } from "~/shared/plates/plates";

type SetForDefaults = {
    weight: number;
    reps: number;
    weight_setup?: string;
    plate_setup?: PlateSetup | null;
};

/**
 * Weight (and plates) a newly opened exercise's draft starts at, before any progression increase:
 * this session's last set, else last session's final set (the next session starts there, see
 * `sessionOutcome`). `plates` is null when that set has none. Reps are chosen separately by
 * `initialReps`.
 */
export function initialWeight(
    loggedSets: readonly SetForDefaults[] | undefined,
    previousSets: readonly SetForDefaults[] | undefined,
): { weight: number; plates: PlateCounts | null } {
    const from = loggedSets?.length ? loggedSets : previousSets;
    const last = from?.[from.length - 1];
    return { weight: last?.weight ?? 0, plates: platesOfSet(last) };
}

/**
 * Last session's reps to beat for set `setIndex` at `weight` (the "Last time" marker, not the draft):
 * the same set number if it was at that weight, else the nearest set last time at that weight (after
 * a drop, today's set 1 at the dropped weight compares with last time's dropped set). Null when last
 * time had no set at that weight.
 */
export function previousRepsForSetAtWeight(
    sets: readonly SetForDefaults[] | undefined,
    setIndex: number,
    weight: number,
): number | null {
    let reps: number | null = null;
    let bestDistance = Infinity;
    const list = sets ?? [];
    for (let i = 0; i < list.length; i++) {
        const set = list[i];
        if (set.weight !== weight || !Number.isFinite(set.reps)) continue;
        const distance = Math.abs(i - setIndex);
        if (distance < bestDistance) {
            reps = set.reps;
            bestDistance = distance;
        }
    }
    return reps;
}
