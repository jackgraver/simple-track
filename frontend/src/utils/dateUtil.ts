import { addDays, localYmd, parseYmd, type Ymd } from "./day";
import { todayDate, todayYmd } from "./today";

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

/**
 * "Monday December 7th, 2026" for a day.
 * TODO(simple-track-142.6): take a Ymd; diet still adds a time to its days.
 */
export function formatDateLong(day: string): string {
    const date = parseYmd(day.slice(0, 10));
    return `${WEEKDAY_LONG.format(date)} ${MONTH_LONG.format(date)} ${dayOfMonth(date)}, ${date.getFullYear()}`;
}

/**
 * `YYYY-MM-DD` for today minus `offsetDays` (0 = today).
 * TODO(simple-track-142.6): only diet uses it; replace it with `offsetToDate` (api/workout/dates.ts).
 */
export function ymdForDayOffset(offsetDays: number): string {
    return addDays(todayYmd(), -offsetDays);
}

/** The same day `months` months before `from`, clamped to the end of a shorter month (Mar 31 - 1 → Feb 28). */
export function ymdMonthsAgo(months: number, from: Date = new Date()): Ymd {
    const y = from.getFullYear();
    const m = from.getMonth() - months;
    const daysInTarget = new Date(y, m + 1, 0).getDate();
    return localYmd(new Date(y, m, Math.min(from.getDate(), daysInTarget)));
}

/** Noon on today minus `offsetDays` (past → larger offset). */
export function dateAtDietDayOffset(offsetDays: number): Date {
    const today = todayDate();
    return new Date(today.getFullYear(), today.getMonth(), today.getDate() - offsetDays, 12);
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
