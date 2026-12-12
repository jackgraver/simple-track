import type { BlockType, Frequency, NotDueItem } from "~/api/workout/types";

export const EVERY_SESSION: Frequency = { every_n: 1, every_offset: 0 };
export const MAX_EVERY_N = 12;

const BLOCK_NAMES: Record<BlockType, string> = { mobility: "Mobility", lifts: "Lifts", cardio: "Cardio" };

export function frequencyOf(f: Frequency | undefined | null): Frequency {
    return f && f.every_n > 1 ? f : EVERY_SESSION;
}

export function sameFrequency(a: Frequency, b: Frequency): boolean {
    return a.every_n === b.every_n && a.every_offset === b.every_offset;
}

export function ordinal(n: number): string {
    const tens = n % 100;
    if (tens >= 11 && tens <= 13) return `${n}th`;
    return `${n}${{ 1: "st", 2: "nd", 3: "rd" }[n % 10] ?? "th"}`;
}

/** "" for every session, else "Every 3rd session". */
export function frequencyLabel(f: Frequency | undefined | null): string {
    const { every_n } = frequencyOf(f);
    if (every_n === 2) return "Every other session";
    return every_n > 1 ? `Every ${ordinal(every_n)} session` : "";
}

/** Which sessions of the routine it falls on: "Sessions 2, 5, 8, …". */
export function sessionsHint(f: Frequency): string {
    const { every_n, every_offset } = frequencyOf(f);
    if (every_n <= 1) return "Every session";
    const first = every_offset + 1;
    return `Sessions ${[first, first + every_n, first + 2 * every_n].join(", ")}, …`;
}

/** Changing how often keeps the offset when it still fits, else starts on the first session. */
export function withEveryN(f: Frequency, everyN: number): Frequency {
    return { every_n: everyN, every_offset: f.every_offset < everyN ? f.every_offset : 0 };
}

function nextInText(n: number): string {
    return n <= 1 ? "next session" : `in ${n} sessions`;
}

/** "1RM test (in 2 sessions) · Mobility (next session)". */
export function notDueLine(items: NotDueItem[]): string {
    return items
        .map((i) => {
            const name = i.name.trim() || (i.block_type ? BLOCK_NAMES[i.block_type] : "Block");
            return `${name} (${nextInText(i.next_in)})`;
        })
        .join(" · ");
}
