import type { TimeBlock, TimeKind } from "~/api/time/types";
import { addDays, daysBetween, type WallTime, type Ymd } from "~/utils/day";
import { DAY_START_HOUR } from "~/utils/today";

/** Within a day, times are minutes after its midnight: 25:30 is 1:30 the next morning. */
export const DAY_FROM = DAY_START_HOUR * 60;
export const DAY_TO = DAY_FROM + 24 * 60;
/** Times are picked in quarter hours. */
export const STEP = 15;

export function minutesOn(day: Ymd, at: WallTime): number {
    const [date, time] = at.split("T") as [Ymd, string];
    const [h, m] = time.split(":").map(Number);
    return daysBetween(day, date) * 24 * 60 + h! * 60 + m!;
}

export function wallTimeOn(day: Ymd, minutes: number): WallTime {
    const days = Math.floor(minutes / (24 * 60));
    const rest = minutes - days * 24 * 60;
    const pad = (n: number) => String(n).padStart(2, "0");
    return `${addDays(day, days)}T${pad(Math.floor(rest / 60))}:${pad(rest % 60)}` as WallTime;
}

const clock = new Intl.DateTimeFormat(undefined, { hour: "numeric", minute: "2-digit", timeZone: "UTC" });
const hour = new Intl.DateTimeFormat(undefined, { hour: "numeric", timeZone: "UTC" });

export const formatClock = (minutes: number) => clock.format(minutes * 60_000);
export const formatHour = (minutes: number) => hour.format(minutes * 60_000);
export const formatRange = (from: number, to: number) => `${formatClock(from)} – ${formatClock(to)}`;

export function formatDuration(minutes: number): string {
    const h = Math.floor(minutes / 60);
    const m = minutes % 60;
    return [h ? `${h}h` : "", m || !h ? `${m}m` : ""].filter(Boolean).join(" ");
}

/** A block as this day sees it: `from` and `to` stop at the day's edges. */
export type Span = { block: TimeBlock; from: number; to: number };

/** A column of the timeline: one kind of block on one day. */
export type Lane = { key: string; kind: TimeKind; day: Ymd };

export function spansOf(blocks: TimeBlock[], kind: TimeKind, day: Ymd): Span[] {
    return blocks
        .filter((b) => b.kind === kind)
        .map((block) => ({
            block,
            from: Math.max(DAY_FROM, minutesOn(day, block.starts_at)),
            to: Math.min(DAY_TO, minutesOn(day, block.ends_at)),
        }))
        .filter((s) => s.to > s.from)
        .sort((a, b) => a.from - b.from);
}

/**
 * Where "now" is on `day`: null on a day still to come, the end of the day on one that's over.
 */
export function nowOn(day: Ymd, today: Ymd, now: WallTime): number | null {
    if (day > today) return null;
    return day < today ? DAY_TO : minutesOn(day, now);
}

export type ToLog = {
    /** The stretch since the last thing logged. */
    since: number;
    until: number;
    /** The first planned block in it, as far as it has got. */
    suggestion: Span | null;
};

/** What there is to log up to `now`: null when it's up to date, or nothing says where to start from. */
export function toLog(planned: Span[], actual: Span[], now: number): ToLog | null {
    const until = Math.round(now / STEP) * STEP;
    const since = actual.length ? Math.max(...actual.map((s) => s.to)) : planned[0]?.from;
    if (since === undefined || until - since < STEP) return null;
    const suggestion = planned
        .map((s) => ({ ...s, from: Math.max(s.from, since), to: Math.min(s.to, until) }))
        .find((s) => s.to - s.from >= STEP);
    return { since, until, suggestion: suggestion ?? null };
}

/** The logged block that `suggestion` carries on from, so confirming a long block twice doesn't split it. */
export function continues(actual: Span[], suggestion: Span): Span | undefined {
    return actual.find((s) => s.to === suggestion.from && s.block.planned_block_id === suggestion.block.id);
}

export type LogRow = Span | { gap: true; from: number; to: number };

/** Logged blocks with the untracked stretches between them, and after the last one up to `until`. */
export function withGaps(actual: Span[], until: number | null): LogRow[] {
    const rows: LogRow[] = [];
    let at: number | null = null;
    for (const span of actual) {
        if (at !== null && span.from > at) rows.push({ gap: true, from: at, to: span.from });
        rows.push(span);
        at = span.to;
    }
    if (at !== null && until !== null && until - at >= STEP) rows.push({ gap: true, from: at, to: until });
    return rows;
}

export type CategoryTotal = { categoryId: number; planned: number; actual: number };

/** Minutes per category, most logged first. */
export function totals(planned: Span[], actual: Span[]): CategoryTotal[] {
    const byId = new Map<number, CategoryTotal>();
    const add = (kind: TimeKind) => (s: Span) => {
        const id = s.block.category_id;
        const row = byId.get(id) ?? { categoryId: id, planned: 0, actual: 0 };
        row[kind] += s.to - s.from;
        byId.set(id, row);
    };
    planned.forEach(add("planned"));
    actual.forEach(add("actual"));
    return [...byId.values()].sort((a, b) => b.actual - a.actual || b.planned - a.planned);
}

/** The free stretch around `at`, starting there and at most an hour long; null when something is there. */
export function freeSlot(spans: Span[], at: number): { from: number; to: number } | null {
    const from = Math.floor(at / STEP) * STEP;
    if (spans.some((s) => s.from <= from && s.to > from)) return null;
    const next = Math.min(DAY_TO, ...spans.filter((s) => s.from > from).map((s) => s.from));
    return { from, to: Math.min(from + 60, next) };
}

/**
 * Where a new block goes by default: after the last one, else at `start`. A night's sleep reaches the
 * end of the day, so when nothing is free from there on it's the day's first free time.
 */
export function defaultSlot(spans: Span[], start: number): { from: number; to: number } {
    const ends = spans.filter((s) => s.to < DAY_TO).map((s) => s.to);
    const first = Math.floor((ends.length ? Math.max(...ends) : start) / STEP) * STEP;
    for (let i = 0; i < DAY_TO - DAY_FROM; i += STEP) {
        const at = DAY_FROM + ((first - DAY_FROM + i) % (DAY_TO - DAY_FROM));
        const slot = freeSlot(spans, at);
        if (slot) return slot;
    }
    return { from: first, to: first + 60 };
}

/** The hours the timeline shows: 7 to 23, stretched to fit what's there. */
export function visibleHours(spans: Span[], now: number | null): { from: number; to: number } {
    const marks = now === null ? [] : [now];
    const from = Math.min(7 * 60, ...spans.map((s) => s.from), ...marks);
    const to = Math.max(23 * 60, ...spans.map((s) => s.to), ...marks);
    return { from: Math.floor(from / 60) * 60, to: Math.ceil(to / 60) * 60 };
}
