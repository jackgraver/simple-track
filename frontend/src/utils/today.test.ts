import { afterEach, describe, expect, it, vi } from "vitest";
import { computed } from "vue";
import { dateToOffset, nowWallTime, offsetToDate, refreshToday, setDayZone, todayYmd } from "./today";

afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
    setDayZone(null);
});

describe("today", () => {
    it("starts a new day at 4 a.m. in the user's zone, not the device's", () => {
        setDayZone("Asia/Tokyo");
        expect(todayYmd(new Date("2026-01-15T18:59:00Z"))).toBe("2026-01-15");
        expect(todayYmd(new Date("2026-01-15T19:01:00Z"))).toBe("2026-01-16");
        setDayZone("America/Edmonton");
        expect(todayYmd(new Date("2026-01-15T10:59:00Z"))).toBe("2026-01-14");
        expect(todayYmd(new Date("2026-01-15T11:01:00Z"))).toBe("2026-01-15");
    });

    it("crosses a year boundary", () => {
        setDayZone("UTC");
        expect(todayYmd(new Date("2027-01-01T02:00:00Z"))).toBe("2026-12-31");
    });

    it("uses the device's zone for a zone it doesn't know", () => {
        setDayZone("Local");
        expect(todayYmd(new Date(2026, 0, 15, 3, 59))).toBe("2026-01-14");
        expect(todayYmd(new Date(2026, 0, 15, 4, 0))).toBe("2026-01-15");
    });

    it("reads the user's clock, not the device's, with the calendar date past midnight", () => {
        setDayZone("Asia/Tokyo");
        expect(nowWallTime(new Date("2026-01-15T16:05:00Z"))).toBe("2026-01-16T01:05");
        setDayZone(null);
        expect(nowWallTime(new Date(2026, 0, 15, 9, 30))).toBe("2026-01-15T09:30");
    });

    it("day offsets count from the same today", () => {
        vi.useFakeTimers({ now: new Date("2026-01-15T18:59:00Z") });
        setDayZone("Asia/Tokyo");
        expect(offsetToDate(0)).toBe("2026-01-15");
        expect(offsetToDate(1)).toBe("2026-01-14");
        expect(offsetToDate(-1)).toBe("2026-01-16");
        expect(dateToOffset("2026-01-14")).toBe(1);
    });

    it("without a time, is the day on screen until the next refresh", () => {
        vi.useFakeTimers({ now: new Date(2026, 0, 15, 3, 59, 40) });
        refreshToday();
        const shown = computed(() => offsetToDate(1));
        expect(shown.value).toBe("2026-01-13");

        vi.setSystemTime(new Date(2026, 0, 15, 4, 0, 10));
        for (const day of [shown.value, offsetToDate(1)]) expect(day).toBe("2026-01-13");
        expect([todayYmd(), dateToOffset("2026-01-13")]).toEqual(["2026-01-14", 1]);
        expect(todayYmd(new Date())).toBe("2026-01-15");

        refreshToday();
        expect(shown.value).toBe("2026-01-14");
        expect([todayYmd(), offsetToDate(1), dateToOffset("2026-01-14")]).toEqual(["2026-01-15", "2026-01-14", 1]);
    });

    it("refreshes on focus, on becoming visible, and every minute", async () => {
        const on = new Map<string, () => void>();
        const target = { addEventListener: (type: string, run: () => void) => on.set(type, run) };
        vi.stubGlobal("document", target);
        vi.stubGlobal("window", target);
        vi.useFakeTimers({ now: new Date(2026, 0, 15, 12) });
        vi.resetModules();
        const { todayYmd: today } = await import("./today");
        expect(today()).toBe("2026-01-15");

        vi.setSystemTime(new Date(2026, 0, 16, 12));
        on.get("focus")!();
        expect(today()).toBe("2026-01-16");
        vi.setSystemTime(new Date(2026, 0, 17, 12));
        on.get("visibilitychange")!();
        expect(today()).toBe("2026-01-17");
        vi.setSystemTime(new Date(2026, 0, 18, 3, 59, 30));
        vi.advanceTimersByTime(60_000);
        expect(today()).toBe("2026-01-18");
    });
});
