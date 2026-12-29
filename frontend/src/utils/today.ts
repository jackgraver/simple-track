import { shallowRef } from "vue";
import { addDays, daysBetween, localYmd, type WallTime, type Ymd } from "./day";

/**
 * What day it is for the signed-in user, everywhere in the app. The server applies the same rule
 * (backend/internal/userday), so both sides mean the same day: the day in the
 * user's saved time zone, starting at 4 a.m. so a workout or snack past midnight still counts for
 * the day it belongs to.
 */
export const DAY_START_HOUR = 4;

/** Null uses the device's zone: before /auth/me answers, or for a zone this browser doesn't know. */
let zoneParts: Intl.DateTimeFormat | null = null;

/** Year, month (0-based), day, hour and minute on the user's clock. */
function clockParts(now: Date): [number, number, number, number, number] {
    if (!zoneParts) return [now.getFullYear(), now.getMonth(), now.getDate(), now.getHours(), now.getMinutes()];
    const p = Object.fromEntries(zoneParts.formatToParts(now).map((x) => [x.type, Number(x.value)]));
    return [p.year!, p.month! - 1, p.day!, p.hour!, p.minute!];
}

function computeToday(now: Date): Ymd {
    const [year, month, day, hour] = clockParts(now);
    return localYmd(new Date(year, month, hour < DAY_START_HOUR ? day - 1 : day));
}

function computeWallTime(now: Date): WallTime {
    const [year, month, day, hour, minute] = clockParts(now);
    const pad = (n: number) => String(n).padStart(2, "0");
    return `${localYmd(new Date(year, month, day))}T${pad(hour)}:${pad(minute)}` as WallTime;
}

const current = shallowRef(computeToday(new Date()));
const currentWallTime = shallowRef(computeWallTime(new Date()));

/** Re-reads the clock; computeds over `todayYmd` re-run when the day changes. */
export function refreshToday(): void {
    const now = new Date();
    current.value = computeToday(now);
    currentWallTime.value = computeWallTime(now);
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
                minute: "numeric",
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
 * Today, or the day at `now`. Without `now` it is the day the whole screen shows, reactive and
 * updated by `refreshToday` rather than read from the clock, so an action can't resolve to another
 * day than the one it was tapped on.
 */
export function todayYmd(now?: Date): Ymd {
    return now ? computeToday(now) : current.value;
}

/** What the user's clock shows, or showed at `now`. Without `now` it is reactive, on the same tick as `todayYmd`. */
export function nowWallTime(now?: Date): WallTime {
    return now ? computeWallTime(now) : currentWallTime.value;
}

/**
 * The day at an offset as page URLs use them: 0 = today, 1 = yesterday, -1 = tomorrow. Requests,
 * cache keys and mutation variables carry the day itself.
 */
export function offsetToDate(offset: number, now?: Date): Ymd {
    return addDays(todayYmd(now), -offset);
}

export function dateToOffset(date: Ymd, now?: Date): number {
    return daysBetween(date, todayYmd(now));
}
