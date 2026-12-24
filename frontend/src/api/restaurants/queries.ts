import { queryOptions, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import { STALE } from "~/api/queryClient";
import { getRestaurant, listRestaurants, lookupSite } from "./endpoints";
import { restaurantKeys } from "./keys";
import type { Restaurant, RestaurantDetail } from "./types";

export const restaurantQueries = {
    list: () =>
        queryOptions({
            queryKey: restaurantKeys.list,
            queryFn: listRestaurants,
            staleTime: STALE.default,
        }),
    detail: (id: number) =>
        queryOptions({
            queryKey: restaurantKeys.detail(id),
            queryFn: () => getRestaurant(id),
            staleTime: STALE.default,
        }),
};

/** What the website at `url` offers; "" doesn't ask. */
export function useSiteLookup(url: MaybeRefOrGetter<string>) {
    return useQuery({
        queryKey: computed(() => restaurantKeys.site(toValue(url))),
        queryFn: ({ signal }) => lookupSite(toValue(url), signal),
        enabled: () => toValue(url) !== "",
        staleTime: 10 * 60_000,
        retry: false,
    });
}

export function useRestaurants() {
    return useQuery(restaurantQueries.list());
}

/** Detail seeded from the list (header shows at once while the dishes load). */
export function useRestaurant(id: MaybeRefOrGetter<number>) {
    const qc = useQueryClient();
    return useQuery({
        queryKey: computed(() => restaurantKeys.detail(toValue(id))),
        queryFn: () => getRestaurant(toValue(id)),
        staleTime: STALE.default,
        placeholderData: (): RestaurantDetail | undefined => {
            const row = qc.getQueryData<Restaurant[]>(restaurantKeys.list)?.find((r) => r.ID === toValue(id));
            return row ? { ...row, dishes: [] } : undefined;
        },
    });
}
