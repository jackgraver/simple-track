import { describe, expect, it, vi } from "vitest";
import { ymdMonthsAgo } from "./dateUtil";

describe("ymdMonthsAgo", () => {
    it("clamps to the end of a shorter month", () => {
        expect(ymdMonthsAgo(1, new Date(2026, 2, 31))).toBe("2026-02-28");
        expect(ymdMonthsAgo(3, new Date(2026, 4, 31))).toBe("2026-02-28");
        expect(ymdMonthsAgo(1, new Date(2028, 2, 30))).toBe("2028-02-29");
    });

    it("crosses year boundaries", () => {
        expect(ymdMonthsAgo(12, new Date(2026, 0, 15))).toBe("2025-01-15");
        expect(ymdMonthsAgo(3, new Date(2026, 1, 10))).toBe("2025-11-10");
    });
});

it.each(["America/Edmonton", "UTC", "Asia/Tokyo"])("formats a day as itself in %s", async (zone) => {
    vi.stubEnv("TZ", zone);
    vi.resetModules(); // its formatters take the zone when they are created
    const { formatDateLong } = await import("./dateUtil");
    expect(formatDateLong("2026-12-01")).toBe("Tuesday December 1st, 2026");
    expect(formatDateLong("2026-03-08")).toBe("Sunday March 8th, 2026");
    expect(formatDateLong("2026-11-12T12:00:00")).toBe("Thursday November 12th, 2026");
    vi.unstubAllEnvs();
});
