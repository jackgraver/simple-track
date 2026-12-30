import { describe, expect, it } from "vitest";
import type { ProgressionEntry } from "~/api/workout/types";
import { recentSessions } from "./recentSessions";
import type { Ymd } from "~/utils/day";

const set = (date: Ymd, weight: number, reps: number, extra: Partial<ProgressionEntry> = {}): ProgressionEntry => ({ date, weight, reps, ...extra });

describe("recentSessions", () => {
    it("returns the latest days before the logging day, newest first, sets in order", () => {
        const entries = [
            set("2026-01-01", 100, 8),
            set("2026-01-08", 105, 8),
            set("2026-01-08", 105, 7),
            set("2026-01-11", 105, 9),
            set("2026-01-04", 100, 9),
            set("2026-01-15", 110, 5),
        ];
        expect(recentSessions(entries, "2026-01-15", 3)).toEqual([
            { dayKey: "2026-01-11", sets: ["105 × 9"] },
            { dayKey: "2026-01-08", sets: ["105 × 8", "105 × 7"] },
            { dayKey: "2026-01-04", sets: ["100 × 9"] },
        ]);
    });

    it("joins a unilateral pair left first, whichever side was logged first", () => {
        const entries = [
            set("2026-01-08", 50, 9, { side: "right", pair_id: "a" }),
            set("2026-01-08", 50, 8, { side: "left", pair_id: "a" }),
            set("2026-01-08", 50, 7, { side: "left", pair_id: "b" }),
        ];
        expect(recentSessions(entries, "2026-01-15", 3)[0]!.sets).toEqual(["L 50 × 8 · R 50 × 9", "L 50 × 7"]);
    });

    it("rounds weights to the half pound", () => {
        expect(recentSessions([set("2026-01-08", 52.27, 8)], "2026-01-15", 1)[0]!.sets).toEqual(["52.5 × 8"]);
    });
});
