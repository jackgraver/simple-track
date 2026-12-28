import { localYmd, todayDate } from "~/utils/today";

/**
 * Day offsets (0 = today, 1 = yesterday, -1 = tomorrow, as the page URLs use them) versus absolute
 * `YYYY-MM-DD` dates. Cache keys, mutation variables and gym requests use dates, so a request sent
 * after the day changes still targets the day it was made for. Diet requests still send an offset.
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
