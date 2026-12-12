import { describe, expect, it } from "vitest";
import type { Frequency } from "~/api/workout/types";
import {
    frequencyLabel,
    frequencySummary,
    nextText,
    notDueLine,
    offsetFor,
    ordinal,
    periodOf,
    periodStart,
    presetOf,
    startChoices,
    withRule,
    type Now,
} from "./frequency";

const sessions = (n: number, offset: number): Frequency => ({ every_n: n, every_offset: offset, every_unit: "session" });
// Thursday 8 Jan 2026: week 2922 (Sunday 4 Jan) since the epoch, as the server counts it.
const thu: Now = { today: "2026-01-08", sessions: { next_session: 5, last_on: "2025-12-30" } };

describe("frequency", () => {
    it("labels how often an item comes up", () => {
        expect(frequencyLabel(undefined)).toBe("");
        expect(frequencyLabel({ every_n: 1, every_offset: 0 })).toBe("");
        expect(frequencyLabel(sessions(2, 1))).toBe("Every other session");
        expect(frequencyLabel(sessions(3, 0))).toBe("Every 3rd session");
        expect(frequencyLabel({ every_n: 2, every_offset: 0, every_unit: "week" })).toBe("Every 2 weeks");
        expect(frequencyLabel({ every_n: 1, every_offset: 0, every_unit: "month" })).toBe("First session of the month");
        expect(frequencyLabel({ every_n: 3, every_offset: 0, every_unit: "month" })).toBe("Every 3 months");
    });

    it("writes ordinals", () => {
        expect([1, 2, 3, 4, 11, 12, 13, 21, 22, 52].map(ordinal)).toEqual(["1st", "2nd", "3rd", "4th", "11th", "12th", "13th", "21st", "22nd", "52nd"]);
    });

    it("matches presets, else custom", () => {
        expect(presetOf(sessions(1, 0))).toBe("every");
        expect(presetOf(sessions(3, 2))).toBe("third");
        expect(presetOf({ every_n: 2, every_offset: 1, every_unit: "week" })).toBe("fortnight");
        expect(presetOf({ every_n: 1, every_offset: 0, every_unit: "month" })).toBe("month");
        expect(presetOf(sessions(5, 0))).toBe("custom");
    });

    it("counts weeks from Sunday and months from year 0, like the server", () => {
        expect(periodOf("2026-01-04", "week")).toBe(2922);
        expect(periodOf("2026-01-10", "week")).toBe(2922);
        expect(periodOf("2026-01-11", "week")).toBe(2923);
        expect(periodStart(2924, "week")).toBe("2026-01-18");
        expect(periodOf("2026-02-28", "month")).toBe(2026 * 12 + 1);
        expect(periodStart(2026 * 12 + 11, "month")).toBe("2026-12-01");
    });

    it("says when it next comes up", () => {
        expect(nextText(sessions(3, 4), thu)).toBe("next session");
        expect(nextText(sessions(3, 0), thu)).toBe("in 3 sessions");
        expect(nextText(sessions(3, 0), { ...thu, sessions: undefined })).toBe("");
        expect(nextText({ every_n: 2, every_offset: 0, every_unit: "week" }, thu)).toBe("this week");
        expect(nextText({ every_n: 3, every_offset: 2924 % 3, every_unit: "week" }, thu)).toBe("week of 18 Jan");
        expect(nextText({ every_n: 1, every_offset: 0, every_unit: "month" }, thu)).toBe("this month");
        expect(nextText({ every_n: 3, every_offset: (2026 * 12 + 2) % 3, every_unit: "month" }, thu)).toBe("in March");
        expect(frequencySummary(sessions(3, 0), thu)).toBe("Every 3rd session · in 3 sessions");
        expect(frequencySummary(undefined, thu)).toBe("");
    });

    it("skips a period the routine was already trained in", () => {
        const trained: Now = { ...thu, sessions: { next_session: 5, last_on: "2026-01-06" } };
        expect(nextText({ every_n: 1, every_offset: 0, every_unit: "month" }, trained)).toBe("next month");
        expect(nextText({ every_n: 2, every_offset: 0, every_unit: "week" }, trained)).toBe("week of 18 Jan");
    });

    it("offers when it starts, soonest first", () => {
        expect(startChoices(sessions(3, 0), thu)).toEqual([
            { label: "Next session", value: 1 },
            { label: "In 2 sessions", value: 2 },
            { label: "In 3 sessions", value: 0 },
        ]);
        expect(startChoices(sessions(2, 0), { ...thu, sessions: null }).map((c) => c.label)).toEqual(["Sessions 1, 3, 5, …", "Sessions 2, 4, 6, …"]);
        expect(startChoices({ every_n: 3, every_offset: 0, every_unit: "week" }, thu).map((c) => c.label)).toEqual([
            "This week",
            "Next week",
            "Week of 18 Jan",
        ]);
        expect(startChoices({ every_n: 1, every_offset: 0, every_unit: "month" }, thu)).toHaveLength(1);
    });

    it("starts a new rule at the next chance", () => {
        expect(withRule("session", 3, thu)).toEqual(sessions(3, 1));
        expect(withRule("week", 2, thu)).toEqual({ every_n: 2, every_offset: 0, every_unit: "week" });
        expect(offsetFor(withRule("week", 2, thu), 1, thu)).toBe(1);
        const trained: Now = { ...thu, sessions: { next_session: 5, last_on: "2026-01-06" } };
        expect(nextText(withRule("week", 2, trained), trained)).toBe("next week");
        expect(nextText(withRule("month", 2, trained), trained)).toBe("next month");
    });

    it("summarises what's off this session", () => {
        expect(
            notDueLine(
                [
                    { plan_id: 1, exercise_id: 4, name: "1RM test", every_unit: "session", next_in: 2 },
                    { plan_id: 1, block_id: 7, block_type: "mobility", name: "", next_in: 1 },
                    { plan_id: 1, exercise_id: 5, name: "Deload", every_unit: "week", next_on: "2026-01-11" },
                    { plan_id: 1, exercise_id: 6, name: "Max test", every_unit: "month", next_on: "2026-03-01" },
                ],
                "2026-01-08",
            ),
        ).toBe("1RM test (in 2 sessions) · Mobility (next session) · Deload (next week) · Max test (in March)");
    });
});
