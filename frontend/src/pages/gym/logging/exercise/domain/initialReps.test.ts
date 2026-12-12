import { describe, expect, it } from "vitest";
import type { SetSide } from "~/api/workout/types";
import { DEFAULT_REPS, initialReps, setBeforeDraft } from "./initialReps";
import type { SidedSet } from "./unilateral";

const B = (weight: number, reps: number): SidedSet => ({ weight, reps });
const L = (weight: number, reps: number): SidedSet => ({ weight, reps, side: "left" });
const R = (weight: number, reps: number): SidedSet => ({ weight, reps, side: "right" });

type Case = {
    name: string;
    previous?: SidedSet[];
    today?: SidedSet[];
    side?: SetSide | null;
    weight: number;
    want: number;
};

const cases: Case[] = [
    // ---- bilateral, set 1 ----
    { name: "no history -> 6", weight: 100, want: DEFAULT_REPS },
    { name: "empty history -> 6", previous: [], weight: 0, want: 6 },
    {
        name: "start weight = final weight: first set at it, not the best",
        previous: [B(100, 10), B(100, 9), B(105, 7), B(105, 8)],
        weight: 105,
        want: 7,
    },
    { name: "all one weight: previous set 1", previous: [B(100, 8), B(100, 10), B(100, 9)], weight: 100, want: 8 },
    { name: "rise 10x9 then 15x6 -> 15x6", previous: [B(10, 9), B(15, 6)], weight: 15, want: 6 },
    { name: "rise 10x9 then 15x7 -> 15x7", previous: [B(10, 9), B(15, 7)], weight: 15, want: 7 },
    { name: "drop 10x6 then 5x9 -> 5x9", previous: [B(10, 6), B(5, 9)], weight: 5, want: 9 },
    { name: "rollover increase (no history at the new weight) -> 6", previous: [B(100, 10), B(100, 10)], weight: 105, want: 6 },
    { name: "hand-picked weight from last time: first set at it", previous: [B(10, 9), B(10, 8), B(15, 6)], weight: 10, want: 9 },
    { name: "hand-picked weight last time never used -> 6", previous: [B(10, 9), B(15, 6)], weight: 12.5, want: 6 },
    { name: "bilateral draft over sided history: any side", previous: [L(20, 8), R(20, 7)], weight: 20, want: 8 },

    // ---- bilateral, set 2+ ----
    { name: "set 2 follows set 1", previous: [B(100, 12)], today: [B(100, 10)], weight: 100, want: 10 },
    { name: "set 3 follows set 2, not set 1", previous: [B(100, 12)], today: [B(100, 10), B(100, 8)], weight: 100, want: 8 },
    { name: "set 2+ ignores the weight", previous: [B(110, 12)], today: [B(100, 7)], weight: 110, want: 7 },

    // ---- unilateral, a side's set 1 ----
    {
        name: "left set 1 reads previous left",
        previous: [L(20, 12), R(20, 10), L(20, 11), R(20, 9)],
        side: "left",
        weight: 20,
        want: 12,
    },
    {
        name: "right set 1 reads previous right (not the weaker side)",
        previous: [L(20, 12), R(20, 10), L(20, 11), R(20, 9)],
        side: "right",
        weight: 20,
        want: 10,
    },
    {
        name: "second side of pair 1 is that side's set 1",
        previous: [L(20, 12), R(20, 10)],
        today: [L(20, 11)],
        side: "right",
        weight: 20,
        want: 10,
    },
    {
        name: "first previous set at the weight on that side",
        previous: [L(20, 12), R(20, 10), L(25, 6), R(25, 5), L(25, 7), R(25, 4)],
        side: "right",
        weight: 25,
        want: 5,
    },
    {
        name: "side never at that weight -> 6",
        previous: [L(25, 6), R(20, 10)],
        side: "right",
        weight: 25,
        want: 6,
    },
    { name: "side-less (bilateral) history: each side reads it", previous: [B(10, 9), B(10, 8)], side: "left", weight: 10, want: 9 },
    { name: "side-less history, right side too", previous: [B(10, 9), B(10, 8)], side: "right", weight: 10, want: 9 },
    { name: "side-less history at an unused weight -> 6", previous: [B(10, 9)], side: "left", weight: 15, want: 6 },
    { name: "unilateral, no history -> 6", side: "right", weight: 0, want: 6 },
    { name: "unilateral rollover increase -> 6", previous: [L(20, 12), R(20, 12)], side: "left", weight: 25, want: 6 },

    // ---- unilateral, set 2+ ----
    {
        name: "left set 2 follows left set 1",
        previous: [L(20, 15), R(20, 15)],
        today: [L(20, 12), R(20, 10)],
        side: "left",
        weight: 20,
        want: 12,
    },
    {
        name: "right set 2 follows right set 1",
        previous: [L(20, 15), R(20, 15)],
        today: [L(20, 12), R(20, 10), L(20, 11)],
        side: "right",
        weight: 20,
        want: 10,
    },
    {
        name: "set 3 follows set 2 on the same side",
        today: [L(20, 12), R(20, 10), L(20, 9), R(20, 8)],
        side: "left",
        weight: 20,
        want: 9,
    },
    {
        name: "a bilateral row today counts for both sides",
        previous: [L(20, 15)],
        today: [B(20, 9)],
        side: "left",
        weight: 20,
        want: 9,
    },
];

describe("initialReps", () => {
    it.each(cases)("$name", ({ previous, today, side = null, weight, want }) => {
        expect(initialReps(previous, today, side, weight)).toBe(want);
    });
});

describe("setBeforeDraft", () => {
    it("is the latest set on the side, else undefined", () => {
        const today = [L(20, 12), R(20, 10), L(20, 9)];
        expect(setBeforeDraft(today, "left")?.reps).toBe(9);
        expect(setBeforeDraft(today, "right")?.reps).toBe(10);
        expect(setBeforeDraft([L(20, 12)], "right")).toBeUndefined();
        expect(setBeforeDraft(today, null)?.reps).toBe(9);
        expect(setBeforeDraft(undefined, null)).toBeUndefined();
    });
});
