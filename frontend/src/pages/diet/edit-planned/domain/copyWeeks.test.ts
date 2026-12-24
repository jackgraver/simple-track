import { describe, expect, it } from "vitest";
import { classify, dayTargets, nextWeeksDays, sourceDays, sundayOf, weekdayOf, weekTargets } from "./copyWeeks";

// The shown week: Sunday at offset 4 (Sun 11 when today is Thu 15), Saturday at -2.
const SUN = 4;

describe("weekdayOf / sundayOf", () => {
    it("counts from any Sunday, past or future", () => {
        expect(weekdayOf(4, SUN)).toBe(0);
        expect(weekdayOf(-2, SUN)).toBe(6);
        expect(weekdayOf(-3, SUN)).toBe(0);
        expect(weekdayOf(10, SUN)).toBe(1);
        expect(sundayOf(-8, SUN)).toBe(-3);
    });
});

describe("weekTargets", () => {
    it("this week copies day for day", () => {
        expect(weekTargets("this", SUN, [-8, -10])).toEqual([
            { from: SUN - 5, to: -8, tag: null },
            { from: SUN - 0, to: -10, tag: null },
        ]);
    });
    it("last week copies from the week before", () => {
        expect(weekTargets("last", SUN, [-1])).toEqual([{ from: SUN + 7 - 5, to: -1, tag: null }]);
    });
    it("a rotation alternates A and B from the week after the shown one", () => {
        const t = weekTargets("rotation", SUN, [-3, -10, -17]);
        expect(t.map((x) => x.tag)).toEqual(["A", "B", "A"]);
        expect(t.map((x) => x.from)).toEqual([SUN + 7, SUN, SUN + 7]);
    });
});

describe("classify", () => {
    const planned = new Set([SUN - 4, SUN - 5, -9]);
    const days = { hasMeals: planned, planned };
    it("fills empty days, keeps planned ones, leaves days whose source is empty", () => {
        const r = classify(weekTargets("this", SUN, [-7, -8, -9, -4]), sourceDays("this", SUN), days, "skip");
        expect(r.kinds.get(-7)?.kind).toBe("fill");
        expect(r.kinds.get(-8)?.kind).toBe("fill");
        expect(r.kinds.get(-4)?.kind).toBe("nothing");
        expect(r.pairs).toEqual([
            { from: SUN - 4, to: -7 },
            { from: SUN - 5, to: -8 },
        ]);
        expect([r.fill, r.keep, r.replace]).toEqual([2, 0, 0]);
    });
    it("replace sends planned targets too; keep counts them", () => {
        const t = dayTargets(SUN - 4, [-9, -10]);
        expect(classify(t, [SUN - 4], days, "replace").pairs).toEqual([
            { from: SUN - 4, to: -9 },
            { from: SUN - 4, to: -10 },
        ]);
        expect(classify(t, [SUN - 4], days, "skip").keep).toBe(1);
    });
    it("copies from a day whose meals were all logged; a target's logged meals don't keep it", () => {
        const eaten = { hasMeals: new Set([SUN - 4, -9]), planned: new Set<number>() };
        const r = classify(dayTargets(SUN - 4, [-9]), [SUN - 4], eaten, "skip");
        expect(r.kinds.get(-9)?.kind).toBe("fill");
        expect(r.pairs).toEqual([{ from: SUN - 4, to: -9 }]);
    });
    it("never copies onto a past day or a source", () => {
        const r = classify(dayTargets(0, [1, 0, -1]), [0], { hasMeals: new Set([0]), planned: new Set([0]) }, "skip");
        expect(r.kinds.get(1)?.kind).toBe("past");
        expect(r.kinds.get(0)?.kind).toBe("source");
        expect(r.pairs).toEqual([{ from: 0, to: -1 }]);
    });
});

describe("nextWeeksDays", () => {
    it("is the following weeks, not before today", () => {
        const days = nextWeeksDays(SUN, 2);
        expect(days[0]).toBe(-3);
        expect(days[days.length - 1]).toBe(-16);
        expect(days).toHaveLength(14);
        expect(nextWeeksDays(SUN + 7, 1)).toEqual([0, -1, -2]);
    });
});
