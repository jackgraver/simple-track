import { afterEach, describe, expect, it, vi } from "vitest";

import { seriesLastDaysThroughSelectedDay, seriesThroughSelectedDay, trackingChartLabel } from "./trackingLogChart";

describe("trackingChartLabel", () => {
    it("lists every point when there are few", () => {
        expect(trackingChartLabel("Steps per day", { labels: ["Jan 1", "Jan 2"], values: [8000, 0] })).toBe(
            `Steps per day: Jan 1 ${(8000).toLocaleString()}, Jan 2 0`,
        );
    });

    it("lists only the most recent points when there are many", () => {
        const labels = ["a", "b", "c", "d"];
        expect(trackingChartLabel("Weight", { labels, values: [1, 2, 3, 4] }, 2)).toBe("Weight, last 2 of 4 entries: c 3, d 4");
    });

    it("says when there are no entries", () => {
        expect(trackingChartLabel("Weight", { labels: [], values: [] })).toBe("Weight: no entries");
    });
});

describe("chart series west of UTC", () => {
    afterEach(() => vi.unstubAllEnvs());
    const rows = [
        { date: "2026-03-09", value: 3 },
        { date: "2026-03-08", value: 2 },
        { date: "2026-03-06", value: 1 },
    ] as const;

    it("labels each point with its own day and stops at the selected one", () => {
        vi.stubEnv("TZ", "America/Edmonton");
        expect(seriesThroughSelectedDay(rows, "2026-03-08")).toEqual({ labels: ["Mar 6", "Mar 8"], values: [1, 2] });
    });

    it("adds the year once the points span one", () => {
        const long = [...rows, { date: "2025-03-08", value: 4 } as const];
        expect(seriesThroughSelectedDay(long, "2026-03-08").labels).toEqual(["Mar 8, 2025", "Mar 6, 2026", "Mar 8, 2026"]);
    });

    it("has one bar per day across the clock change, 0 where nothing was logged", () => {
        vi.stubEnv("TZ", "America/Edmonton");
        expect(seriesLastDaysThroughSelectedDay(rows, "2026-03-09", 4)).toEqual({
            labels: ["Mar 6", "Mar 7", "Mar 8", "Mar 9"],
            values: [1, 0, 2, 3],
        });
    });
});
