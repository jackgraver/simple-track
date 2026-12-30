import { describe, expect, it } from "vitest";
import {
    carriedSideWeight,
    closesPair,
    collapsePair,
    completePairCount,
    defaultFirstSide,
    formatPair,
    nextPairNumber,
    nextSide,
    pairIndexOfRow,
    pairSets,
    planSideCorrection,
    previousSideSet,
    recommendedFirstSide,
    setsForProgression,
    sideSet,
    type SidedSet,
    compareToLast,
    lastSetText,
} from "./unilateral";

const L = (reps: number, weight = 30): SidedSet => ({ weight, reps, side: "left" });
const R = (reps: number, weight = 30): SidedSet => ({ weight, reps, side: "right" });
const B = (reps: number, weight = 30): SidedSet => ({ weight, reps });

/** A side with its own id (`key`) and the pair id it was logged with. */
const side = (s: "left" | "right", key: string, pair: string, reps = 10): SidedSet => ({
    weight: 30,
    reps,
    side: s,
    key,
    pair_id: pair,
});

describe("pairSets with stored pair ids", () => {
    const today = [side("left", "a", "a"), side("right", "b", "a"), side("left", "c", "c"), side("right", "d", "c")];

    it("pairs by pair_id", () => {
        const pairs = pairSets(today);
        expect(pairs.map((p) => [p.left?.set.key, p.right?.set.key])).toEqual([
            ["a", "b"],
            ["c", "d"],
        ]);
    });

    it("deleting one side of an earlier set leaves every later pair alone", () => {
        const pairs = pairSets(today.filter((s) => s.key !== "a"));
        expect(pairs.map((p) => [p.left?.set.key, p.right?.set.key])).toEqual([
            [undefined, "b"],
            ["c", "d"],
        ]);
        expect(completePairCount(today.filter((s) => s.key !== "a"))).toBe(1);
        // The next log starts set 3, on today's first side.
        expect(nextPairNumber(today.filter((s) => s.key !== "a"))).toBe(3);
    });

    it("moving one side of a pair to the other side doesn't re-pair later sets", () => {
        const moved = today.map((s) => (s.key === "a" ? { ...s, side: "right" as const } : s));
        const pairs = pairSets(moved);
        expect(pairs).toHaveLength(3);
        expect(pairs.slice(1).map((p) => [p.left?.set.key, p.right?.set.key])).toEqual([
            [undefined, "b"],
            ["c", "d"],
        ]);
    });

    it("joins a second side to a first side saved without a pair_id (by its own id)", () => {
        const pairs = pairSets([{ weight: 30, reps: 10, side: "left", key: "a" }, side("right", "b", "a")]);
        expect(pairs).toHaveLength(1);
        expect(pairs[0].right?.set.key).toBe("b");
    });
});

describe("pairSets", () => {
    it("pairs alternating sides in log order, whichever goes first", () => {
        const pairs = pairSets([R(10), L(9), R(8), L(8)]);
        expect(pairs).toHaveLength(2);
        expect(pairs[0].first).toBe("right");
        expect(pairs[0].right?.index).toBe(0);
        expect(pairs[0].left?.index).toBe(1);
        expect(pairs[1].right?.index).toBe(2);
    });

    it("starts a new pair when the same side is logged twice", () => {
        const pairs = pairSets([L(10), L(9), R(9)]);
        expect(pairs).toHaveLength(2);
        expect(pairs[0].right).toBeUndefined();
        expect(pairs[1].left?.index).toBe(1);
        expect(pairs[1].right?.index).toBe(2);
    });

    it("keeps a bilateral set as its own pair that counts for both sides", () => {
        const pairs = pairSets([B(10), B(9)]);
        expect(pairs).toHaveLength(2);
        expect(sideSet(pairs[0], "left")?.reps).toBe(10);
        expect(sideSet(pairs[0], "right")?.reps).toBe(10);
    });

    it("maps a row index back to its pair", () => {
        expect(pairIndexOfRow([L(10), R(10), L(9)], 1)).toBe(0);
        expect(pairIndexOfRow([L(10), R(10), L(9)], 2)).toBe(1);
    });
});

describe("next side and set number", () => {
    it("before anything is logged: the chosen first side, set 1", () => {
        expect(nextSide([], "right")).toBe("right");
        expect(nextPairNumber([])).toBe(1);
    });

    it("after the first side: the other side, same set number", () => {
        expect(nextSide([R(10)], "left")).toBe("left");
        expect(nextPairNumber([R(10)])).toBe(1);
        expect(closesPair([R(10)], "left")).toBe(true);
        expect(closesPair([R(10)], "right")).toBe(false);
    });

    it("after a full pair: today's first side again, next set number", () => {
        expect(nextSide([R(10), L(10)], "left")).toBe("right");
        expect(nextPairNumber([R(10), L(10)])).toBe(2);
        expect(completePairCount([R(10), L(10), R(9)])).toBe(1);
    });

    it("defaults the first side to last session's", () => {
        expect(defaultFirstSide([R(10), L(10)])).toBe("right");
        expect(defaultFirstSide([B(10)])).toBe("left");
        expect(defaultFirstSide(undefined)).toBe("left");
    });
});

