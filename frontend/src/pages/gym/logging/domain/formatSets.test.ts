import { describe, expect, it } from "vitest";
import { formatSets } from "./formatSets";

const set = (weight: number, reps: number) => ({ weight, reps });

describe("formatSets", () => {
    it("groups consecutive sets at the same weight", () => {
        expect(formatSets([set(135, 8), set(135, 8), set(140, 6)])).toBe("135 lb × 8, 8 · 140 lb × 6");
    });
    it("shows bodyweight for weight 0 and nothing for no sets", () => {
        expect(formatSets([set(0, 12)])).toBe("BW × 12");
        expect(formatSets([])).toBe("");
        expect(formatSets(undefined)).toBe("");
    });
    it("reads unilateral sets per pair, and spells out uneven weights", () => {
        const side = (weight: number, reps: number, s: "left" | "right") => ({ weight, reps, side: s });
        expect(formatSets([side(30, 10, "left"), side(30, 9, "right"), side(30, 10, "left"), side(30, 10, "right")])).toBe(
            "30 lb × L10 R9, L10 R10",
        );
        expect(formatSets([side(30, 10, "left"), side(30, 9, "right"), side(30, 8, "left"), side(25, 10, "right")])).toBe(
            "30 lb × L10 R9 · L 30 lb × 8 R 25 lb × 10",
        );
    });
});
