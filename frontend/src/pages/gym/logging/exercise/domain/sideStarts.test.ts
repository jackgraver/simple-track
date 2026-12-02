import { describe, expect, it } from "vitest";
import { sideStarts } from "./sideStarts";
import type { SidedSet } from "./unilateral";

const L = (reps: number, weight: number): SidedSet => ({ weight, reps, side: "left" });
const R = (reps: number, weight: number): SidedSet => ({ weight, reps, side: "right" });
/** Left then right for each [reps, leftWeight, rightWeight] set number. */
const pairs = (...rows: [number, number, number][]): SidedSet[] => rows.flatMap(([reps, l, r]) => [L(reps, l), R(reps, r)]);

describe("sideStarts", () => {
    it("is null with no history, no sides or one side missing", () => {
        expect(sideStarts(undefined, 10)).toBeNull();
        expect(sideStarts([], 10)).toBeNull();
        expect(sideStarts([{ weight: 30, reps: 10 }], 10)).toBeNull();
        expect(sideStarts([L(10, 30)], 10)).toBeNull();
    });

    it("is null when both sides started at the same weight (collapsed path applies)", () => {
        expect(sideStarts(pairs([10, 30, 30], [10, 30, 30]), 10)).toBeNull();
        expect(sideStarts([L(12, 30), R(8, 30)], 10)).toBeNull();
    });

    it("each side opens at its own last weight, even without a rollover", () => {
        const s = sideStarts(pairs([8, 30, 25], [8, 30, 25]), 10);
        expect(s?.left.weight).toBe(30);
        expect(s?.right.weight).toBe(25);
        expect(s?.left.progression).toBeNull();
        expect(s?.right.progression).toBeNull();
    });

    it("each side earns its own increase", () => {
        const s = sideStarts(pairs([10, 30, 25], [10, 30, 25]), 10, 5);
        expect(s?.left.progression).toEqual({ previousWeight: 30, nextWeight: 35, increase: 5 });
        expect(s?.right.progression).toEqual({ previousWeight: 25, nextWeight: 30, increase: 5 });
    });

    it("a side that missed the rollover stays while the other goes up", () => {
        const s = sideStarts([L(10, 30), R(8, 25), L(10, 30), R(8, 25)], 10, 5);
        expect(s?.left.progression?.nextWeight).toBe(35);
        expect(s?.right.progression).toBeNull();
    });

    it("a drop on one side starts that side at the dropped weight", () => {
        const s = sideStarts([L(10, 30), R(10, 30), L(8, 25), R(8, 20)], 10, 5);
        expect(s?.left.weight).toBe(25);
        expect(s?.right.weight).toBe(20);
    });

    it("a side-less set counts for both sides", () => {
        const s = sideStarts([{ weight: 20, reps: 10 }, L(10, 30), R(10, 25)], 10);
        expect(s?.left.weight).toBe(30);
        expect(s?.right.weight).toBe(25);
    });

    it("carries the weight setup of each side's last set", () => {
        const s = sideStarts([{ ...L(10, 30), weight_setup: "a" }, { ...R(10, 25), weight_setup: "b" }], 10);
        expect([s?.left.weightSetup, s?.right.weightSetup]).toEqual(["a", "b"]);
    });
});
