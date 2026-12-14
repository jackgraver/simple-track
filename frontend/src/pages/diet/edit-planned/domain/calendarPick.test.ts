import { describe, expect, it } from "vitest";
import { clickDay, EMPTY_PICK, setDays, toggleGroup } from "./calendarPick";

const future = (o: number) => o <= 0 && o !== -5;
const days = (p: { days: ReadonlySet<number> }) => [...p.days].sort((a, b) => b - a);

describe("clickDay", () => {
    it("toggles a day and anchors it", () => {
        const a = clickDay(EMPTY_PICK, -2, false, future);
        expect(days(a)).toEqual([-2]);
        expect(a.anchor).toBe(-2);
        expect(days(clickDay(a, -2, false, future))).toEqual([]);
    });
    it("shift adds the selectable days between the anchor and the click, either way", () => {
        const a = clickDay(EMPTY_PICK, -2, false, future);
        expect(days(clickDay(a, -7, true, future))).toEqual([-2, -3, -4, -6, -7]);
        expect(days(clickDay(clickDay(EMPTY_PICK, -3, false, future), 0, true, future))).toEqual([0, -1, -2, -3]);
    });
    it("ignores days that can't be picked", () => {
        expect(clickDay(EMPTY_PICK, 3, false, future)).toBe(EMPTY_PICK);
    });
});

describe("toggleGroup", () => {
    it("adds the group, or removes it when all of it is picked", () => {
        const week = [-3, -4, -5, -6];
        const a = toggleGroup(EMPTY_PICK, week, future);
        expect(days(a)).toEqual([-3, -4, -6]);
        expect(days(toggleGroup(a, week, future))).toEqual([]);
        expect(days(toggleGroup(clickDay(EMPTY_PICK, -3, false, future), week, future))).toEqual([-3, -4, -6]);
    });
});

describe("setDays", () => {
    it("keeps only selectable days", () => {
        expect(days(setDays([1, 0, -5, -6], future))).toEqual([0, -6]);
    });
});
