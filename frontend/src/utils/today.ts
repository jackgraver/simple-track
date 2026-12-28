import { shallowRef } from "vue";

/**
 * What day it is for the signed-in user, everywhere in the app. The server applies the same rule
 * (backend/internal/userday), so a day offset means the same day on both sides: the day in the
 * user's saved time zone, starting at 4 a.m. so a workout or snack past midnight still counts for
 * the day it belongs to.
 */
export const DAY_START_HOUR = 4;

/** Null uses the device's zone: before /auth/me answers, or for a zone this browser doesn't know. */
let zoneParts: Intl.DateTimeFormat | null = null;

function pad(n: number): string {
    return String(n).padStart(2, "0");
}

/** The calendar date `d` shows on this device, `YYYY-MM-DD`. */
export function localYmd(d: Date): string {
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function computeToday(now: Date): Date {
    let [year, month, day, hour] = [now.getFullYear(), now.getMonth(), now.getDate(), now.getHours()];
    if (zoneParts) {
        const p = Object.fromEntries(zoneParts.formatToParts(now).map((x) => [x.type, Number(x.value)]));
        [year, month, day, hour] = [p.year!, p.month! - 1, p.day!, p.hour!];
    }
    return new Date(year, month, hour < DAY_START_HOUR ? day - 1 : day);
}

const current = shallowRef(localYmd(computeToday(new Date())));

/** Re-reads the clock; computeds over `todayDate` re-run when the day changes. */
export function refreshToday(): void {
    current.value = localYmd(computeToday(new Date()));
}

/** Sets the user's saved time zone (from /auth/me, or after saving it in settings). */
export function setDayZone(timezone: string | null | undefined): void {
    zoneParts = null;
    if (timezone) {
        try {
            zoneParts = new Intl.DateTimeFormat("en-US", {
                timeZone: timezone,
                hourCycle: "h23",
                year: "numeric",
                month: "numeric",
                day: "numeric",
                hour: "numeric",
            });
        } catch {
            // Unknown here ("Local" from a dev server without TZ): the device's zone.
        }
    }
    refreshToday();
}

if (typeof document !== "undefined") {
    document.addEventListener("visibilitychange", refreshToday);
    window.addEventListener("focus", refreshToday);
    setInterval(refreshToday, 60_000);
}

/**
 * Today as a Date at midnight on this device, for calendar arithmetic. Without `now` it reads the
 * clock and tracks the day, so a computed over it moves on when the day does.
 */
export function todayDate(now?: Date): Date {
    if (!now) void current.value;
    return computeToday(now ?? new Date());
}

/** Today, `YYYY-MM-DD`. */
export function todayYmd(now?: Date): string {
    return localYmd(todayDate(now));
}
