import { describe, expect, it } from "vitest";
import { frequencyLabel, notDueLine, ordinal, sessionsHint, withEveryN } from "./frequency";

describe("frequency", () => {
    it("labels how often an item comes up", () => {
        expect(frequencyLabel(undefined)).toBe("");
        expect(frequencyLabel({ every_n: 1, every_offset: 0 })).toBe("");
        expect(frequencyLabel({ every_n: 2, every_offset: 1 })).toBe("Every other session");
        expect(frequencyLabel({ every_n: 3, every_offset: 0 })).toBe("Every 3rd session");
        expect(frequencyLabel({ every_n: 12, every_offset: 0 })).toBe("Every 12th session");
    });

    it("writes ordinals", () => {
        expect([1, 2, 3, 4, 11, 12, 13, 21, 22, 52].map(ordinal)).toEqual(["1st", "2nd", "3rd", "4th", "11th", "12th", "13th", "21st", "22nd", "52nd"]);
    });

    it("lists the sessions it falls on", () => {
        expect(sessionsHint({ every_n: 1, every_offset: 0 })).toBe("Every session");
        expect(sessionsHint({ every_n: 3, every_offset: 0 })).toBe("Sessions 1, 4, 7, …");
        expect(sessionsHint({ every_n: 3, every_offset: 2 })).toBe("Sessions 3, 6, 9, …");
    });

    it("keeps the offset only while it fits", () => {
        expect(withEveryN({ every_n: 4, every_offset: 2 }, 3)).toEqual({ every_n: 3, every_offset: 2 });
        expect(withEveryN({ every_n: 4, every_offset: 3 }, 2)).toEqual({ every_n: 2, every_offset: 0 });
    });

    it("summarises what's off this session", () => {
        expect(
            notDueLine([
                { plan_id: 1, exercise_id: 4, name: "1RM test", next_in: 2 },
                { plan_id: 1, block_id: 7, block_type: "mobility", name: "", next_in: 1 },
            ]),
        ).toBe("1RM test (in 2 sessions) · Mobility (next session)");
    });
});
