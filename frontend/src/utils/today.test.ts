import { afterEach, describe, expect, it, vi } from "vitest";
import { dateToOffset } from "~/api/workout/dates";
import { dateAtDietDayOffset, ymdForDayOffset } from "./dateUtil";
import { setDayZone, todayYmd } from "./today";

afterEach(() => {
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

    it("day offsets count from the same today", () => {
        vi.useFakeTimers({ now: new Date("2026-01-15T18:59:00Z") });
        setDayZone("Asia/Tokyo");
        expect(ymdForDayOffset(0)).toBe("2026-01-15");
        expect(ymdForDayOffset(1)).toBe("2026-01-14");
        expect(dateAtDietDayOffset(-1).getDate()).toBe(16);
        expect(dateToOffset("2026-01-14")).toBe(1);
    });
});
