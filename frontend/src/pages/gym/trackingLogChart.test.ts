import { describe, expect, it } from "vitest";

import { trackingChartLabel } from "./trackingLogChart";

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
