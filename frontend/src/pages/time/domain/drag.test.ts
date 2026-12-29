import { describe, expect, it } from "vitest";
import type { TimeBlock } from "~/api/time/types";
import { draggableEdges, drawn, freeGaps, moved, pieces, resized, type Range } from "./drag";
import { spansOf, wallTimeOn } from "./timeDay";

const h = (hours: number) => hours * 60;
const r = (from: number, to: number): Range => ({ from: h(from), to: h(to) });
const DAY = r(7, 23);
const taken = [r(9, 10), r(12, 13)];

describe("freeGaps", () => {
    it("is what the blocks leave of the day", () => {
        expect(freeGaps(taken, DAY)).toEqual([r(7, 9), r(10, 12), r(13, 23)]);
        expect(freeGaps([r(5, 8), r(22, 28)], DAY)).toEqual([r(8, 22)]);
        expect(freeGaps([r(7, 23)], DAY)).toEqual([]);
        expect(freeGaps([r(-15, -14), r(33, 34), r(36, 37)], DAY)).toEqual([DAY]);
    });
});

describe("drawing a block", () => {
    it("runs from the quarter hour pressed to where the pointer is, either way", () => {
        expect(drawn(taken, DAY, h(14) + 5, h(15) + 20)).toEqual(r(14, 15.25));
        expect(drawn(taken, DAY, h(15) + 5, h(14) + 2)).toEqual(r(14, 15.25));
        expect(drawn(taken, DAY, h(14) + 5, h(14) + 6)).toEqual(r(14, 14.25));
    });

    it("stops at the neighbours and the edges", () => {
        expect(drawn(taken, DAY, h(11), h(15))).toEqual(r(11, 12));
        expect(drawn(taken, DAY, h(11), h(8))).toEqual(r(10, 11.25));
        expect(drawn(taken, DAY, h(20), h(30))).toEqual(r(20, 23));
        expect(drawn(taken, DAY, h(9.5), h(11))).toBeNull();
    });
});

describe("resizing", () => {
    it("moves one edge, up to the neighbour and down to a quarter hour", () => {
        const block = r(10.5, 11);
        expect(resized(block, taken, DAY, "to", h(11.5) + 3)).toEqual(r(10.5, 11.5));
        expect(resized(block, taken, DAY, "to", h(14))).toEqual(r(10.5, 12));
        expect(resized(block, taken, DAY, "to", h(8))).toEqual(r(10.5, 10.75));
        expect(resized(block, taken, DAY, "from", h(8))).toEqual(r(10, 11));
        expect(resized(block, taken, DAY, "from", h(14))).toEqual(r(10.75, 11));
    });
});

describe("moving", () => {
    it("keeps its length and snaps", () => {
        expect(moved(r(14, 15.5), taken, DAY, h(16) + 5)).toEqual(r(16, 17.5));
        expect(moved(r(14, 15.5), taken, DAY, h(30))).toEqual(r(21.5, 23));
    });

    it("stops at a neighbour, then jumps past it when that is nearer", () => {
        const block = r(10, 11);
        expect(moved(block, taken, DAY, h(11.5))).toEqual(r(11, 12));
        expect(moved(block, taken, DAY, h(12.25))).toEqual(r(13, 14));
    });

    it("skips gaps it doesn't fit in, and stays put when only its own is left", () => {
        expect(moved(r(14, 17), taken, DAY, h(10))).toEqual(r(13, 16));
        expect(moved(r(10, 12), [r(7, 10), r(12, 23)], DAY, h(15))).toEqual(r(10, 12));
        expect(moved(r(10, 12), [r(7, 11), r(11.5, 23)], DAY, h(15))).toBeNull();
    });

    it("moves a night's sleep by the part in this day", () => {
        const sleep = r(22.5, 31);
        expect(moved(sleep, taken, DAY, h(21))).toEqual(r(21, 29.5));
        expect(moved(sleep, taken, DAY, h(24))).toEqual(sleep);
    });
});

it("repeats a block around what the day has", () => {
    expect(pieces(r(9, 17), [r(12, 13)])).toEqual([r(9, 12), r(13, 17)]);
    expect(pieces(r(9, 10), [r(12, 13)])).toEqual([r(9, 10)]);
    expect(pieces(r(9, 10), [r(8, 9.9)])).toEqual([]);
});

it("can't resize a block where the day cuts it", () => {
    const day = "2026-01-15";
    const block = (from: number, to: number) => ({ id: 1, kind: "actual", starts_at: wallTimeOn(day, h(from)), ends_at: wallTimeOn(day, h(to)) }) as TimeBlock;
    const edges = (from: number, to: number) => draggableEdges(spansOf([block(from, to)], "actual", day)[0]!, day);
    expect(edges(9, 10)).toEqual(["from", "to"]);
    expect(edges(-1, 7)).toEqual(["to"]);
    expect(edges(23, 31)).toEqual(["from"]);
});
