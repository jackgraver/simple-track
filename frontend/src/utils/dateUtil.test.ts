import { describe, expect, it } from "vitest";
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
