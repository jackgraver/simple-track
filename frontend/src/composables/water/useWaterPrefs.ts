import { computed } from "vue";
import { useOwnWaterSettings, useWaterSettings } from "~/api/tracking/queries";
import type { WaterDisplayUnit } from "~/api/tracking/types";
import { DEFAULT_WATER_GOAL_OZ, DEFAULT_WATER_UNIT } from "~/api/tracking/waterSettings";

const ML_PER_OZ = 29.5735295625;

/** The goal of whoever's diet the page shows, in the signed-in user's own display unit. */
export function useWaterPrefs() {
    const settings = useWaterSettings();
    const own = useOwnWaterSettings();

    const loaded = computed(() => settings.data.value !== undefined && own.data.value !== undefined);
    const isError = computed(() => !loaded.value && (settings.isError.value || own.isError.value));
    const isPending = computed(() => !loaded.value && !isError.value);

    /** null until loaded, so the default never shows in place of a saved goal. */
    const goalOz = computed(() => (loaded.value ? (settings.data.value?.goal_oz ?? DEFAULT_WATER_GOAL_OZ) : null));
    const displayUnit = computed<WaterDisplayUnit>(() => own.data.value?.display_unit ?? DEFAULT_WATER_UNIT);

    function refetch() {
        void settings.refetch();
        void own.refetch();
    }

    function formatVolumeFromOz(oz: number): {
        value: number;
        unit: WaterDisplayUnit;
    } {
        if (displayUnit.value === "ml") {
            return {
                value: Math.round(oz * ML_PER_OZ * 10) / 10,
                unit: "ml",
            };
        }
        return { value: Math.round(oz * 10) / 10, unit: "oz" };
    }

    function ozFromDisplayAmount(
        amount: number,
        unit: WaterDisplayUnit,
    ): number {
        if (unit === "ml") return amount / ML_PER_OZ;
        return amount;
    }

    return {
        goalOz,
        displayUnit,
        isPending,
        isError,
        error: computed(() => settings.error.value ?? own.error.value),
        refetch,
        formatVolumeFromOz,
        ozFromDisplayAmount,
    };
}
