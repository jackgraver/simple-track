import { httpStatus } from "~/api/httpError";
import { requestOwner, runAs } from "~/api/owner";
import { fetchWaterSettings, importWaterSettings } from "~/api/tracking/endpoints";
import type { WaterDisplayUnit, WaterSettings } from "~/api/tracking/types";
import { currentUserId, LEGACY_WATER_PREFS_KEY } from "~/utils/userStorage";

export const DEFAULT_WATER_GOAL_OZ = 64;
export const DEFAULT_WATER_UNIT: WaterDisplayUnit = "oz";

function dropDeviceSettings(): void {
    try {
        window.localStorage.removeItem(LEGACY_WATER_PREFS_KEY);
    } catch {
        // storage unavailable
    }
}

/** What this device saved before the server stored it, without values that are just the defaults. */
function deviceSettings(): Partial<WaterSettings> {
    if (currentUserId.value === null) return {};
    const out: Partial<WaterSettings> = {};
    try {
        const saved = JSON.parse(window.localStorage.getItem(LEGACY_WATER_PREFS_KEY) ?? "{}") as {
            goalOz?: unknown;
            displayUnit?: unknown;
        } | null;
        const goal = saved?.goalOz;
        if (typeof goal === "number" && Number.isFinite(goal) && goal > 0 && goal !== DEFAULT_WATER_GOAL_OZ) out.goal_oz = goal;
        if (saved?.displayUnit === "ml") out.display_unit = "ml";
    } catch {
        // unreadable or unavailable: nothing to upload
    }
    return out;
}

/** Whether this device still has a goal or unit the server hasn't been offered. */
export function hasDeviceWaterSettings(): boolean {
    return Object.keys(deviceSettings()).length > 0;
}

/**
 * Fetches the settings, first uploading what this device saved locally if the server is missing it.
 * Part of the fetch so nothing shows the defaults in between, and a failed upload is retried with it.
 */
export async function loadWaterSettings(): Promise<WaterSettings> {
    const own = requestOwner() == null;
    const saved = await fetchWaterSettings();
    if (!own) return saved;

    // Read only now: a sign-out during the fetch has cleared it.
    const device = deviceSettings();
    if (saved.goal_oz !== null) delete device.goal_oz;
    if (saved.display_unit !== null) delete device.display_unit;
    let result = saved;
    if (Object.keys(device).length > 0) {
        try {
            result = await runAs(null, () => importWaterSettings(device));
        } catch (err) {
            const refusedForGood = httpStatus(err) === 400;
            if (!refusedForGood) throw err;
        }
    }
    dropDeviceSettings();
    return result;
}
