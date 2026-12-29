/**
 * A calendar day, `YYYY-MM-DD`: a label, not a moment. Days compare and sort as text (`a < b`).
 * A plain `string` isn't one: check it with `toYmd` where it enters the app (URL, input, storage).
 */
export type Ymd = `${number}-${number}-${number}`;

/** What a clock on the wall shows, `2026-12-28T09:00`, with no zone. Compares and sorts as text. */
export type WallTime = `${Ymd}T${number}:${number}`;

const DAY_MS = 86_400_000;

function utcMs(day: Ymd): number {
    const [y, m, d] = day.split("-").map(Number);
    return Date.UTC(y!, m! - 1, d);
}

function fromUtcMs(ms: number): Ymd {
    return new Date(ms).toISOString().slice(0, 10) as Ymd;
}

/** `raw` if it is a day on the calendar, else null. */
export function toYmd(raw: unknown): Ymd | null {
    if (typeof raw !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(raw)) return null;
    return fromUtcMs(utcMs(raw as Ymd)) === raw ? (raw as Ymd) : null;
}

/** The calendar day `d` shows on this device. */
export function localYmd(d: Date): Ymd {
    const pad = (n: number) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` as Ymd;
}

/** Midnight on this device for a day. `new Date(day)` reads it as UTC, the day before west of it. */
export function parseYmd(day: Ymd): Date {
    const [y, m, d] = day.split("-").map(Number);
    return new Date(y!, m! - 1, d);
}

export function addDays(day: Ymd, n: number): Ymd {
    return fromUtcMs(utcMs(day) + n * DAY_MS);
}

/** Days from `from` to `to`, negative when `to` is earlier. */
export function daysBetween(from: Ymd, to: Ymd): number {
    return (utcMs(to) - utcMs(from)) / DAY_MS;
}

/** 0 = Sunday. */
export function weekdayOf(day: Ymd): number {
    return new Date(utcMs(day)).getUTCDay();
}

/** The Sunday on or before `day`. */
export function startOfWeek(day: Ymd): Ymd {
    return addDays(day, -weekdayOf(day));
}

/** For many labels at once, reuse one formatter: `fmt.format(parseYmd(day))`. */
export function formatYmd(day: Ymd, options: Intl.DateTimeFormatOptions, locale?: string): string {
    return parseYmd(day).toLocaleDateString(locale, options);
}
