import { shallowRef } from "vue";

/**
 * Day offsets (0 = today, 1 = yesterday, -1 = tomorrow, as the gym pages and the backend use them)
 * versus absolute `YYYY-MM-DD` dates. Cache keys and mutation variables use dates; the offset only
 * exists at the HTTP edge. It is recomputed from the date when a request is sent, so a request that
 * starts after midnight still targets the day it was made for.
 */

const MS_PER_DAY = 86_400_000;

function pad(n: number): string {
    return String(n).padStart(2, "0");
}

function localDateString(d: Date): string {
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

/**
 * The gym day rolls over at 4 a.m., not midnight: a session that runs past midnight stays on the day
 * it started, and a page reopened the next morning moves to the new day.
 */
const GYM_DAY_ROLLOVER_HOURS = 4;

function gymDay(now: Date): Date {
    const shifted = new Date(now.getTime() - GYM_DAY_ROLLOVER_HOURS * 3_600_000);
    return new Date(shifted.getFullYear(), shifted.getMonth(), shifted.getDate());
}

const gymToday = shallowRef(localDateString(gymDay(new Date())));

/** Re-reads the clock; computeds over `offsetToDate` re-run when the gym day changes. */
export function refreshGymToday(): void {
    const today = localDateString(gymDay(new Date()));
    if (today !== gymToday.value) gymToday.value = today;
}

if (typeof document !== "undefined") {
    document.addEventListener("visibilitychange", refreshGymToday);
    window.addEventListener("focus", refreshGymToday);
    setInterval(refreshGymToday, 60_000);
}

/**
 * Gym date for a day offset, e.g. `offsetToDate(1)` is the gym day before today. Without `now` it
 * reads the clock and tracks the gym day, so a computed over it moves to the new day after the rollover.
 */
export function offsetToDate(offset: number, now?: Date): string {
    if (!now) void gymToday.value;
    const today = gymDay(now ?? new Date());
    return localDateString(new Date(today.getFullYear(), today.getMonth(), today.getDate() - offset));
}

/** Calendar-day offset of `date` from `now` (midnight rollover), as the server counts its `offset` param. */
export function dateToOffset(date: string, now: Date = new Date()): number {
    const [y, m, d] = date.split("-").map(Number);
    const target = Date.UTC(y, m - 1, d);
    const today = Date.UTC(now.getFullYear(), now.getMonth(), now.getDate());
    return Math.round((today - target) / MS_PER_DAY);
}

/**
 * Query params that name a day for the workout endpoints. `date` is read by the server as its own
 * local calendar day, the same way `POST /workout/sets` reads its body date, so reads and writes
 * agree even when the client's time zone differs from the server's. `offset` is kept for servers
 * that predate the `date` param.
 */
export function dayParams(date: string): { offset: number; date: string } {
    return { offset: dateToOffset(date), date };
}
