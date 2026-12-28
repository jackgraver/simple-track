import { addDays, daysBetween, type Ymd } from "~/utils/day";
import { todayYmd } from "~/utils/today";

/**
 * Day offsets (0 = today, 1 = yesterday, -1 = tomorrow, as the page URLs use them) versus days.
 * Cache keys, mutation variables and gym requests use days, so a request sent after the day changes
 * still targets the day it was made for. Diet requests still send an offset.
 */

/** The day at an offset, e.g. `offsetToDate(1)` is yesterday. Reactive without `now` (see `todayDate`). */
export function offsetToDate(offset: number, now?: Date): Ymd {
    return addDays(todayYmd(now), -offset);
}

/** Day offset of `date` from today. TODO(simple-track-142.6): take a Ymd once diet's days are typed. */
export function dateToOffset(date: string, now?: Date): number {
    return daysBetween(date as Ymd, todayYmd(now));
}
