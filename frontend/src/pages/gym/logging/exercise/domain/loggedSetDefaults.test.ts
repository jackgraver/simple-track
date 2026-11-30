import { describe, expect, it } from "vitest";
import { initialWeight, previousRepsForSetAtWeight } from "./loggedSetDefaults";

describe("initialWeight", () => {
    it("is 0 with no sets anywhere", () => {
        expect(initialWeight(undefined, undefined)).toEqual({ weight: 0, weightSetup: "" });
        expect(initialWeight([], [])).toEqual({ weight: 0, weightSetup: "" });
    });

    it("uses this session's last set when there is one", () => {
        const today = [
            { weight: 60, reps: 12, weight_setup: "first" },
            { weight: 55, reps: 10, weight_setup: "last" },
        ];
        expect(initialWeight(today, [{ weight: 100, reps: 3 }])).toEqual({ weight: 55, weightSetup: "last" });
    });

    it("else last session's final set (after a drop, the dropped weight)", () => {
        const previous = [
            { weight: 100, reps: 10, weight_setup: "belt" },
            { weight: 90, reps: 8 },
        ];
        expect(initialWeight([], previous)).toEqual({ weight: 90, weightSetup: "" });
    });

    it("after a ramp up, the final (heaviest) set", () => {
        const previous = [
            { weight: 80, reps: 6 },
            { weight: 100, reps: 5, weight_setup: "belt" },
        ];
        expect(initialWeight(undefined, previous)).toEqual({ weight: 100, weightSetup: "belt" });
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
