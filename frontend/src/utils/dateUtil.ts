import { localYmd, parseYmd, type Ymd } from "./day";

// Reused formatters: building one per call (what toLocale*String does) is slow, and the activity
// heatmap formats ~700 labels per render.
const MONTH_SHORT = new Intl.DateTimeFormat("en-US", { month: "short" });
const MONTH_LONG = new Intl.DateTimeFormat("en-US", { month: "long" });
const WEEKDAY_LONG = new Intl.DateTimeFormat("en-US", { weekday: "long" });

function dayOfMonth(date: Date): string {
    const day = date.getDate();
    if (day >= 11 && day <= 13) return `${day}th`;
    return `${day}${{ 1: "st", 2: "nd", 3: "rd" }[day % 10] ?? "th"}`;
}

/** "Dec 7th" for a moment (an ISO timestamp), on this device. */
export function formatDate(isoDate: string): string {
    const date = new Date(isoDate);
    return `${MONTH_SHORT.format(date)} ${dayOfMonth(date)}`;
}

/** "Monday December 7th, 2026". */
export function formatDateLong(day: Ymd): string {
    const date = parseYmd(day);
    return `${WEEKDAY_LONG.format(date)} ${MONTH_LONG.format(date)} ${dayOfMonth(date)}, ${date.getFullYear()}`;
}

/** The same day `months` months before `from`, clamped to the end of a shorter month (Mar 31 - 1 → Feb 28). */
export function ymdMonthsAgo(months: number, from: Date = new Date()): Ymd {
    const y = from.getFullYear();
    const m = from.getMonth() - months;
    const daysInTarget = new Date(y, m + 1, 0).getDate();
    return localYmd(new Date(y, m, Math.min(from.getDate(), daysInTarget)));
}

export function parseDietDayOffsetQuery(raw: unknown): number {
    const s = Array.isArray(raw) ? raw[0] : raw;
    if (typeof s !== "string") return 0;
    const v = Number.parseInt(s, 10);
    return Number.isNaN(v) ? 0 : v;
}

export function withDietDayOffsetQuery(
    offset: number,
    query: Record<string, string>,
): Record<string, string> {
    if (offset === 0) return query;
    return { ...query, offset: String(offset) };
}

/**
 * Where a week strip's arrows (or a swipe) land: the new week's Sunday, or today when that week
 * is the current one. `sundayOffset` is the shown week's Sunday as a day offset (0 = today,
 * positive = past); `step` is 1 for the next week, -1 for the previous one.
 */
export function weekLandingOffset(sundayOffset: number, step: 1 | -1): number {
    const sunday = sundayOffset - 7 * step;
    return sunday >= 0 && sunday <= 6 ? 0 : sunday;
}
