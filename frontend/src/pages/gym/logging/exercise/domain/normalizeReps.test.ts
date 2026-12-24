import { describe, expect, it } from "vitest";
import { normalizeReps } from "./normalizeReps";

describe("normalizeReps", () => {
    it.each([
        [8, 8],
        [7.4, 7],
        [7.5, 8],
        [0, 0],
        [-3, 0],
        [50, 50],
        [51, 50],
        [NaN, 0],
        [Infinity, 0],
    ])("%d -> %d", (value, reps) => {
        expect(normalizeReps(value)).toBe(reps);
    });
});
