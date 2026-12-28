import { describe, expect, it } from "vitest";
import { createVelocityTracker, swipeCommits } from "./swipe";

describe("createVelocityTracker", () => {
    it("gives px/s from the last move only, signed", () => {
        const tracker = createVelocityTracker();
        tracker.start(100, 0);
        tracker.move(200, 10);
        tracker.move(195, 20);
        expect(tracker.release(20)).toBe(-500);
    });

    it("measures the first move from the start", () => {
        const tracker = createVelocityTracker();
        tracker.start(100, 1000);
        tracker.move(120, 1040);
        expect(tracker.release(1050)).toBe(500);
    });

    it("is 0 once the finger rested 80ms before lifting", () => {
        const tracker = createVelocityTracker();
        tracker.start(0, 0);
        tracker.move(10, 10);
        expect(tracker.release(89)).toBe(1000);
        expect(tracker.release(90)).toBe(0);
    });

    it("counts moves with the same timestamp as 1ms apart", () => {
        const tracker = createVelocityTracker();
        tracker.start(0, 5);
        tracker.move(2, 5);
        expect(tracker.release(5)).toBe(2000);
    });

    it("starts over on the next swipe", () => {
        const tracker = createVelocityTracker();
        tracker.start(0, 0);
        tracker.move(10, 10);
        tracker.start(50, 20);
        expect(tracker.release(20)).toBe(0);
        tracker.move(51, 30);
        expect(tracker.release(30)).toBe(100);
    });
});

describe("swipeCommits", () => {
    const size = 60;
    it("a fast flick goes the way it was flicked, however short", () => {
        expect(swipeCommits(5, size, 800, 300, 0.5)).toBe(true);
        expect(swipeCommits(50, size, -800, 300, 0.5)).toBe(false);
    });

    it("a slow release goes past the share of the size", () => {
        expect(swipeCommits(31, size, 50, 300, 0.5)).toBe(true);
        expect(swipeCommits(29, size, 50, 300, 0.5)).toBe(false);
        expect(swipeCommits(-10, size, 0, 300, 0.5)).toBe(false);
    });

    it("exactly at the limit is neither a fling nor past the share", () => {
        expect(swipeCommits(5, size, 300, 300, 0.5)).toBe(false);
        expect(swipeCommits(50, size, -300, 300, 0.5)).toBe(true);
        expect(swipeCommits(30, size, 0, 300, 0.5)).toBe(false);
    });
});
