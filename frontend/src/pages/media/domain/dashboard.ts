import type { MediaItem, MediaListParams, MediaStats, MediaStatus, MediaType } from "~/api/media/types";
import { parseYmd } from "~/utils/day";
import { LENGTH_UNITS, MEDIA_TYPE_PLURALS } from "../labels";

/** Up next chip order: the types most likely to have a queue first. */
const CHIP_ORDER: MediaType[] = ["anime", "tv", "book", "movie", "game", "comic", "album", "podcast", "other"];

export type UpNextChip = { value: MediaType | ""; label: string; count: number };

/** "All" plus one chip per type that has something planned. */
export function upNextChips(plannedByType: MediaStats["planned_by_type"]): UpNextChip[] {
    const types = CHIP_ORDER.filter((t) => (plannedByType[t] ?? 0) > 0);
    const total = types.reduce((sum, t) => sum + (plannedByType[t] ?? 0), 0);
    return [
        { value: "", label: "All", count: total },
        ...types.map((t) => ({ value: t, label: MEDIA_TYPE_PLURALS[t], count: plannedByType[t] ?? 0 })),
    ];
}

/** The planned queue (priority order) narrowed to one type, or all of it. Ranks count from 1 within what's shown. */
export function upNextQueue(planned: MediaItem[], type: MediaType | ""): MediaItem[] {
    return type ? planned.filter((it) => it.type === type) : planned;
}

/** The first planned save of a type: what to start after the one in progress. */
export function nextInType(planned: MediaItem[], type: MediaType): MediaItem | null {
    return planned.find((it) => it.type === type) ?? null;
}

/** Queue ids with `id` moved to the front, or null when it's already first. */
export function moveToTop(planned: MediaItem[], id: number): number[] | null {
    const ids = planned.map((it) => it.ID);
    if (!ids.includes(id) || ids[0] === id) return null;
    return [id, ...ids.filter((x) => x !== id)];
}

export type QueuePosition = { rank: number; of: number; typeRank: number; typeOf: number };

/** Where a planned save sits in the whole queue and in its type's queue (1 = next), or null. */
export function queuePosition(planned: MediaItem[], id: number): QueuePosition | null {
    const item = planned.find((it) => it.ID === id);
    if (!item) return null;
    const ofType = upNextQueue(planned, item.type);
    return { rank: planned.indexOf(item) + 1, of: planned.length, typeRank: ofType.indexOf(item) + 1, typeOf: ofType.length };
}

/** How much one quick "+" step adds, per type. Movies have no step: you watch one in a sitting. */
const STEPS: Partial<Record<MediaType, { amount: number; label: string }>> = {
    tv: { amount: 1, label: "+1 ep" },
    anime: { amount: 1, label: "+1 ep" },
    podcast: { amount: 1, label: "+1 ep" },
    book: { amount: 10, label: "+10 pg" },
    comic: { amount: 1, label: "+1" },
    game: { amount: 1, label: "+1 h" },
    album: { amount: 1, label: "+1" },
    other: { amount: 1, label: "+1" },
};

export type ProgressInfo = {
    /** 0–100, or null without a known length. */
    percent: number | null;
    /** "6/9 episodes", "142 pages", or "" with no progress at all. */
    label: string;
    /** How much is still to go, or null without a known length. */
    left: number | null;
    step: { label: string; next: number } | null;
};

export function progressInfo(item: Pick<MediaItem, "type" | "progress" | "length">): ProgressInfo {
    const done = item.progress ?? 0;
    const unit = LENGTH_UNITS[item.type];
    const length = item.length && item.length > 0 ? item.length : null;
    const percent = length ? Math.min(100, Math.round((100 * done) / length)) : null;
    const label = length ? `${done}/${length} ${unit}` : item.progress != null ? `${done} ${unit}` : "";
    const s = STEPS[item.type];
    const step = s && (length === null || done < length) ? { label: s.label, next: length ? Math.min(length, done + s.amount) : done + s.amount } : null;
    const left = length ? Math.max(0, length - done) : null;
    return { percent, label, left, step };
}

const MONTH_LETTERS = ["J", "F", "M", "A", "M", "J", "J", "A", "S", "O", "N", "D"];

export type MonthBar = { label: string; name: string; count: number; percent: number; current: boolean; future: boolean };

/** This year's finishes per month as bars, scaled to the busiest month. */
export function monthBars(byMonth: number[], now: Date): MonthBar[] {
    const max = Math.max(1, ...byMonth);
    return MONTH_LETTERS.map((label, m) => {
        const count = byMonth[m] ?? 0;
        return {
            label,
            name: new Date(now.getFullYear(), m, 1).toLocaleString("en", { month: "long" }),
            count,
            percent: Math.round((100 * count) / max),
            current: m === now.getMonth(),
            future: m > now.getMonth(),
        };
    });
}

/** "9 movies · 6 books · 4 TV", biggest first. */
export function typeBreakdown(byType: MediaStats["completed_by_type"]): string {
    return (Object.entries(byType) as [MediaType, number][])
        .filter(([, n]) => n > 0)
        .sort((a, b) => b[1] - a[1])
        .map(([t, n]) => `${n} ${t === "tv" ? "TV" : MEDIA_TYPE_PLURALS[t].toLowerCase()}`)
        .join(" · ");
}

export const ARCHIVE_STATUSES = ["on_hold", "dropped"] as const satisfies MediaStatus[];

export function archiveCount(byStatus: MediaStats["by_status"]): number {
    return ARCHIVE_STATUSES.reduce((sum, s) => sum + (byStatus[s] ?? 0), 0);
}

/** "Dec 3" for a finished date in this year, "Dec 3, 2024" otherwise. */
export function shortDate(iso: string | null, now: Date): string {
    if (!iso) return "";
    const d = parseYmd(iso.slice(0, 10));
    if (Number.isNaN(d.getTime())) return "";
    const opts: Intl.DateTimeFormatOptions = { month: "short", day: "numeric" };
    if (d.getFullYear() !== now.getFullYear()) opts.year = "numeric";
    return d.toLocaleDateString("en", opts);
}

/** Time from `fromIso` to `to` in the largest whole unit: "same day", "3 days", "2 weeks", "4 months". */
export function elapsed(fromIso: string | null, to: Date): string {
    if (!fromIso) return "";
    const from = parseYmd(fromIso.slice(0, 10));
    const end = new Date(to.getFullYear(), to.getMonth(), to.getDate());
    if (Number.isNaN(from.getTime())) return "";
    const days = Math.max(0, Math.round((end.getTime() - from.getTime()) / 86_400_000));
    const [n, unit] = days < 14 ? [days, "day"] : days < 60 ? [Math.floor(days / 7), "week"] : days < 730 ? [Math.floor(days / 30), "month"] : [Math.floor(days / 365), "year"];
    if (n === 0) return "same day";
    return `${n} ${unit}${n === 1 ? "" : "s"}`;
}

/** The whole planned queue in priority order: Up next, "Next in" and per-type ranks all read it. */
export const PLANNED_QUEUE = { status: "planned", sort: "priority" } as const satisfies MediaListParams;
