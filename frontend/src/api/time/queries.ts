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
    blocks: (from: Ymd, to: Ymd) =>
        queryOptions({
            queryKey: timeKeys.blocks(from, to),
            queryFn: () => listTimeBlocks(from, to),
            staleTime: STALE.default,
        }),
};

export function useTimeCategories() {
    return useQuery(timeQueries.categories());
}

/** Both kinds, for the days `from` to `to` inclusive. */
export function useTimeBlocks(from: MaybeRefOrGetter<Ymd>, to: MaybeRefOrGetter<Ymd>) {
    return useQuery(computed(() => timeQueries.blocks(toValue(from), toValue(to))));
}
