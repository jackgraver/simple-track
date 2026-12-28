import { describe, expect, it, vi } from "vitest";
import { computed } from "vue";
import { refreshToday } from "~/utils/today";
import { dateToOffset, offsetToDate } from "./dates";

describe("workout day dates", () => {
    const now = new Date(2026, 10, 19, 23, 59);

    it("maps offsets to local dates (positive = past)", () => {
        expect(offsetToDate(0, now)).toBe("2026-11-19");
        expect(offsetToDate(1, now)).toBe("2026-11-18");
        expect(offsetToDate(-1, now)).toBe("2026-11-20");
        expect(offsetToDate(19, now)).toBe("2026-10-31");
    });

    it("round-trips and tracks the clock, not the original offset", () => {
        for (const o of [-3, 0, 1, 40]) expect(dateToOffset(offsetToDate(o, now), now)).toBe(o);
        expect(dateToOffset("2026-11-19", new Date(2026, 10, 20, 3, 59))).toBe(0);
        expect(dateToOffset("2026-11-19", new Date(2026, 10, 20, 4, 1))).toBe(1);
    });

    it("rolls the day over at 4 a.m., not midnight", () => {
        expect(offsetToDate(0, new Date(2026, 10, 20, 0, 30))).toBe("2026-11-19");
        expect(offsetToDate(0, new Date(2026, 10, 20, 3, 59))).toBe("2026-11-19");
        expect(offsetToDate(0, new Date(2026, 10, 20, 4, 0))).toBe("2026-11-20");
        expect(offsetToDate(1, new Date(2027, 0, 1, 2))).toBe("2026-12-30");
    });

    it("follows the clock reactively once the day changes", () => {
        vi.useFakeTimers({ now: new Date(2026, 10, 19, 22) });
        refreshToday();
        const today = computed(() => offsetToDate(0));
        expect(today.value).toBe("2026-11-19");
        vi.setSystemTime(new Date(2026, 10, 20, 2));
        refreshToday();
        expect(today.value).toBe("2026-11-19");
        vi.setSystemTime(new Date(2026, 10, 20, 7));
        refreshToday();
        expect(today.value).toBe("2026-11-20");
        vi.useRealTimers();
    });

    it("crosses month and year boundaries", () => {
        expect(offsetToDate(1, new Date(2027, 0, 1, 12))).toBe("2026-12-31");
        expect(dateToOffset("2026-12-31", new Date(2027, 0, 1, 12))).toBe(1);
    });
});
