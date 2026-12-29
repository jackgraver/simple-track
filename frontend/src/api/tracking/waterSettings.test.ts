import { beforeEach, describe, expect, it, vi } from "vitest";
import { runAs } from "~/api/owner";
import { LEGACY_WATER_PREFS_KEY } from "~/utils/userStorage";
import type { WaterSettings } from "./types";

const api = vi.hoisted(() => ({ fetchWaterSettings: vi.fn(), importWaterSettings: vi.fn() }));
vi.mock("~/api/tracking/endpoints", () => api);
const user = vi.hoisted(() => ({ value: 1 as number | null }));
vi.mock("~/utils/userStorage", async (orig) => ({
    ...(await orig<typeof import("~/utils/userStorage")>()),
    currentUserId: user,
}));

import { hasDeviceWaterSettings, loadWaterSettings } from "./waterSettings";

const store = new Map<string, string>();
vi.stubGlobal("window", {
    localStorage: {
        getItem: (k: string) => store.get(k) ?? null,
        setItem: (k: string, v: string) => void store.set(k, v),
        removeItem: (k: string) => void store.delete(k),
    },
});

const unset: WaterSettings = { goal_oz: null, display_unit: null };
const onDevice = (goalOz: unknown, displayUnit: unknown) =>
    store.set(LEGACY_WATER_PREFS_KEY, JSON.stringify({ goalOz, displayUnit }));
const refusal = (status: number) => Object.assign(new Error("refused"), { isAxiosError: true, response: { status } });

describe("loadWaterSettings", () => {
    beforeEach(() => {
        store.clear();
        vi.resetAllMocks();
        user.value = 1;
        api.fetchWaterSettings.mockResolvedValue(unset);
    });

    it("uploads the device's values once when the server has none", async () => {
        const saved = { goal_oz: 100, display_unit: "ml" };
        api.importWaterSettings.mockResolvedValue(saved);
        onDevice(100, "ml");
        expect(await loadWaterSettings()).toEqual(saved);
        expect(await loadWaterSettings()).toEqual(unset);
        expect(api.importWaterSettings).toHaveBeenCalledExactlyOnceWith({ goal_oz: 100, display_unit: "ml" });
    });

    it.each([
        ["nothing saved", () => undefined],
        ["the defaults", () => onDevice(64, "oz")],
        ["unusable values", () => onDevice(-5, "cups")],
        ["broken JSON", () => store.set(LEGACY_WATER_PREFS_KEY, "{")],
    ])("uploads nothing from a device with %s", async (_name, arrange) => {
        arrange();
        expect(hasDeviceWaterSettings()).toBe(false);
        expect(await loadWaterSettings()).toEqual(unset);
        expect(api.importWaterSettings).not.toHaveBeenCalled();
    });

    it("uploads only what differs from the defaults and the server doesn't have", async () => {
        onDevice(64, "ml");
        await loadWaterSettings();
        expect(api.importWaterSettings).toHaveBeenLastCalledWith({ display_unit: "ml" });

        onDevice(100, "ml");
        api.fetchWaterSettings.mockResolvedValue({ goal_oz: 80, display_unit: null });
        await loadWaterSettings();
        expect(api.importWaterSettings).toHaveBeenLastCalledWith({ display_unit: "ml" });

        onDevice(100, "ml");
        api.fetchWaterSettings.mockResolvedValue({ goal_oz: 80, display_unit: "oz" });
        expect(await loadWaterSettings()).toEqual({ goal_oz: 80, display_unit: "oz" });
        expect(api.importWaterSettings).toHaveBeenCalledTimes(2);
        expect(store.size).toBe(0);
    });

    it("keeps the device's values for another try when the upload fails", async () => {
        onDevice(100, "oz");
        for (const status of [401, 403, 500]) {
            api.importWaterSettings.mockRejectedValueOnce(refusal(status));
            await expect(loadWaterSettings()).rejects.toThrow("refused");
            expect(hasDeviceWaterSettings()).toBe(true);
        }
        api.importWaterSettings.mockRejectedValueOnce(refusal(400));
        expect(await loadWaterSettings()).toEqual(unset);
        expect(store.size).toBe(0);
    });

    it("leaves the device's values alone when loading someone else's settings", async () => {
        onDevice(100, "oz");
        expect(await runAs(7, loadWaterSettings)).toEqual(unset);
        expect(api.importWaterSettings).not.toHaveBeenCalled();
        expect(hasDeviceWaterSettings()).toBe(true);
    });

    it("uploads nothing for the next user after a sign-out during the fetch", async () => {
        onDevice(100, "oz");
        api.fetchWaterSettings.mockImplementation(async () => {
            store.clear();
            user.value = 2;
            return unset;
        });
        await loadWaterSettings();
        expect(api.importWaterSettings).not.toHaveBeenCalled();
    });
});
