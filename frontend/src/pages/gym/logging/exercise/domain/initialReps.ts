import type { SetSide } from "~/api/workout/types";
import { hasSides, type SidedSet } from "./unilateral";

/** Reps a draft starts on when there is nothing to copy them from. */
export const DEFAULT_REPS = 6;

/**
 * Does `set` count for `side`? Bilateral drafts (`side` null) match every set. A sided draft matches
 * its own side, and a today's bilateral row (logged before the exercise went unilateral) counts for
 * both sides, as in `sideSet`.
 */
const onSide = (set: SidedSet, side: SetSide | null, bilateralCounts: boolean): boolean =>
    side == null || set.side === side || (bilateralCounts && set.side == null);

/**
 * The set the draft follows: this session's latest set on the draft's side (bilateral: the latest
 * set). Undefined while the side has no set yet today, i.e. the draft is that side's set 1.
 */
export function setBeforeDraft<T extends SidedSet>(
    today: readonly T[] | null | undefined,
    side: SetSide | null,
): T | undefined {
    const sets = today ?? [];
    for (let i = sets.length - 1; i >= 0; i--) if (onSide(sets[i], side, true)) return sets[i];
    return undefined;
}

/**
 * Reps the draft for the next set starts on. One rule set for every path (open, weight change
 * before a side's first set, side switch, edit/delete of the set before):
 *
 * - Set 2+ on a side: the reps of this session's previous set on that side (set N-1, not set 1).
 * - A side's set 1: the reps of the FIRST set last session on that side at the draft's `weight`
 *   (100,100,105,105 at 105 -> the first 105; 10x9 then 15x7 at 15 -> 7). The start weight is last
 *   session's final weight, so this is usually its first set at that weight.
 * - Otherwise 6: no history, or a weight last session never used (the rollover increase, or one
 *   picked by hand).
 *
 * Unilateral lookups never cross sides: left reads left, right reads right. The exception is history
 * with no sides at all (logged before the exercise went unilateral): each side reads it as its own,
 * so 10x9 last time starts each side at 10 x 9.
 */
export function initialReps(
    previous: readonly SidedSet[] | null | undefined,
    today: readonly SidedSet[] | null | undefined,
    side: SetSide | null,
    weight: number,
): number {
    const before = setBeforeDraft(today, side);
    if (before) return before.reps;
    const lookupSide = hasSides(previous) ? side : null;
    const first = (previous ?? []).find((s) => onSide(s, lookupSide, false) && s.weight === weight);
    return first?.reps ?? DEFAULT_REPS;
}
