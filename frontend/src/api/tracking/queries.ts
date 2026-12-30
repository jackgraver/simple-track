import { queryOptions, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import {
    fetchDrinkSizePresets,
    fetchGroceryItems,
    fetchGrocerySuggestions,
    fetchProfile,
    fetchStepLogs,
    fetchWaterLogs,
    fetchWeightLogs,
} from "~/api/tracking/endpoints";
import { queryClient } from "~/api/queryClient";
import { loadWaterSettings } from "~/api/tracking/waterSettings";
import { useServerSearch } from "~/composables/useServerSearch";
import type { BodyWeightLog } from "~/api/tracking/types";
import { trackingKeys } from "~/api/tracking/keys";
import type { Ymd } from "~/utils/day";

export function latestWeightLbs(logs: BodyWeightLog[] | undefined): number | null {
    const first = logs?.[0];
    return first != null && first.weight_lbs > 0 ? first.weight_lbs : null;
}

export function useProfile() {
    return useQuery({
        queryKey: trackingKeys.profile,
        queryFn: fetchProfile,
    });
}

export function useWeightLogs() {
    return useQuery({
        queryKey: trackingKeys.weight,
        queryFn: () => fetchWeightLogs(),
    });
}

export function useStepLogs() {
    return useQuery({
        queryKey: trackingKeys.steps,
        queryFn: () => fetchStepLogs(),
    });
}

/** Single source for hooks and route prefetch. */
export const trackingQueries = {
    groceryItems: () =>
        queryOptions({
            queryKey: trackingKeys.groceryItems,
            queryFn: fetchGroceryItems,
            // Other members of a shared list change it too, so coming back to the app always shows theirs.
            refetchOnWindowFocus: "always",
        }),
    waterSettings: () => queryOptions({ queryKey: trackingKeys.waterSettings, queryFn: loadWaterSettings }),
};

export function useGroceryItems() {
    return useQuery(trackingQueries.groceryItems());
}

/**
 * Saved names for the add box's ghost text, ranked by the server (prefix matches first). Not
 * debounced, so the ghost keeps up with typing; stale requests are aborted and the last suggestions
 * stay while the next load (the ghost only uses ones the typed text starts).
 */
export function useGrocerySuggestions(query: MaybeRefOrGetter<string>) {
    return useServerSearch({
        key: trackingKeys.grocerySuggestionsAll,
        text: query,
        minLength: 1,
        staleTime: 5 * 60_000,
        debounceMs: 0,
        fetch: (q, signal) => fetchGrocerySuggestions(q, signal),
    });
}

export function useWaterLogs(date: MaybeRefOrGetter<Ymd>) {
    return useQuery({
        queryKey: computed(() => trackingKeys.water(toValue(date))),
        queryFn: () => fetchWaterLogs(toValue(date)),
    });
}

export function useDrinkSizePresets() {
    return useQuery({
        queryKey: trackingKeys.waterPresets,
        queryFn: () => fetchDrinkSizePresets(),
    });
}

/** The page's owner's: their goal, when a shared diet is shown. */
export function useWaterSettings() {
    return useQuery(trackingQueries.waterSettings());
}

/** Always the signed-in user's, whoever's diet the page shows. */
export function useOwnWaterSettings() {
    return useQuery(trackingQueries.waterSettings(), queryClient);
}
