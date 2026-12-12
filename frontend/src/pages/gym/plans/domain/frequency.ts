import type { BlockType, Frequency, FrequencyUnit, NotDueItem, PlanSessions } from "~/api/workout/types";

export const EVERY_SESSION: Frequency = { every_n: 1, every_offset: 0, every_unit: "session" };
export const MAX_EVERY_N: Record<FrequencyUnit, number> = { session: 12, week: 12, month: 12 };

const BLOCK_NAMES: Record<BlockType, string> = { mobility: "Mobility", lifts: "Lifts", cardio: "Cardio" };
const MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

export function frequencyOf(f: Frequency | undefined | null): Frequency {
    const unit = f?.every_unit ?? "session";
    if (!f || (unit === "session" && f.every_n <= 1)) return EVERY_SESSION;
    return { every_n: Math.max(1, f.every_n), every_offset: f.every_offset, every_unit: unit };
}

export function sameFrequency(a: Frequency, b: Frequency): boolean {
    const x = frequencyOf(a);
    const y = frequencyOf(b);
    return x.every_n === y.every_n && x.every_offset === y.every_offset && x.every_unit === y.every_unit;
}

export function ordinal(n: number): string {
    const tens = n % 100;
    if (tens >= 11 && tens <= 13) return `${n}th`;
    return `${n}${{ 1: "st", 2: "nd", 3: "rd" }[n % 10] ?? "th"}`;
}

/** "" for every session, else "Every 3rd session", "Every 2 weeks", "First session of the month". */
export function frequencyLabel(f: Frequency | undefined | null): string {
    const { every_n: n, every_unit: unit } = frequencyOf(f);
    if (unit === "session") {
        if (n === 1) return "";
        return n === 2 ? "Every other session" : `Every ${ordinal(n)} session`;
    }
    if (n === 1) return `First session of the ${unit}`;
    return `Every ${n} ${unit}s`;
}

export type PresetKey = "every" | "other" | "third" | "fortnight" | "month" | "custom";

export const PRESETS: { key: Exclude<PresetKey, "custom">; label: string; unit: FrequencyUnit; n: number }[] = [
    { key: "every", label: "Every session", unit: "session", n: 1 },
    { key: "other", label: "Every other session", unit: "session", n: 2 },
    { key: "third", label: "Every 3rd session", unit: "session", n: 3 },
    { key: "fortnight", label: "Every 2 weeks", unit: "week", n: 2 },
    { key: "month", label: "First session of the month", unit: "month", n: 1 },
];

export function presetOf(f: Frequency): PresetKey {
    const { every_n, every_unit } = frequencyOf(f);
    return PRESETS.find((p) => p.unit === every_unit && p.n === every_n)?.key ?? "custom";
}

/** What "next time" is measured against: today (YYYY-MM-DD) and the routine's sessions, if known. */
export type Now = { today: string; sessions: PlanSessions | null | undefined };

const DAY_MS = 86_400_000;
const EPOCH_SUNDAY = Date.UTC(1970, 0, 4) / DAY_MS;

function dayNumber(date: string): number {
    const [y, m, d] = date.split("-").map(Number);
    return Date.UTC(y, m - 1, d) / DAY_MS;
}

function dateOf(day: number): string {
    return new Date(day * DAY_MS).toISOString().slice(0, 10);
}

/** Week (Sunday to Saturday) or month index since the epoch, as the server counts them. */
export function periodOf(date: string, unit: "week" | "month"): number {
    if (unit === "month") {
        const [y, m] = date.split("-").map(Number);
        return y * 12 + m - 1;
    }
    const day = dayNumber(date);
    const sunday = day - new Date(day * DAY_MS).getUTCDay();
    return Math.round((sunday - EPOCH_SUNDAY) / 7);
}

export function periodStart(p: number, unit: "week" | "month"): string {
    if (unit === "month") return `${Math.floor(p / 12)}-${String((p % 12) + 1).padStart(2, "0")}-01`;
    return dateOf(EPOCH_SUNDAY + 7 * p);
}

const mod = (a: number, n: number) => ((a % n) + n) % n;

function shortDate(date: string): string {
    const [, m, d] = date.split("-").map(Number);
    return `${d} ${MONTHS[m - 1].slice(0, 3)}`;
}

