import { describe, expect, it } from "vitest";
import { resist, shouldDismiss } from "./toastSwipe";

describe("resist", () => {
    it("moves 1:1 toward the dismiss edge", () => {
        expect(resist(0, 16)).toBe(0);
        expect(resist(40, 16)).toBe(40);
    });

    it("gives less and less the wrong way, never past the max", () => {
        const a = -resist(-10, 16);
        const b = -resist(-40, 16);
        const c = -resist(-1000, 16);
        expect(a).toBeGreaterThan(0);
        expect(a).toBeLessThan(10);
        expect(b).toBeGreaterThan(a);
        expect(c).toBeLessThanOrEqual(16);
        expect(c).toBeGreaterThan(15.9);
    });

    it("doesn't move the wrong way with max 0", () => {
        expect(resist(-30, 0)).toBe(0);
    });
});

describe("shouldDismiss", () => {
    const size = 60;
    it("a fast flick goes the way it was flicked, however short", () => {
        expect(shouldDismiss(5, size, 800, 300, 0.5)).toBe(true);
        expect(shouldDismiss(50, size, -800, 300, 0.5)).toBe(false);
    });

    it("a slow release goes past the share of the toast's size", () => {
        expect(shouldDismiss(31, size, 50, 300, 0.5)).toBe(true);
        expect(shouldDismiss(29, size, 50, 300, 0.5)).toBe(false);
        expect(shouldDismiss(-10, size, 0, 300, 0.5)).toBe(false);
    });
});
