import { beforeEach, describe, expect, it, vi } from "vitest";
import { ref } from "vue";
import type { WaterSettings } from "~/api/tracking/types";

const query = vi.hoisted(() => ({ shown: {} as any, own: {} as any }));
vi.mock("~/api/tracking/queries", () => ({
    useWaterSettings: () => query.shown,
    useOwnWaterSettings: () => query.own,
}));

import { useWaterPrefs } from "./useWaterPrefs";

const fake = () => ({ data: ref<WaterSettings>(), isError: ref(false), error: ref(null), refetch: vi.fn() });

beforeEach(() => {
    query.shown = fake();
    query.own = fake();
});

describe("useWaterPrefs", () => {
    it("has no goal until both settings load, so the default never shows for a saved one", () => {
        const prefs = useWaterPrefs();
        expect([prefs.goalOz.value, prefs.isPending.value]).toEqual([null, true]);
        query.shown.data.value = { goal_oz: 100, display_unit: null };
        expect(prefs.goalOz.value).toBeNull();
        query.own.data.value = { goal_oz: 100, display_unit: null };
        expect([prefs.goalOz.value, prefs.isPending.value]).toEqual([100, false]);
    });

    it("falls back to 64 oz once loaded without a goal", () => {
        query.shown.data.value = query.own.data.value = { goal_oz: null, display_unit: null };
        const prefs = useWaterPrefs();
        expect([prefs.goalOz.value, prefs.displayUnit.value]).toEqual([64, "oz"]);
    });

    it("shows ounces in the chosen unit", () => {
        query.shown.data.value = query.own.data.value = { goal_oz: null, display_unit: "ml" };
        const prefs = useWaterPrefs();
        expect(prefs.formatVolumeFromOz(8)).toEqual({ value: 236.6, unit: "ml" });
        expect(prefs.ozFromDisplayAmount(236.588, "ml")).toBeCloseTo(8, 3);
        expect(prefs.ozFromDisplayAmount(8, "oz")).toBe(8);
    });
});
