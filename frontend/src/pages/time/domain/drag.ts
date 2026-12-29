import type { TimeBlock } from "~/api/time/types";
import type { Ymd } from "~/utils/day";
import { minutesOn, STEP, type Span } from "./timeDay";

export type Range = { from: number; to: number };
export type Edge = "from" | "to";

const snap = (at: number) => Math.round(at / STEP) * STEP;
const clamp = (at: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, at));

/** A block's own times, which can reach past the day's edges where its span is cut. */
export function fullRange(block: TimeBlock, day: Ymd): Range {
    return { from: minutesOn(day, block.starts_at), to: minutesOn(day, block.ends_at) };
}

/** The free stretches of `within` around the `taken` spans. */
export function freeGaps(taken: Range[], within: Range): Range[] {
    const gaps: Range[] = [];
    let at = within.from;
    for (const t of [...taken].sort((a, b) => a.from - b.from)) {
        if (t.from >= within.to) break;
        if (t.from > at) gaps.push({ from: at, to: t.from });
        at = Math.max(at, t.to);
    }
    if (at < within.to) gaps.push({ from: at, to: within.to });
    return gaps;
}

/** A new block dragged from `anchor` to `at`, up or down, stopping at its neighbours. Null when `anchor` isn't free. */
export function drawn(taken: Range[], within: Range, anchor: number, at: number): Range | null {
    const gap = freeGaps(taken, within).find((g) => g.from <= anchor && anchor < g.to);
    if (!gap) return null;
    const cell = Math.max(gap.from, Math.floor(anchor / STEP) * STEP);
    const cellEnd = Math.min(gap.to, cell + STEP);
    return at >= anchor
        ? { from: cell, to: clamp(snap(at), cellEnd, gap.to) }
        : { from: clamp(snap(at), gap.from, cell), to: cellEnd };
}

/** `block` with one edge dragged to `at`: at least a step long, and never into a neighbour. */
export function resized(block: Range, taken: Range[], within: Range, edge: Edge, at: number): Range {
    if (edge === "from") {
        const lo = Math.max(within.from, ...taken.filter((t) => t.to <= block.from).map((t) => t.to));
        return { ...block, from: clamp(snap(at), lo, Math.max(lo, block.to - STEP)) };
    }
    const hi = Math.min(within.to, ...taken.filter((t) => t.from >= block.to).map((t) => t.from));
    return { ...block, to: clamp(snap(at), Math.min(hi, block.from + STEP), hi) };
}

/**
 * `block` moved so it starts as near `start` as fits: it stops at a neighbour, then jumps past it once
 * the free time beyond is nearer. Null when it fits nowhere, which only happens on another day than its own.
 */
export function moved(block: Range, taken: Range[], within: Range, start: number): Range | null {
    const length = block.to - block.from;
    // A block cut by the day's edge keeps the part outside, so it still counts as fitting.
    const room = { from: Math.min(within.from, block.from), to: Math.max(within.to, block.to) };
    const starts = freeGaps(taken, room)
        .filter((g) => g.to - g.from >= length)
        .map((g) => clamp(snap(start), g.from, g.to - length));
    if (!starts.length) return null;
    const from = starts.reduce((best, s) => (Math.abs(s - start) < Math.abs(best - start) ? s : best));
    return { from, to: from + length };
}

/** The free pieces of `block`'s time on a day, for repeating it there. The server splits it the same way. */
export function pieces(block: Range, taken: Range[]): Range[] {
    return freeGaps(taken, block).filter((g) => g.to - g.from >= STEP);
}

/** The edges that can be dragged: not one that is only where the day cuts the block. */
export function draggableEdges(span: Span, day: Ymd): Edge[] {
    const full = fullRange(span.block, day);
    return (["from", "to"] as const).filter((edge) => full[edge] === span[edge]);
}
