import { reconcileByDay, revertUpsertByDay, saveWeightPatch } from "~/api/tracking/cache/logs";
import type { BodyWeightLog, WeightLogsPage } from "~/api/tracking/types";
import { addDays, type Ymd } from "~/utils/day";

/** Days from `from` to `to`, both included. */
export type Span = { from: Ymd; to: Ymd };

/** Before any log: the start of a span over the whole history. */
export const FIRST_DAY: Ymd = "1900-01-01";

/** The weight logs loaded so far. A day inside `spans` without a log has none on the server either. */
export type WeightHistory = {
    /** Newest first. */
    logs: BodyWeightLog[];
    /** The day of the oldest log of all, which may be outside `spans`. */
    first: Ymd | null;
    /** The newest log of all, which may be outside `spans`. */
    latest: BodyWeightLog | null;
    /** Sorted, and never touching each other. */
    spans: Span[];
};

const contains = (span: Span, day: Ymd) => span.from <= day && day <= span.to;

/** `span` added to `spans`, joined with the ones it overlaps or touches. */
export function addSpan(spans: Span[], span: Span): Span[] {
    const apart = spans.filter((s) => addDays(s.to, 1) < span.from || addDays(span.to, 1) < s.from);
    const joined = [span, ...spans.filter((s) => !apart.includes(s))];
    const from = joined.map((s) => s.from).sort()[0]!;
    const to = joined.map((s) => s.to).sort().reverse()[0]!;
    return [...apart, { from, to }].sort((a, b) => a.from.localeCompare(b.from));
}

/** The parts of `want` that no span covers. */
export function missingSpans(spans: Span[], want: Span): Span[] {
    const gaps: Span[] = [];
    let from = want.from;
    for (const s of spans) {
        if (s.to < from || s.from > want.to) continue;
        if (s.from > from) gaps.push({ from, to: addDays(s.from, -1) });
        from = addDays(s.to, 1);
    }
    if (from <= want.to) gaps.push({ from, to: want.to });
    return gaps;
}

export const hasSpan = (history: WeightHistory | undefined, want: Span): boolean =>
    !!history && missingSpans(history.spans, want).length === 0;

/** Put freshly fetched spans into the history, replacing what it held for those days. */
export function addFetched(
    old: WeightHistory | undefined,
    fetched: { span: Span; page: WeightLogsPage }[],
): WeightHistory {
    const kept = (old?.logs ?? []).filter((l) => !fetched.some((f) => contains(f.span, l.date)));
    return {
        logs: [...kept, ...fetched.flatMap((f) => f.page.logs)].sort((a, b) => b.date.localeCompare(a.date)),
        first: fetched.length ? fetched[0]!.page.first : (old?.first ?? null),
        latest: fetched.length ? fetched[0]!.page.latest : (old?.latest ?? null),
        spans: fetched.reduce((spans, f) => addSpan(spans, f.span), old?.spans ?? []),
    };
}

const newer = (row: BodyWeightLog, latest: BodyWeightLog | null) => (!latest || row.date >= latest.date ? row : latest);

const earlier = (day: Ymd, first: Ymd | null) => (!first || day < first ? day : first);

export function saveWeightInHistory(old: WeightHistory, v: { date: Ymd; weightLbs: number }): WeightHistory {
    const logs = saveWeightPatch(old.logs, v);
    const saved = logs.find((l) => l.date === v.date)!;
    return { ...old, logs, first: earlier(v.date, old.first), latest: newer(saved, old.latest) };
}

/** When the first or latest log goes, the nearest loaded one stands in until the refetch. */
export function deleteWeightInHistory(old: WeightHistory, date: Ymd): WeightHistory {
    const logs = old.logs.filter((l) => l.date !== date);
    return {
        ...old,
        logs,
        first: old.first === date ? (logs[logs.length - 1]?.date ?? null) : old.first,
        latest: old.latest?.date === date ? (logs[0] ?? null) : old.latest,
    };
}

/** Undo a save or delete of `date`, leaving other days and what was loaded meanwhile alone. */
export function revertWeightInHistory(cur: WeightHistory, date: Ymd, snapshot: WeightHistory): WeightHistory {
    const before = snapshot.latest?.date === date ? snapshot.latest : null;
    const latest = cur.latest?.date === date ? snapshot.latest : before ? newer(before, cur.latest) : cur.latest;
    const first = cur.first === date ? snapshot.first : snapshot.first === date ? earlier(date, cur.first) : cur.first;
    return { ...cur, logs: revertUpsertByDay(cur.logs, date, snapshot.logs), first, latest };
}

export function reconcileWeightInHistory(cur: WeightHistory, saved: BodyWeightLog): WeightHistory {
    return { ...cur, logs: reconcileByDay(cur.logs, saved), first: earlier(saved.date, cur.first), latest: newer(saved, cur.latest) };
}
