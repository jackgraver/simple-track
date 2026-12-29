import { describe, expect, it } from "vitest";
import { onlyWeight } from "./onlyWeight";

describe("onlyWeight", () => {
    const manual = { ID: 1, CreatedAt: "2026-11-22T08:00:00Z", date: "2026-11-22" as const, weight_lbs: 180, measured_at: null, bmi: null };

    it("is true for a manual entry", () => {
        expect(onlyWeight(manual)).toBe(true);
    });

    it.each([{ measured_at: "2026-11-22T07:00:00Z" }, { whr: 0.9 }, { remarks: "after a run" }, { logged_by: 2 }])(
        "is false when saving again would lose %o",
        (extra) => {
            expect(onlyWeight({ ...manual, ...extra })).toBe(false);
        },
    );
});
