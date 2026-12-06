import { describe, expect, it } from "vitest";
import { initialWeight, previousRepsForSetAtWeight } from "./loggedSetDefaults";

describe("initialWeight", () => {
    it("is 0 with no sets anywhere", () => {
        expect(initialWeight(undefined, undefined)).toEqual({ weight: 0, plates: null });
        expect(initialWeight([], [])).toEqual({ weight: 0, plates: null });
    });

    it("uses this session's last set when there is one", () => {
        const today = [
            { weight: 60, reps: 12, weight_setup: "45" },
            { weight: 55, reps: 10, weight_setup: "25" },
        ];
        expect(initialWeight(today, [{ weight: 100, reps: 3 }])).toEqual({ weight: 55, plates: { 25: 1 } });
    });

    it("else last session's final set (after a drop, the dropped weight)", () => {
        const previous = [
            { weight: 100, reps: 10, weight_setup: "45" },
            { weight: 90, reps: 8 },
        ];
        expect(initialWeight([], previous)).toEqual({ weight: 90, plates: null });
    });

    it("after a ramp up, the final (heaviest) set", () => {
        const previous = [
            { weight: 80, reps: 6 },
            { weight: 100, reps: 5, plate_setup: { base: 0, mode: "per_side" as const, plates: { 25: 2 } } },
        ];
        expect(initialWeight(undefined, previous)).toEqual({ weight: 100, plates: { 25: 2 } });
    });
});

describe("previousRepsForSetAtWeight", () => {
    const sets = [
        { weight: 100, reps: 6 },
        { weight: 100, reps: 5 },
    ];

    it("returns reps from the matching set number and weight", () => {
        expect(previousRepsForSetAtWeight(sets, 0, 100)).toBe(6);
        expect(previousRepsForSetAtWeight(sets, 1, 100)).toBe(5);
    });

    it("hides previous reps when last time had no set at that weight", () => {
        expect(previousRepsForSetAtWeight(sets, 0, 105)).toBeNull();
    });

    it("falls back to the nearest set last time at that weight", () => {
        const drop = [
            { weight: 100, reps: 10 },
            { weight: 90, reps: 8 },
        ];
        expect(previousRepsForSetAtWeight(drop, 0, 90)).toBe(8);
        expect(previousRepsForSetAtWeight(drop, 1, 100)).toBe(10);
        expect(previousRepsForSetAtWeight(drop, 1, 90)).toBe(8);
    });
});
