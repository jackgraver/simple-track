import { describe, expect, it } from "vitest";
import type { TimeBlock, TimeKind } from "~/api/time/types";
import { continues, DAY_FROM, DAY_TO, defaultSlot, formatDuration, freeSlot, minutesOn, nowOn, spansOf, toLog, totals, visibleHours, wallTimeOn, withGaps } from "./timeDay";

const DAY = "2026-01-15";
const h = (hours: number) => hours * 60;

let nextId = 1;
function block(kind: TimeKind, from: number, to: number, extra: Partial<TimeBlock> = {}): TimeBlock {
    return { id: nextId++, kind, category_id: 1, label: "", starts_at: wallTimeOn(DAY, h(from)), ends_at: wallTimeOn(DAY, h(to)), planned_block_id: null, ...extra };
}
const planned = (...at: [number, number][]) => spansOf(at.map(([a, b]) => block("planned", a, b)), "planned", DAY);
const actual = (...at: [number, number][]) => spansOf(at.map(([a, b]) => block("actual", a, b)), "actual", DAY);

describe("times on a day", () => {
    it("counts minutes from the day's midnight, across midnight both ways", () => {
        expect(minutesOn(DAY, "2026-01-15T09:15")).toBe(h(9.25));
        expect(minutesOn(DAY, "2026-01-16T01:30")).toBe(h(25.5));
        expect(minutesOn(DAY, "2026-01-14T23:00")).toBe(h(-1));
        for (const at of [h(-1), 0, h(9.25), h(25.5)]) expect(minutesOn(DAY, wallTimeOn(DAY, at))).toBe(at);
    });

    it("cuts a block at the edges of the day", () => {
        const sleep = block("actual", -1, 7);
        expect(spansOf([sleep], "actual", DAY)).toEqual([{ block: sleep, from: DAY_FROM, to: h(7) }]);
        expect(spansOf([block("actual", 23, 31)], "actual", DAY)[0]!.to).toBe(DAY_TO);
    });

    it("formats durations", () => {
        expect([15, 60, 75, 0].map(formatDuration)).toEqual(["15m", "1h", "1h 15m", "0m"]);
    });

    it("knows where now is on past, current and coming days", () => {
        expect(nowOn("2026-01-14", DAY, "2026-01-15T10:00")).toBe(DAY_TO);
        expect(nowOn(DAY, DAY, "2026-01-16T01:00")).toBe(h(25));
        expect(nowOn("2026-01-16", DAY, "2026-01-15T10:00")).toBeNull();
    });
});

describe("toLog", () => {
    it("starts from the first planned block when nothing is logged", () => {
        const plan = planned([9, 12], [12, 13]);
        expect(toLog(plan, [], h(10) + 5)).toMatchObject({ since: h(9), until: h(10), suggestion: { from: h(9), to: h(10) } });
        expect(toLog(plan, [], h(8))).toBeNull();
        expect(toLog([], [], h(8))).toBeNull();
    });

    it("moves on to the next planned block as things are logged", () => {
        const plan = planned([9, 12], [12, 13]);
        expect(toLog(plan, actual([9, 12]), h(14))).toMatchObject({ since: h(12), until: h(14), suggestion: { from: h(12), to: h(13) } });
        expect(toLog(plan, actual([9, 13]), h(14))).toEqual({ since: h(13), until: h(14), suggestion: null });
        expect(toLog(plan, actual([9, 13]), h(13) + 7)).toBeNull();
    });

    it("suggests only what's left of a block that was partly something else", () => {
        expect(toLog(planned([9, 11]), actual([9, 10.5]), h(12))?.suggestion).toMatchObject({ from: h(10.5), to: h(11) });
    });

    it("carries on a block that was already confirmed part-way", () => {
        const plan = planned([9, 12]);
        const log = spansOf([block("actual", 9, 10, { planned_block_id: plan[0]!.block.id })], "actual", DAY);
        const { suggestion } = toLog(plan, log, h(11))!;
        expect(continues(log, suggestion!)).toBe(log[0]);
        expect(continues(actual([9, 10]), suggestion!)).toBeUndefined();
    });
});

describe("day view", () => {
    it("shows untracked time between blocks and since the last one", () => {
        const rows = withGaps(actual([9, 10], [11, 12]), h(13));
        expect(rows.map((r) => ["gap" in r, r.from, r.to])).toEqual([
            [false, h(9), h(10)],
            [true, h(10), h(11)],
            [false, h(11), h(12)],
            [true, h(12), h(13)],
        ]);
        expect(withGaps([], h(13))).toEqual([]);
    });

    it("totals each category's plan and log", () => {
        const gym = spansOf([block("actual", 12, 13, { category_id: 2 })], "actual", DAY);
        expect(totals(planned([9, 12]), [...actual([9, 11]), ...gym])).toEqual([
            { categoryId: 1, planned: h(3), actual: h(2) },
            { categoryId: 2, planned: 0, actual: h(1) },
        ]);
    });

    it("offers up to an hour of free time where the timeline is clicked", () => {
        const spans = planned([9, 10], [10.5, 12]);
        expect(freeSlot(spans, h(10) + 7)).toEqual({ from: h(10), to: h(10.5) });
        expect(freeSlot(spans, h(14))).toEqual({ from: h(14), to: h(15) });
        expect(freeSlot(spans, h(9.5))).toBeNull();
    });

    it("adds after the last block, not after the night's sleep", () => {
        expect(defaultSlot([], h(9) + 7)).toEqual({ from: h(9), to: h(10) });
        expect(defaultSlot(planned([9, 10], [23, 31]), h(12))).toEqual({ from: h(10), to: h(11) });
        expect(defaultSlot(planned([9, 23], [23, 31]), h(12))).toEqual({ from: DAY_FROM, to: DAY_FROM + 60 });
    });

    it("stretches the shown hours to fit", () => {
        expect(visibleHours([], null)).toEqual({ from: h(7), to: h(23) });
        expect(visibleHours(actual([5.5, 6]), h(24.5))).toEqual({ from: h(5), to: h(25) });
    });
});
