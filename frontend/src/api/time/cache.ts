import { addDays, type Ymd } from "~/utils/day";
import { DAY_START_HOUR } from "~/utils/today";
import type { TimeBlock } from "./types";

const dayStart = (day: Ymd) => `${day}T${String(DAY_START_HOUR).padStart(2, "0")}:00`;

/** Puts the server's copy in a cached list for the days `from` to `to`, or takes it out once it was moved elsewhere. */
export function upsertBlock(list: TimeBlock[], block: TimeBlock, from: Ymd, to: Ymd): TimeBlock[] {
    const others = removeBlock(list, block.id);
    if (block.starts_at >= dayStart(addDays(to, 1)) || block.ends_at <= dayStart(from)) return others;
    return [...others, block].sort((a, b) => (a.starts_at < b.starts_at ? -1 : a.starts_at > b.starts_at ? 1 : a.id - b.id));
}

export function removeBlock(list: TimeBlock[], id: number): TimeBlock[] {
    return list.filter((b) => b.id !== id);
}