/** How a period j steps from now reads: "this week", "next month", "week of 18 Jan", "in March". */
function periodText(unit: "week" | "month", j: number, today: string): string {
    if (j === 0) return `this ${unit}`;
    if (j === 1) return `next ${unit}`;
    const start = periodStart(periodOf(today, unit) + j, unit);
    if (unit === "week") return `week of ${shortDate(start)}`;
    const [y, m] = start.split("-").map(Number);
    return `in ${MONTHS[m - 1]}${y === Number(today.slice(0, 4)) ? "" : ` ${y}`}`;
}

function sessionText(j: number): string {
    return j === 0 ? "next session" : `in ${j + 1} sessions`;
}

/** How many sessions or periods from now the item first comes up (0 = the next one). Null if unknown. */
function stepsUntil(f: Frequency, now: Now): number | null {
    const { every_n: n, every_offset: offset, every_unit: unit } = frequencyOf(f);
    if (unit === "session") {
        if (!now.sessions) return null;
        return mod(offset - (now.sessions.next_session - 1), n);
    }
    const p = periodOf(now.today, unit!);
    const j = mod(offset - p, n);
    const last = now.sessions?.last_on;
    return j === 0 && last && periodOf(last, unit!) === p ? n : j;
}

/** "next session", "in 3 sessions", "this week", "week of 18 Jan", "in March"; "" for every session or unknown. */
export function nextText(f: Frequency | undefined | null, now: Now): string {
    const freq = frequencyOf(f);
    if (sameFrequency(freq, EVERY_SESSION)) return "";
    const j = stepsUntil(freq, now);
    if (j === null) return "";
    return freq.every_unit === "session" ? sessionText(j) : periodText(freq.every_unit!, j, now.today);
}

/** The row's one-line summary: "Every 3rd session · next in 2 sessions". */
export function frequencySummary(f: Frequency | undefined | null, now: Now): string {
    const label = frequencyLabel(f);
    if (!label) return "";
    const next = nextText(f, now);
    return next ? `${label} · ${next}` : label;
}

/** The offset that makes the item come up `j` sessions or periods from now (0 = the next one). */
export function offsetFor(f: Frequency, j: number, now: Now): number {
    const { every_n: n, every_unit: unit } = frequencyOf(f);
    if (unit === "session") return now.sessions ? mod(now.sessions.next_session - 1 + j, n) : mod(j, n);
    return mod(periodOf(now.today, unit!) + j, n);
}

/** The choices for when it next comes up, soonest first. One choice means there's nothing to pick. */
export function startChoices(f: Frequency, now: Now): { label: string; value: number }[] {
    const { every_n: n, every_unit: unit } = frequencyOf(f);
    return Array.from({ length: n }, (_, j) => {
        const offset = offsetFor(f, j, now);
        let label: string;
        if (unit !== "session") label = periodText(unit!, j, now.today);
        else if (now.sessions) label = sessionText(j);
        else label = `Sessions ${[offset + 1, offset + 1 + n, offset + 1 + 2 * n].join(", ")}, …`;
        return { label: label.charAt(0).toUpperCase() + label.slice(1), value: offset };
    });
}

/** A new unit or count, coming up at the next chance: next week, not this one, once this week was trained. */
export function withRule(unit: FrequencyUnit, n: number, now: Now): Frequency {
    const f: Frequency = { every_n: n, every_offset: 0, every_unit: unit };
    const last = now.sessions?.last_on;
    const used = unit !== "session" && !!last && periodOf(last, unit) === periodOf(now.today, unit);
    return { ...f, every_offset: offsetFor(f, used ? 1 : 0, now) };
}

/** "1RM test (in 2 sessions) · Mobility (next session) · Deload (week of 18 Jan)". */
export function notDueLine(items: NotDueItem[], today: string): string {
    return items
        .map((i) => {
            const name = i.name.trim() || (i.block_type ? BLOCK_NAMES[i.block_type] : "Block");
            const unit = i.every_unit ?? "session";
            let when: string;
            if (unit === "session" || !i.next_on) when = sessionText((i.next_in ?? 1) - 1);
            else when = periodText(unit, periodOf(i.next_on, unit) - periodOf(today, unit), today);
            return `${name} (${when})`;
        })
        .join(" · ");
}
