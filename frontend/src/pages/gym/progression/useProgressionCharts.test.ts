import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ref } from "vue";
import type { ProgressionEntry } from "~/api/workout/types";
import type { Ymd } from "~/utils/day";
import { useProgressionCharts, type ProgressionRange } from "./useProgressionCharts";

const set = (date: Ymd, weight: number, reps: number): ProgressionEntry => ({ date, weight, reps });

describe("useProgressionCharts", () => {
    beforeEach(() => {
        vi.useFakeTimers();
        vi.setSystemTime(new Date(2026, 0, 15, 12));
    });
    afterEach(() => vi.useRealTimers());

    const entries = ref([
        set("2025-01-14", 60, 5),
        set("2025-01-15", 70, 5),
        set("2025-07-14", 75, 5),
        set("2025-07-15", 80, 10),
        set("2025-10-14", 85, 8),
        set("2025-10-15", 90, 8),
        set("2025-12-14", 95, 8),
        set("2025-12-15", 100, 8),
        set("2025-12-15", 100, 6),
        set("2026-01-13", 105, 5),
    ]);

    it("each range starts on the same day that many months ago, and switching it refilters", () => {
        const range = ref<ProgressionRange>("1m");
        const { progressionDayGroups } = useProgressionCharts(entries, range);
        const oldest = (r: ProgressionRange) => {
            range.value = r;
            return progressionDayGroups.value.slice(-1)[0]!.dayKey;
        };
        expect(oldest("1m")).toBe("2025-12-15");
        expect(oldest("3m")).toBe("2025-10-15");
        expect(oldest("6m")).toBe("2025-07-15");
        expect(oldest("1y")).toBe("2025-01-15");
        expect(oldest("all")).toBe("2025-01-14");
    });

    it("groups sets by day, newest day first, sets in order", () => {
        const { progressionDayGroups } = useProgressionCharts(entries, ref("1m"));
        expect(progressionDayGroups.value).toEqual([
            { dayKey: "2026-01-13", dateLabel: "Jan 13, 2026", sets: [{ weight: 105, reps: 5 }] },
            { dayKey: "2025-12-15", dateLabel: "Dec 15, 2025", sets: [{ weight: 100, reps: 8 }, { weight: 100, reps: 6 }] },
        ]);
    });

    it("has no data when every set is older than the range", () => {
        const { hasProgressionData } = useProgressionCharts(ref([set("2025-06-01", 80, 10)]), ref("1m"));
        expect(hasProgressionData.value).toBe(false);
    });
});
