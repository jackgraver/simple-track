import { localYmd, todayDate } from "~/utils/today";

/**
 * Day offsets (0 = today, 1 = yesterday, -1 = tomorrow, as the gym pages and the backend use them)
 * versus absolute `YYYY-MM-DD` dates. Cache keys and mutation variables use dates; the offset only
 * exists at the HTTP edge. It is recomputed from the date when a request is sent, so a request that
 * starts after the day changes still targets the day it was made for.
 */

const MS_PER_DAY = 86_400_000;

/** Date for a day offset, e.g. `offsetToDate(1)` is yesterday. Reactive without `now` (see `todayDate`). */
export function offsetToDate(offset: number, now?: Date): string {
    const today = todayDate(now);
    return localYmd(new Date(today.getFullYear(), today.getMonth(), today.getDate() - offset));
}

/** Day offset of `date` from today, as the server counts its `offset` param. */
export function dateToOffset(date: string, now?: Date): number {
    const [y, m, d] = date.split("-").map(Number);
    const today = todayDate(now);
    return Math.round((Date.UTC(today.getFullYear(), today.getMonth(), today.getDate()) - Date.UTC(y, m - 1, d)) / MS_PER_DAY);
}

/**
 * Query params that name a day for the workout endpoints. `date` names the day outright, the same
 * way `POST /workout/sets` reads its body date. `offset` is kept for servers
 * that predate the `date` param.
 */
export function dayParams(date: string): { offset: number; date: string } {
    return { offset: dateToOffset(date), date };
}
