import { describe, expect, it } from "vitest";

import { mediaItem as item } from "./testing";
import { applyRankMove } from "./cache";
import type { MediaRanking, RankedMediaItem } from "./types";

const ranked = (ID: number, rank: number, tier: number): RankedMediaItem => ({
    ...item(ID, { status: "completed" }),
    rank,
    score: -rank,
    sd: 0.5,
    tier,
    comparisons: 2,
    points: null,
    points_sd: 0,
    moved: false,
});
const ranking = (): MediaRanking => ({
    type: "book",
    items: [ranked(1, 1, 0), ranked(2, 2, 0), ranked(3, 3, 1), ranked(4, 4, 1)],
    unplaced: [item(9, { status: "completed" })],
    comparisons: 6,
    tie_rate: 0.2,
    suggested_anchors: [],
});
const ids = (r: MediaRanking) => r.items.map((i) => i.ID);

describe("applyRankMove", () => {
    it("moves an item below its new upper neighbour, into that tier, renumbering ranks", () => {
        const out = applyRankMove(ranking(), { id: 4, above_id: 1, below_id: 2 });
        expect(ids(out)).toEqual([1, 4, 2, 3]);
        expect(out.items.map((i) => i.rank)).toEqual([1, 2, 3, 4]);
        expect(out.items[1]).toMatchObject({ tier: 0, moved: true });
    });

    it("moves to the top or the bottom with one neighbour", () => {
        expect(ids(applyRankMove(ranking(), { id: 3, above_id: null, below_id: 1 }))).toEqual([3, 1, 2, 4]);
        expect(ids(applyRankMove(ranking(), { id: 1, above_id: 4, below_id: null }))).toEqual([2, 3, 4, 1]);
    });

    it("places an unplaced item and takes it off the unplaced list", () => {
        const out = applyRankMove(ranking(), { id: 9, above_id: 2, below_id: 3 });
        expect(ids(out)).toEqual([1, 2, 9, 3, 4]);
        expect(out.unplaced).toEqual([]);
        expect(out.items[2]).toMatchObject({ rank: 3, tier: 0, comparisons: 0, moved: true });
    });

    it("leaves the ranking alone when it can't find the item or a neighbour", () => {
        const before = ranking();
        expect(applyRankMove(before, { id: 42, above_id: 1, below_id: null })).toBe(before);
        expect(applyRankMove(before, { id: 1, above_id: 42, below_id: null })).toBe(before);
    });
});
