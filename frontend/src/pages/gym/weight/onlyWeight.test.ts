import { describe, expect, it } from "vitest";
import { onlyWeight } from "./onlyWeight";

describe("onlyWeight", () => {
    const manual = { ID: 1, date: "2026-11-22" as const, weight_lbs: 180 };

    it("is true for a manual entry", () => {
        expect(onlyWeight(manual)).toBe(true);
    });

    it.each([{ bmi: 24 }, { imported: true }, { logged_by: 2 }])(
        "is false when saving again would lose %o",
        (extra) => {
            expect(onlyWeight({ ...manual, ...extra })).toBe(false);
        },
    );
});
