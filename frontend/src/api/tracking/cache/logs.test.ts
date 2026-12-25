import { describe, expect, it } from "vitest";
import { tempIdFor } from "~/api/ids";
import type { BodyWeightLog } from "~/api/tracking/types";
import {
    optimisticWaterLog,
    reconcileByDay,
    revertUpsertByDay,
    saveStepsPatch,
    saveWeightPatch,
    waterPathRef,
} from "./logs";

describe("water", () => {
    it("builds a row on a temp id, with the preset only when given", () => {
        const now = new Date("2026-11-22T10:00:00Z");
        const row = { ID: tempIdFor("c1"), client_id: "c1", date: "2026-11-22", amount_oz: 16, CreatedAt: now.toISOString() };
        const vars = { client_id: "c1", date: "2026-11-22", amountOz: 16 };
        expect(optimisticWaterLog(vars, now)).toEqual({ ...row, preset_id: null, preset: null });
        const preset = { ID: 3, name: "Bottle", amount_oz: 16 };
        expect(optimisticWaterLog({ ...vars, presetId: 3, preset }, now)).toEqual({ ...row, preset_id: 3, preset });
    });

    it("addresses an entry by client_id when it has one, else by id", () => {
        expect(waterPathRef({ id: -5, date: "d", client_id: "c1" })).toBe("c1");
        expect(waterPathRef({ id: 7, date: "d" })).toBe("7");
    });
});

const wt = (date: string, lbs: number, ID = 1): BodyWeightLog => ({ ID, date, weight_lbs: lbs });

describe("weight / steps upsert by day", () => {
    it("overwrites the day's row, keeping other fields (Renpho metrics)", () => {
        const old = [{ ...wt("2026-11-22T00:00:00Z", 180, 5), bmi: 24 }, wt("2026-11-21T00:00:00Z", 181, 4)];
        const next = saveWeightPatch(old, { date: "2026-11-22", weightLbs: 179 });
        expect(next).toHaveLength(2);
        expect(next[0]).toMatchObject({ ID: 5, weight_lbs: 179, bmi: 24 });
    });

    it("inserts a new day newest-first", () => {
        const old = [wt("2026-11-22T00:00:00Z", 180), wt("2026-11-20T00:00:00Z", 182)];
        const next = saveWeightPatch(old, { date: "2026-11-21", weightLbs: 181 });
        expect(next.map((r) => r.date.slice(0, 10))).toEqual(["2026-11-22", "2026-11-21", "2026-11-20"]);
        expect(saveStepsPatch([], { date: "2026-11-21", steps: 9000 })).toEqual([{ ID: 0, date: "2026-11-21", steps: 9000 }]);
    });

    it("revert restores the previous row, or removes an inserted one, leaving other days alone", () => {
        const snap = [wt("2026-11-22T00:00:00Z", 180, 5)];
        const overwritten = saveWeightPatch(snap, { date: "2026-11-22", weightLbs: 170 });
        expect(revertUpsertByDay(overwritten, "2026-11-22", snap)).toEqual(snap);

        const inserted = saveWeightPatch(snap, { date: "2026-11-21", weightLbs: 181 });
        const other = saveWeightPatch(inserted, { date: "2026-11-20", weightLbs: 190 });
        expect(revertUpsertByDay(other, "2026-11-21", snap).map((r) => r.date.slice(0, 10))).toEqual(["2026-11-22", "2026-11-20"]);
    });

    it("reconcile writes the server row (real ID) over the optimistic one", () => {
        const optimistic = saveWeightPatch([], { date: "2026-11-22", weightLbs: 179 });
        const next = reconcileByDay(optimistic, wt("2026-11-22T00:00:00Z", 179, 77));
        expect(next).toEqual([wt("2026-11-22T00:00:00Z", 179, 77)]);
    });
});
