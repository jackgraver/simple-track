import { describe, expect, it } from "vitest";

import { mediaItem as item } from "./testing";
import { applyRankMove, patchItem, patchList, reorderSlots, replaceInList, revertItem, revertList } from "./cache";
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

describe("media cache patches", () => {
    it("patches only the given fields, ignoring undefined", () => {
        const out = patchItem(item(1, { progress: 3 }), { status: "completed", favorite: undefined });
        expect(out.status).toBe("completed");
        expect(out.progress).toBe(3);
        expect(out.favorite).toBe(false);
    });

    it("can clear progress with null", () => {
        expect(patchItem(item(1, { progress: 4 }), { progress: null }).progress).toBeNull();
    });

    it("patchList changes one row and keeps others by identity", () => {
        const a = item(1);
        const b = item(2);
        const out = patchList([a, b], 2, { favorite: true });
        expect(out[0]).toBe(a);
        expect(out[1].favorite).toBe(true);
        expect(patchList([a], 9, { favorite: true })[0]).toBe(a);
    });

    it("revertItem restores only our fields, keeping a sibling's change", () => {
        const snapshot = item(1, { status: "planned", favorite: false });
        // we set status; a sibling later set favorite
        const current = item(1, { status: "completed", favorite: true });
        const out = revertItem(current, { status: "completed" }, snapshot);
        expect(out.status).toBe("planned");
        expect(out.favorite).toBe(true);
    });

    it("revertList reverts the row from the snapshot list", () => {
        const snapshot = [item(1, { progress: 2 }), item(2)];
        const current = patchList(snapshot, 1, { progress: 5 });
        expect(revertList(current, 1, { progress: 5 }, snapshot)[0].progress).toBe(2);
        expect(revertList(current, 7, { progress: 5 }, snapshot)).toBe(current);
    });

    it("replaceInList swaps in the server item", () => {
        const server = item(1, { status: "completed", finished_at: "2026-11-22" });
        expect(replaceInList([item(1), item(2)], server)[0]).toBe(server);
    });

    it("reorderSlots keeps unmoved rows in place and fills the moved ones' slots", () => {
        const list = [item(1), item(2, { type: "book" }), item(3), item(4, { type: "book" }), item(5)];
        expect(reorderSlots(list, [4, 2]).map((it) => it.ID)).toEqual([1, 4, 3, 2, 5]);
        expect(reorderSlots(list, [3, 1, 2, 4, 5]).map((it) => it.ID)).toEqual([3, 1, 2, 4, 5]);
        expect(reorderSlots(list, [9, 2]).map((it) => it.ID)).toEqual([1, 2, 3, 4, 5]);
    });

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
});
