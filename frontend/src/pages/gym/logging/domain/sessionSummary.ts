import type { ExerciseGroup, LogBlock } from "~/api/workout/api";
import { setsForProgression } from "../exercise/domain/unilateral";

type SetLike = { weight: number; reps: number };

export type LiftGain = {
    key: string;
    name: string;
    /** Heaviest set today. */
    top: SetLike;
    /** Top-set weight change vs the previous session of this lift (null when there's no previous). */
    deltaWeight: number | null;
    /** Rep change at the same top weight (only meaningful when deltaWeight is 0). */
    deltaReps: number | null;
    /** Beat the best previous top set: heavier, or the same weight for more reps. */
    isPR: boolean;
};

export type SessionSummary = {
    lifts: LiftGain[];
    sets: number;
    reps: number;
    prCount: number;
};

/** The heaviest set; ties go to the one with more reps. */
export function topSet(sets: SetLike[] | null | undefined): SetLike | null {
    if (!sets?.length) return null;
    return sets.reduce((best, s) =>
        s.weight > best.weight || (s.weight === best.weight && s.reps > best.reps) ? s : best,
    );
}

const beats = (a: SetLike, b: SetLike) => a.weight > b.weight || (a.weight === b.weight && a.reps > b.reps);

/** What today's logged lifts add up to, compared with last time (`previous`) and the best so far (`max`). */
export function buildSessionSummary(log: ExerciseGroup[]): SessionSummary {
    const lifts: LiftGain[] = [];
    let sets = 0;
    let reps = 0;

    log.forEach((g, i) => {
        // A unilateral set number (left + right) counts as one set, at its weaker side, the same as
        // progression does and as a bilateral set from before the toggle counts.
        const today = setsForProgression(g.logged?.sets);
        const top = topSet(today);
        if (!top) return;
        sets += today.length;
        reps += today.reduce((n, s) => n + s.reps, 0);

        const prevTop = topSet(setsForProgression(g.previous?.sets));
        const best = topSet(g.max?.sets);
        lifts.push({
            key: String(g.planned?.ID ?? g.logged?.exercise_id ?? i),
            name: g.planned?.name || g.logged?.exercise?.name || "Exercise",
            top,
            deltaWeight: prevTop ? top.weight - prevTop.weight : null,
            deltaReps: prevTop && prevTop.weight === top.weight ? top.reps - prevTop.reps : null,
            isPR: best ? beats(top, best) : false,
        });
    });

    return {
        lifts,
        sets,
        reps,
        prCount: lifts.filter((l) => l.isPR).length,
    };
}

const MAX_SPAN_MS = 5 * 60 * 60 * 1000;

/**
 * Minutes from the first to the last thing logged (sets, cardio). Null when there's under a minute
 * of span (bulk entry), the span is implausible, or it was logged on another day than `date`
 * (YYYY-MM-DD, a backfill).
 */
export function workoutMinutes(blocks: readonly LogBlock[], date?: string): number | null {
    const times = blocks
        .flatMap((b) => [
            ...(b.exercises ?? []).flatMap((g) => (g.logged?.sets ?? []).map((s) => s.created_at)),
            ...(b.cardio && b.cardio.minutes > 0 ? [b.cardio.created_at] : []),
        ])
        .filter((t): t is string => !!t)
        .map((t) => new Date(t))
        .filter((d) => !Number.isNaN(d.getTime()))
        .sort((a, b) => a.getTime() - b.getTime());
    if (times.length < 2) return null;
    const first = times[0]!;
    const span = times[times.length - 1]!.getTime() - first.getTime();
    if (span < 60_000 || span > MAX_SPAN_MS) return null;
    if (date) {
        const local = `${first.getFullYear()}-${String(first.getMonth() + 1).padStart(2, "0")}-${String(first.getDate()).padStart(2, "0")}`;
        if (local !== date.slice(0, 10)) return null;
    }
    return Math.round(span / 60_000);
}

export function formatMinutes(min: number): string {
    if (min < 60) return `${min} min`;
    const h = Math.floor(min / 60);
    const m = min % 60;
    return m ? `${h} h ${m} min` : `${h} h`;
}
