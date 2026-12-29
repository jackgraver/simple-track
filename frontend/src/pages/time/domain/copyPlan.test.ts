import { describe, expect, it } from "vitest";
import type { Ymd } from "~/utils/day";
import { copyMessage, copyTargets, fromLastWeek } from "./copyPlan";

const ymd = (d: number) => `2026-01-${String(d).padStart(2, "0")}` as Ymd;
const TODAY = ymd(15); // a Thursday; its week is the 11th to the 17th

it("copies last week onto the days that are left", () => {
    expect(fromLastWeek(ymd(11), TODAY)).toEqual([15, 16, 17].map((d) => ({ from: ymd(d - 7), to: ymd(d) })));
    expect(fromLastWeek(ymd(18), TODAY)).toHaveLength(7);
    expect(fromLastWeek(ymd(4), TODAY)).toEqual([]);
});

describe("days to copy a day to", () => {
    it("are the rest of its week and the next one", () => {
        expect(copyTargets(ymd(15), TODAY)).toEqual([[16, 17].map(ymd), [18, 19, 20, 21, 22, 23, 24].map(ymd)]);
        expect(copyTargets(ymd(19), TODAY)[0]).toEqual([18, 20, 21, 22, 23, 24].map(ymd));
    });

    it("start from today for a day that is over", () => {
        expect(copyTargets(ymd(2), TODAY)[0]).toEqual([15, 16, 17].map(ymd));
    });
});

it("says what was left out", () => {
    expect(copyMessage({ created_ids: [1], skipped: 0 })).toBe("Copied 1 block");
    expect(copyMessage({ created_ids: [1, 2], skipped: 3 })).toBe("Copied 2 blocks, left out 3 that overlapped your plan");
    expect(copyMessage({ created_ids: [], skipped: 0 })).toBe("Nothing planned to copy");
});
