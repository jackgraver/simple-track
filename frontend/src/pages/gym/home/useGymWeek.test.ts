import { describe, expect, it } from "vitest";
import { weekProgress } from "./useGymWeek";

describe("weekProgress", () => {
    it("is null without a target", () => {
        expect(weekProgress(2, 0)).toBeNull();
    });
    it("counts toward the target", () => {
        expect(weekProgress(2, 3)).toEqual({ sessions: 2, target: 3, done: false, text: "2 of 3 sessions" });
    });
    it("is done at the target", () => {
        expect(weekProgress(3, 3)).toMatchObject({ done: true, text: "Week done" });
    });
    it("counts sessions past the target as extra", () => {
        expect(weekProgress(5, 3)).toMatchObject({ done: true, text: "Week done · 2 extra" });
    });
});
