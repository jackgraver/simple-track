import { watch } from "vue";
import { queryClient } from "~/api/queryClient";
import { trackingQueries } from "~/api/tracking/queries";
import { hasDeviceWaterSettings } from "~/api/tracking/waterSettings";
import { hasFeature } from "~/composables/auth/features";
import { currentUserId } from "~/utils/userStorage";

/**
 * Mount once at the app root. Uploads a goal this device saved before the server stored it, without
 * waiting for a visit to diet: signing out first would clear it.
 */
export function useUploadDeviceWaterSettings(): void {
    watch(
        () => (hasFeature("diet") ? currentUserId.value : null),
        (user) => {
            if (user !== null && hasDeviceWaterSettings()) void queryClient.prefetchQuery(trackingQueries.waterSettings());
        },
        { immediate: true },
    );
}
