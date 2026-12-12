import type { ExerciseGroup, LogBlock } from "~/api/workout/types";
import { formatWeight, setsForProgression } from "../exercise/domain/unilateral";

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

export type LiftDelta = { text: string; tone: "up" | "down" | "flat" };

export function liftDelta(l: LiftGain): LiftDelta {
    if (l.deltaWeight == null) return { text: "First time", tone: "flat" };
    if (l.deltaWeight > 0) return { text: `+${l.deltaWeight} lb`, tone: "up" };
    if (l.deltaWeight < 0) return { text: `−${Math.abs(l.deltaWeight)} lb`, tone: "down" };
    if (l.deltaReps && l.deltaReps > 0) return { text: `+${l.deltaReps} ${l.deltaReps === 1 ? "rep" : "reps"}`, tone: "up" };
    if (l.deltaReps && l.deltaReps < 0) return { text: `−${Math.abs(l.deltaReps)} reps`, tone: "down" };
    return { text: "Same as last", tone: "flat" };
}

export const topSetText = (l: LiftGain) => `Top set ${formatWeight(l.top.weight)} × ${l.top.reps}`;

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

const localDate = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;

// gorm models arrive as CreatedAt; sets made on this device carry created_at.
const savedAt = (o: object): unknown => (o as { created_at?: unknown; CreatedAt?: unknown }).created_at ?? (o as { CreatedAt?: unknown }).CreatedAt;

function loggedTimes(blocks: readonly LogBlock[], date?: string): Date[] {
    const times = blocks
        .flatMap((b) => [
            ...(b.exercises ?? []).flatMap((g) => (g.logged?.sets ?? []).map(savedAt)),
            ...(b.cardio && b.cardio.minutes > 0 ? [savedAt(b.cardio)] : []),
        ])
        .filter((t): t is string => typeof t === "string" && !!t)
        .map((t) => new Date(t))
        .filter((d) => !Number.isNaN(d.getTime()))
        .sort((a, b) => a.getTime() - b.getTime());
    if (date && times.length && localDate(times[0]!) !== date.slice(0, 10)) return [];
    return times;
}

const spanMinutes = (from: Date, to: Date, min: number) => {
    const span = to.getTime() - from.getTime();
    return span < min || span > MAX_SPAN_MS ? null : Math.round(span / 60_000);
};

export function workoutMinutes(blocks: readonly LogBlock[], date?: string): number | null {
    const times = loggedTimes(blocks, date);
    if (times.length < 2) return null;
    return spanMinutes(times[0]!, times[times.length - 1]!, 60_000);
}

export function minutesSoFar(blocks: readonly LogBlock[], now: Date, date?: string): number | null {
    const first = loggedTimes(blocks, date)[0];
    return first ? spanMinutes(first, now, 0) : null;
}

export function lastTimeSets(log: ExerciseGroup[]): number {
    return log.reduce((n, g) => n + setsForProgression(g.previous?.sets).length, 0);
}

export function formatMinutes(min: number): string {
    if (min < 60) return `${min} min`;
    const h = Math.floor(min / 60);
    const m = min % 60;
    return m ? `${h} h ${m} min` : `${h} h`;
}