describe("progression view", () => {
    it("collapses a pair to its weaker side", () => {
        expect(collapsePair(pairSets([L(10), R(8)])[0])).toMatchObject({ reps: 8, weight: 30 });
        expect(collapsePair(pairSets([L(8, 30), R(12, 25)])[0])).toMatchObject({ reps: 12, weight: 25 });
        expect(collapsePair(pairSets([L(10)])[0])).toMatchObject({ reps: 10 });
    });

    it("leaves bilateral history alone and collapses sided history", () => {
        expect(setsForProgression([B(10), B(9)])).toHaveLength(2);
        expect(setsForProgression([L(10), R(9), L(10), R(10)]).map((s) => s.reps)).toEqual([9, 10]);
    });
});

describe("formatPair", () => {
    it("shares the weight when both sides match", () => {
        expect(formatPair(pairSets([L(10), R(9)])[0])).toEqual({ weight: 30, text: "L10 R9" });
    });
    it("spells out each side when the weights differ", () => {
        expect(formatPair(pairSets([L(10, 30), R(9, 25)])[0])).toEqual({
            weight: null,
            text: "L 30 lb × 10 R 25 lb × 9",
        });
    });
});

describe("compareToLast", () => {
    const at = (weight: number, reps: number) => ({ weight, reps });
    it.each([
        ["no history", at(100, 9), undefined, "new"],
        ["fewer reps", at(100, 9), at(100, 10), "−1"],
        ["more reps", at(100, 12), at(100, 10), "+2"],
        ["the same", at(100, 10), at(100, 10), "="],
        ["a heavier weight, whatever the reps", at(105, 6), at(100, 10), "+5 lb"],
        ["a lighter weight", at(97.5, 12), at(100, 10), "−2.5 lb"],
    ])("%s", (_name, set, last, want) => {
        expect(compareToLast(set, last).text).toBe(want);
    });
});

describe("lastSetText", () => {
    it("names the weight only when the card doesn't already show it", () => {
        expect(lastSetText({ weight: 100, reps: 10 }, 100)).toBe("Last 10");
        expect(lastSetText({ weight: 90, reps: 10 }, 100)).toBe("Last 90 lb × 10");
        expect(lastSetText({ weight: 100, reps: 10 }, null)).toBe("Last 100 lb × 10");
        expect(lastSetText(undefined, 100)).toBe("Last —");
    });
});

describe("carriedSideWeight", () => {
    it("keeps each side's weight after an uneven pair", () => {
        const today = [L(10, 30), R(9, 25)];
        expect(carriedSideWeight(today, "left")?.weight).toBe(30);
        expect(carriedSideWeight([...today, L(10, 30)], "right")?.weight).toBe(25);
    });
    it("carries nothing after an even pair, or before one is complete", () => {
        expect(carriedSideWeight([L(10, 30), R(10, 30)], "left")).toBeNull();
        expect(carriedSideWeight([L(10, 35)], "right")).toBeNull();
    });
});

describe("previousSideSet", () => {
    it("reads last session's same side, or the bilateral set for both", () => {
        expect(previousSideSet([R(10), L(8)], 0, "left")?.reps).toBe(8);
        expect(previousSideSet([B(10), B(9)], 1, "right")?.reps).toBe(9);
        expect(previousSideSet([B(10)], 3, "right")).toBeUndefined();
    });
});

describe("recommendedFirstSide", () => {
    it("recommends the lighter side when last session's weights differed", () => {
        expect(recommendedFirstSide([L(10, 25), R(10, 30)])).toBe("left");
        expect(recommendedFirstSide([L(10, 30), R(10, 25)])).toBe("right");
    });
    it("recommends the side that did fewer reps when the weight was the same", () => {
        expect(recommendedFirstSide([L(8), R(10)])).toBe("left");
        expect(recommendedFirstSide([L(10), R(8)])).toBe("right");
    });
    it("prefers the lighter side over reps", () => {
        expect(recommendedFirstSide([L(12, 25), R(8, 30)])).toBe("left");
    });
    it("recommends nothing when both sides matched, or there's no complete pair", () => {
        expect(recommendedFirstSide([L(10), R(10)])).toBeNull();
        expect(recommendedFirstSide([L(10)])).toBeNull();
        expect(recommendedFirstSide([B(10)])).toBeNull();
        expect(recommendedFirstSide(undefined)).toBeNull();
    });
    it("uses the first complete pair, not later ones", () => {
        expect(recommendedFirstSide([L(10), R(8), L(9, 20), R(12, 40)])).toBe("right");
    });
});

