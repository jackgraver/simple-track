const MAX_REPS = 50;

/** Whole reps from 0 to 50; anything that isn't a finite number is 0. */
export function normalizeReps(value: number): number {
    if (!Number.isFinite(value)) return 0;
    return Math.min(MAX_REPS, Math.max(0, Math.round(value)));
}
