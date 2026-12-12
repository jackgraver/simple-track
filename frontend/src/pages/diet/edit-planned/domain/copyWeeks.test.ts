import { describe, expect, it } from "vitest";
import { classify, previewSundays, targetDays, type CopyPlan } from "./copyWeeks";

const ALL = [true, true, true, true, true, true, true];
const plan = (p: Partial<CopyPlan>): CopyPlan => ({ source: "this", weeks: 2, weekdays: ALL, mode: "skip", ...p });

// The shown week's Sunday is 3 days ago (Wednesday today), so the week runs offsets 3..-3.
const SUN = 3;

describe("targetDays", () => {
    it("this week copies day for day into the following weeks", () => {
        const t = targetDays(plan({ weeks: 2 }), SUN);
        expect(t).toHaveLength(14);
        expect(t[0]).toEqual({ from: 3, to: -4, tag: null }); // Sun -> next Sun
        expect(t[6]).toEqual({ from: -3, to: -10, tag: null }); // Sat -> next Sat
        expect(t[7]).toEqual({ from: 3, to: -11, tag: null }); // the week after
    });

    it("last week starts at the shown week", () => {
        const t = targetDays(plan({ source: "last", weeks: 1 }), SUN);
        expect(t.map((x) => [x.from, x.to])[0]).toEqual([10, 3]);
    });

    it("a rotation alternates A and B from the week after", () => {
        const t = targetDays(plan({ source: "rotation", weeks: 3, weekdays: [false, true, false, false, false, false, false] }), SUN);
        expect(t).toEqual([
            { from: 9, to: -5, tag: "A" },
            { from: 2, to: -12, tag: "B" },
            { from: 9, to: -19, tag: "A" },
        ]);
    });

    it("skips weekdays that are off", () => {
        const t = targetDays(plan({ weeks: 1, weekdays: [true, false, false, false, false, false, true] }), SUN);
        expect(t.map((x) => x.to)).toEqual([-4, -10]);
    });
});

describe("classify", () => {
    it("fills empty days, keeps planned ones, leaves days whose source is empty", () => {
        const planned = new Set([3, 2, 1, -5]); // Sun, Mon, Tue planned this week; next Mon planned
        const r = classify(plan({ weeks: 1 }), SUN, planned);
        expect(r.kinds.get(-4)?.kind).toBe("fill");
        expect(r.kinds.get(-5)?.kind).toBe("keep");
        expect(r.kinds.get(-7)?.kind).toBe("nothing"); // Wed's source is empty
        expect(r.kinds.get(3)?.kind).toBe("source");
        expect(r.pairs).toEqual([
            { from: 3, to: -4 },
            { from: 1, to: -6 },
        ]);
        expect([r.fill, r.keep, r.replace]).toEqual([2, 1, 0]);
    });

    it("replace sends planned targets too", () => {
        const r = classify(plan({ weeks: 1, mode: "replace" }), SUN, new Set([2, -5]));
        expect(r.kinds.get(-5)?.kind).toBe("replace");
        expect(r.pairs).toEqual([{ from: 2, to: -5 }]);
        expect(r.replace).toBe(1);
    });

    it("never copies onto a past day", () => {
        const r = classify(plan({ source: "last", weeks: 1 }), SUN, new Set([10, 9, 8, 7, 6, 5, 4]));
        expect(r.kinds.get(3)?.kind).toBe("past");
        expect(r.kinds.get(0)?.kind).toBe("fill"); // today
        expect(r.past).toBe(3);
        expect(r.pairs.every((p) => p.to <= 0)).toBe(true);
    });
});

describe("previewSundays", () => {
    it("runs from the earliest source week to the last target week", () => {
        expect(previewSundays(plan({ weeks: 2 }), SUN)).toEqual([3, -4, -11]);
        expect(previewSundays(plan({ source: "rotation", weeks: 1 }), SUN)).toEqual([10, 3, -4]);
        expect(previewSundays(plan({ source: "last", weeks: 1 }), SUN)).toEqual([10, 3]);
    });
});
