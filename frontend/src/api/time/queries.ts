import { queryOptions, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import { STALE } from "~/api/queryClient";
import type { Ymd } from "~/utils/day";
import { listTimeBlocks, listTimeCategories } from "./endpoints";
import { timeKeys } from "./keys";

export const timeQueries = {
    categories: () =>
        queryOptions({
            queryKey: timeKeys.categories,
            queryFn: listTimeCategories,
            staleTime: STALE.catalog,
        }),
    day: (day: Ymd) =>
        queryOptions({
            queryKey: timeKeys.blocks(day, day),
            queryFn: () => listTimeBlocks(day, day),
            staleTime: STALE.default,
        }),
};

export function useTimeCategories() {
    return useQuery(timeQueries.categories());
}

export function useTimeDay(day: MaybeRefOrGetter<Ymd>) {
    return useQuery(computed(() => timeQueries.day(toValue(day))));
}
