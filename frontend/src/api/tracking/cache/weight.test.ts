import { describe, expect, it } from "vitest";

import type { BodyWeightLog } from "~/api/tracking/types";
import type { Ymd } from "~/utils/day";
import {
    addFetched,
    addSpan,
    deleteWeightInHistory,
    missingSpans,
    revertWeightInHistory,
    saveWeightInHistory,
    type Span,
    type WeightHistory,
} from "./weight";

const span = (from: Ymd, to: Ymd): Span => ({ from, to });
const log = (date: Ymd, weight_lbs = 180): BodyWeightLog => ({ ID: 1, date, weight_lbs });

describe("spans", () => {
    it("joins spans that overlap or touch, and keeps others apart", () => {
        const march = span("2026-03-01", "2026-03-31");
        expect(addSpan([march], span("2026-04-01", "2026-04-10"))).toEqual([span("2026-03-01", "2026-04-10")]);
        expect(addSpan([march], span("2026-03-05", "2026-03-06"))).toEqual([march]);
        expect(addSpan([march], span("2026-01-01", "2026-02-27"))).toEqual([span("2026-01-01", "2026-02-27"), march]);
    });

    it("finds only the days not loaded, on both sides and between", () => {
        const spans = [span("2026-02-01", "2026-02-10"), span("2026-03-01", "2026-03-10")];
        expect(missingSpans(spans, span("2026-02-03", "2026-02-10"))).toEqual([]);
        expect(missingSpans(spans, span("2026-01-20", "2026-03-15"))).toEqual([
            span("2026-01-20", "2026-01-31"),
            span("2026-02-11", "2026-02-28"),
            span("2026-03-11", "2026-03-15"),
        ]);
    });
});

describe("history", () => {
    const newest = log("2026-03-10");
    const history: WeightHistory = {
        logs: [newest, log("2026-03-02")],
        first: "2026-03-02",
        latest: newest,
        spans: [span("2026-03-01", "2026-03-10")],
    };

    it("replaces the fetched days and keeps the rest", () => {
        const next = addFetched(history, [
            { span: span("2026-02-01", "2026-03-05"), page: { logs: [log("2026-02-03")], first: "2026-02-03", latest: newest } },
        ]);
        expect(next.logs.map((l) => l.date)).toEqual(["2026-03-10", "2026-02-03"]);
        expect(next.first).toBe("2026-02-03");
        expect(next.spans).toEqual([span("2026-02-01", "2026-03-10")]);
    });

    it("moves the latest log with a save or a delete, and back on failure", () => {
        const savedToday = saveWeightInHistory(history, { date: "2026-03-11", weightLbs: 179 });
        expect(savedToday.latest).toMatchObject({ date: "2026-03-11", weight_lbs: 179 });
        expect(revertWeightInHistory(savedToday, "2026-03-11", history)).toEqual(history);
        expect(saveWeightInHistory(history, { date: "2026-03-05", weightLbs: 179 }).latest).toBe(newest);

        const deleted = deleteWeightInHistory(history, "2026-03-10");
        expect(deleted.latest?.date).toBe("2026-03-02");
        expect(revertWeightInHistory(deleted, "2026-03-10", history)).toEqual(history);
    });

    it("moves the first day the same way", () => {
        const earlier = saveWeightInHistory(history, { date: "2026-03-01", weightLbs: 179 });
        expect(earlier.first).toBe("2026-03-01");
        expect(revertWeightInHistory(earlier, "2026-03-01", history)).toEqual(history);

        const deleted = deleteWeightInHistory(history, "2026-03-02");
        expect(deleted.first).toBe("2026-03-10");
        expect(revertWeightInHistory(deleted, "2026-03-02", history)).toEqual(history);
    });
});
