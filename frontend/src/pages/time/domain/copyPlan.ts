import type { CopyPair, CopyResult, TimeBlock } from "~/api/time/types";
import { addDays, startOfWeek, type Ymd } from "~/utils/day";

export const weekDays = (sunday: Ymd): Ymd[] => Array.from({ length: 7 }, (_, i) => addDays(sunday, i));

/** Each day of the week before `sunday` onto the same weekday, leaving out days that are over. */
export function fromLastWeek(sunday: Ymd, today: Ymd): CopyPair[] {
    return weekDays(sunday)
        .filter((to) => to >= today)
        .map((to) => ({ from: addDays(to, -7), to }));
}

/** The weeks a day can be copied into: its own and the next, or from today's week on when it's older. */
export function copyTargets(source: Ymd, today: Ymd): Ymd[][] {
    const first = startOfWeek(source < today ? today : source);
    return [first, addDays(first, 7)].map((sunday) => weekDays(sunday).filter((d) => d >= today && d !== source)).filter((week) => week.length);
}

/** What repeating a block on `days` days made. */
export function repeatMessage(created: TimeBlock[], days: number): string {
    const filled = new Set(created.map((b) => b.starts_at.slice(0, 10))).size;
    if (!filled) return "Nothing added: something is already planned at that time";
    const full = days - filled;
    return `Repeated on ${filled} ${filled === 1 ? "day" : "days"}${full > 0 ? `, ${full} had no room` : ""}`;
}

const blocks = (n: number) => `${n} ${n === 1 ? "block" : "blocks"}`;

export function copyMessage({ created_ids: { length: copied }, skipped }: CopyResult): string {
    if (!copied) return skipped ? "Nothing copied: something is already planned at those times" : "Nothing planned to copy";
    return `Copied ${blocks(copied)}${skipped ? `, left out ${skipped} that overlapped your plan` : ""}`;
}