describe("planSideCorrection", () => {
    type Side = "left" | "right";
    const none = { kind: "none" };

    /** Saves the edit and its plan, then lists each pair's [left, right] keys. */
    const pairsAfter = (rows: SidedSet[], index: number, newSide: Side) => {
        const plan = planSideCorrection(rows, index, newSide);
        const saved = rows.map((row, i): SidedSet => {
            if (i === index) {
                return { ...row, side: newSide, ...(plan.kind === "complete" && { pair_id: plan.pairId }) };
            }
            return plan.kind === "swap" && row === plan.other ? { ...row, side: plan.otherNewSide } : row;
        });
        return pairSets(saved).map((p) => [p.left?.set.key, p.right?.set.key]);
    };

    const full = [side("left", "a", "a"), side("right", "b", "a")];
    const later = [side("left", "c", "c"), side("right", "d", "c")];
    const leftTwice = [side("left", "a", "a"), side("left", "b", "b")];

    it("completes the open pair before a lone side", () => {
        expect(planSideCorrection(leftTwice, 1, "right")).toEqual({ kind: "complete", pairId: "a" });
        expect(pairsAfter(leftTwice, 1, "right")).toEqual([["a", "b"]]);
    });

    it("completes with the stored pair id when the pair's first side was deleted", () => {
        const rows = [side("right", "b", "a"), side("right", "c", "c")];
        expect(planSideCorrection(rows, 1, "left")).toEqual({ kind: "complete", pairId: "a" });
        expect(pairsAfter(rows, 1, "left")).toEqual([["c", "b"]]);
    });

    it("leaves a lone side alone when the pair before it is full", () => {
        const rows = [...full, side("left", "c", "c")];
        expect(planSideCorrection(rows, 2, "right")).toEqual(none);
        expect(pairsAfter(rows, 2, "right")).toEqual([
            ["a", "b"],
            [undefined, "c"],
        ]);
    });

    it("leaves a lone side alone when the open pair before it already has the new side", () => {
        const rows = [side("left", "a", "a"), side("right", "b", "b")];
        expect(planSideCorrection(rows, 1, "left")).toEqual(none);
    });

    it("completes the open pair after a lone side when there's none before it", () => {
        expect(planSideCorrection(leftTwice, 0, "right")).toEqual({ kind: "complete", pairId: "b" });
        expect(pairsAfter(leftTwice, 0, "right")).toEqual([["b", "a"]]);
    });

    it("completes the open pair before it rather than the one after", () => {
        const rows = [...leftTwice, side("left", "c", "c")];
        expect(pairsAfter(rows, 1, "right")).toEqual([
            ["a", "b"],
            ["c", undefined],
        ]);
    });

    it("leaves a lone side alone when the pair after it is full or already has the new side", () => {
        expect(planSideCorrection([side("left", "a", "a"), ...later], 0, "right")).toEqual(none);
        expect(planSideCorrection([side("left", "a", "a"), side("right", "b", "b")], 0, "right")).toEqual(none);
    });

    it("leaves a lone side alone when it's the only set or a bilateral one follows", () => {
        expect(planSideCorrection([side("left", "a", "a")], 0, "right")).toEqual(none);
        expect(planSideCorrection([side("left", "a", "a"), B(10)], 0, "right")).toEqual(none);
    });

    it("swaps a full pair, whichever of its sides is edited", () => {
        expect(planSideCorrection(full, 0, "right")).toEqual({ kind: "swap", other: full[1], otherNewSide: "left" });
        expect(pairsAfter(full, 0, "right")).toEqual([["b", "a"]]);
        expect(planSideCorrection(full, 1, "left")).toEqual({ kind: "swap", other: full[0], otherNewSide: "right" });
        expect(pairsAfter(full, 1, "left")).toEqual([["b", "a"]]);
    });

    it("swaps an earlier pair without touching later ones", () => {
        const rows = [...full, ...later];
        expect(planSideCorrection(rows, 0, "right")).toEqual({ kind: "swap", other: rows[1], otherNewSide: "left" });
        expect(pairsAfter(rows, 0, "right")).toEqual([
            ["b", "a"],
            ["c", "d"],
        ]);
    });

    it("swaps a full pair rather than completing an open one before it", () => {
        const rows = [side("left", "a", "a"), ...later];
        expect(planSideCorrection(rows, 1, "right")).toEqual({ kind: "swap", other: rows[2], otherNewSide: "left" });
        expect(pairsAfter(rows, 1, "right")).toEqual([
            ["a", undefined],
            ["d", "c"],
        ]);
    });

    describe("rows without a pair_id", () => {
        it("completes with the first side's own id", () => {
            const rows: SidedSet[] = [
                { ...L(10), key: "a" },
                { ...L(9), key: "b" },
            ];
            expect(planSideCorrection(rows, 1, "right")).toEqual({ kind: "complete", pairId: "a" });
            expect(pairsAfter(rows, 1, "right")).toEqual([["a", "b"]]);
        });

        it("the first of two pairs by order with the second", () => {
            const rows: SidedSet[] = [
                { ...L(10), key: "a" },
                { ...L(9), key: "b" },
            ];
            expect(planSideCorrection(rows, 0, "right")).toEqual({ kind: "complete", pairId: null });
            expect(pairsAfter(rows, 0, "right")).toEqual([["b", "a"]]);
        });
    });
});
