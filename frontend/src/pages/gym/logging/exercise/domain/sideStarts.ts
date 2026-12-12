import type { PlateSetup, SetSide } from "~/api/workout/types";
import { platesOfSet, type PlateCounts } from "~/shared/plates/plates";
import { pairSets, sideSet, type SidedSet } from "./unilateral";
import { getWeightProgression, type WeightProgression } from "./weightProgression";

/** Where one side opens next session: its own last weight, and its own earned increase if any. */
export type SideStart = {
    weight: number;
    plates: PlateCounts | null;
    progression: WeightProgression | null;
};

/**
 * Per-side starting weights, for a unilateral exercise last lifted at a different weight on each
 * side (L 30 / R 25): each side opens from its own last set and earns its own increase, instead of
 * both starting at the weaker side's weight (`setsForProgression`).
 *
 * Null whenever the sides don't differ: no sides in the history, a side with no sets, or the same
 * start weight on both. Then the collapsed path applies unchanged, so a side that merely did fewer
 * reps doesn't split the sides, and an increase still needs both sides to have earned it.
 */
export function sideStarts<T extends SidedSet & { weight_setup?: string; plate_setup?: PlateSetup | null }>(
    previous: readonly T[] | null | undefined,
    repRollover: number | undefined,
    increase?: number,
): Record<SetSide, SideStart> | null {
    const pairs = pairSets(previous);
    if (!pairs.some((p) => p.first != null)) return null;
    const start = (side: SetSide): SideStart | null => {
        const sets = pairs.map((p) => sideSet(p, side)).filter((s): s is T => s != null);
        const last = sets[sets.length - 1];
        if (!last) return null;
        return {
            weight: last.weight,
            plates: platesOfSet(last),
            progression: getWeightProgression(sets, repRollover, increase),
        };
    };
    const left = start("left");
    const right = start("right");
    if (!left || !right || left.weight === right.weight) return null;
    return { left, right };
}
