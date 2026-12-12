import type { CopyMode, CopyPair } from "~/api/diet/types";

/**
 * Copy weeks forward. Offsets are diet day offsets (0 = today, positive = past); a week is Sunday
 * to Saturday, so day d of the week whose Sunday is at offset s sits at s - d.
 *
 * - this: the shown week, into the weeks after it.
 * - last: the week before the shown one, into the shown week and on.
 * - rotation: those two weeks as A then B, alternating from the week after the shown one.
 */
export type CopySource = "this" | "last" | "rotation";

export type CopyPlan = {
    source: CopySource;
    /** How many target weeks. */
    weeks: number;
    /** Sun..Sat: which weekdays get copied. */
    weekdays: boolean[];
    mode: CopyMode;
};

export const MAX_COPY_WEEKS = 26;

/** Source weeks' Sunday offsets, in rotation order. `sunday` is the shown week's Sunday. */
export function sourceSundays(source: CopySource, sunday: number): number[] {
    if (source === "this") return [sunday];
    if (source === "last") return [sunday + 7];
    return [sunday + 7, sunday];
}

/** The first target week's Sunday: the week after the last source week. */
export function firstTargetSunday(source: CopySource, sunday: number): number {
    return source === "last" ? sunday : sunday - 7;
}

export type TargetDay = { from: number; to: number; tag: "A" | "B" | null };

/** Every day the plan would copy onto, past days included (the caller drops those). */
export function targetDays(plan: CopyPlan, sunday: number): TargetDay[] {
    const sources = sourceSundays(plan.source, sunday);
    const start = firstTargetSunday(plan.source, sunday);
    const out: TargetDay[] = [];
    for (let w = 0; w < plan.weeks; w++) {
        const k = w % sources.length;
        for (let d = 0; d < 7; d++) {
            if (!plan.weekdays[d]) continue;
            out.push({ from: sources[k]! - d, to: start - 7 * w - d, tag: sources.length > 1 ? (k === 0 ? "A" : "B") : null });
        }
    }
    return out;
}

export type DayKind = "source" | "fill" | "replace" | "keep" | "nothing" | "past" | "idle";

/**
 * What happens to each day. `planned` holds the offsets that have planned meals (sources included).
 * A target whose source day is empty is left alone, as on the server.
 */
export function classify(plan: CopyPlan, sunday: number, planned: ReadonlySet<number>) {
    const kinds = new Map<number, { kind: DayKind; tag: "A" | "B" | null }>();
    for (const [i, s] of sourceSundays(plan.source, sunday).entries()) {
        for (let d = 0; d < 7; d++) kinds.set(s - d, { kind: "source", tag: plan.source === "rotation" ? (i === 0 ? "A" : "B") : null });
    }
    const pairs: CopyPair[] = [];
    let fill = 0;
    let replace = 0;
    let keep = 0;
    let past = 0;
    for (const t of targetDays(plan, sunday)) {
        let kind: DayKind;
        if (t.to > 0) {
            kind = "past";
            past++;
        } else if (!planned.has(t.from)) {
            kind = "nothing";
        } else if (planned.has(t.to)) {
            kind = plan.mode === "replace" ? "replace" : "keep";
            if (kind === "replace") replace++;
            else keep++;
        } else {
            kind = "fill";
            fill++;
        }
        if (kind === "fill" || kind === "replace") pairs.push({ from: t.from, to: t.to });
        kinds.set(t.to, { kind, tag: t.tag });
    }
    return { kinds, pairs, fill, replace, keep, past };
}

/** Sunday offsets of every week the preview shows: the sources through the last target week. */
export function previewSundays(plan: CopyPlan, sunday: number): number[] {
    const first = Math.max(...sourceSundays(plan.source, sunday));
    const last = firstTargetSunday(plan.source, sunday) - 7 * (plan.weeks - 1);
    const out: number[] = [];
    for (let s = first; s >= last; s -= 7) out.push(s);
    return out;
}
