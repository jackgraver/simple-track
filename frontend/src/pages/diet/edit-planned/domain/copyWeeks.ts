import type { CopyMode } from "~/api/diet/types";

/**
 * Copying plans onto days picked on a calendar. Offsets are diet day offsets (0 = today, positive =
 * past); a week is Sunday to Saturday, so day d of the week whose Sunday is at offset s sits at s - d.
 *
 * Week sources, given the shown week's Sunday:
 * - this: the shown week, day for day.
 * - last: the week before the shown one.
 * - rotation: those two weeks as A (last) and B (this), alternating from the week after the shown one.
 */
export type CopySource = "this" | "last" | "rotation";

export const MAX_COPY_DAYS = 26 * 7;

/** 0 = Sunday. `sunday` is any Sunday's offset. */
export function weekdayOf(offset: number, sunday: number): number {
    return (((sunday - offset) % 7) + 7) % 7;
}

export function sundayOf(offset: number, sunday: number): number {
    return offset + weekdayOf(offset, sunday);
}

/** Source weeks' Sunday offsets, in rotation order. */
export function sourceSundays(source: CopySource, sunday: number): number[] {
    if (source === "this") return [sunday];
    if (source === "last") return [sunday + 7];
    return [sunday + 7, sunday];
}

/** The days a week source covers. */
export function sourceDays(source: CopySource, sunday: number): number[] {
    return sourceSundays(source, sunday).flatMap((s) => Array.from({ length: 7 }, (_, d) => s - d));
}

/** Copy day `from` onto day `to`, as offsets. */
export type OffsetPair = { from: number; to: number };

export type Target = { from: number; to: number; tag: "A" | "B" | null };

/**
 * Where each picked day copies from. A rotation counts weeks from the week after the shown one:
 * even weeks get A, odd weeks B (weeks before it alternate the same way).
 */
export function weekTargets(source: CopySource, sunday: number, picked: Iterable<number>): Target[] {
    const sources = sourceSundays(source, sunday);
    const start = sunday - 7;
    return [...picked]
        .sort((a, b) => b - a)
        .map((to) => {
            const d = weekdayOf(to, sunday);
            const w = Math.round((start - sundayOf(to, sunday)) / 7);
            const k = sources.length > 1 ? ((w % 2) + 2) % 2 : 0;
            return { from: sources[k]! - d, to, tag: sources.length > 1 ? (k === 0 ? "A" : "B") : null };
        });
}

export function dayTargets(from: number, picked: Iterable<number>): Target[] {
    return [...picked].sort((a, b) => b - a).map((to) => ({ from, to, tag: null }));
}

export type DayKind = "source" | "fill" | "replace" | "keep" | "nothing" | "past" | "idle";

/**
 * What happens to each day. `days.hasMeals` holds the offsets with any planned meal, logged or not (a
 * source copies all of them); `days.planned` those with unlogged ones (what a target keeps or replaces).
 * A target whose source day is empty is left alone, as on the server; so is a past day or a source.
 */
export function classify(
    targets: Target[],
    sources: Iterable<number>,
    days: { hasMeals: ReadonlySet<number>; planned: ReadonlySet<number> },
    mode: CopyMode,
) {
    const { hasMeals, planned } = days;
    const kinds = new Map<number, { kind: DayKind; tag: "A" | "B" | null }>();
    const isSource = new Set(sources);
    for (const s of isSource) kinds.set(s, { kind: "source", tag: null });
    const pairs: OffsetPair[] = [];
    let fill = 0;
    let replace = 0;
    let keep = 0;
    for (const t of targets) {
        if (isSource.has(t.to)) continue;
        let kind: DayKind;
        if (t.to > 0) kind = "past";
        else if (!hasMeals.has(t.from)) kind = "nothing";
        else if (planned.has(t.to)) kind = mode === "replace" ? "replace" : "keep";
        else kind = "fill";
        if (kind === "fill") fill++;
        if (kind === "replace") replace++;
        if (kind === "keep") keep++;
        if (kind === "fill" || kind === "replace") pairs.push({ from: t.from, to: t.to });
        kinds.set(t.to, { kind, tag: t.tag });
    }
    return { kinds, pairs, fill, replace, keep };
}

/** The Sundays of `count` weeks starting at `first`, going forward. */
export function weeksFrom(first: number, count: number): number[] {
    return Array.from({ length: count }, (_, i) => first - 7 * i);
}

/** Every day of the next `weeks` weeks after `sunday`'s week, not before today. */
export function nextWeeksDays(sunday: number, weeks: number): number[] {
    return weeksFrom(sunday - 7, weeks)
        .flatMap((s) => Array.from({ length: 7 }, (_, d) => s - d))
        .filter((o) => o <= 0);
}
