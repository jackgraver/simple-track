import { type QueryFunctionContext, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue, watch } from "vue";

import { STALE } from "~/api/queryClient";
import { addFetched, addSpan, hasSpan, missingSpans, type Span, type WeightHistory } from "~/api/tracking/cache/weight";
import { fetchWeightLogs } from "~/api/tracking/endpoints";
import { trackingKeys } from "~/api/tracking/keys";
import type { Ymd } from "~/utils/day";

/** Fetches what `want` still misses, or everything loaded so far once that is stale. */
async function loadHistory({ client, queryKey }: QueryFunctionContext, want: Span): Promise<WeightHistory> {
    const query = client.getQueryCache().find<WeightHistory>({ queryKey, exact: true });
    const loaded = query?.state.data?.spans ?? [];
    const spans = query?.isStaleByTime(STALE.default) ? addSpan(loaded, want) : missingSpans(loaded, want);
    const fetched = await Promise.all(spans.map(async (span) => ({ span, page: await fetchWeightLogs(span) })));
    return addFetched(client.getQueryData<WeightHistory>(queryKey), fetched);
}

/**
 * The weight logs of the days in `want`. All ranges share one cache entry that remembers which days
 * it holds, so a range that is already loaded sends no request and a wider one only asks for the rest.
 */
export function useWeightHistory(want: MaybeRefOrGetter<Span>) {
    const query = useQuery({
        queryKey: trackingKeys.weight,
        queryFn: (ctx) => loadHistory(ctx, toValue(want)),
        staleTime: STALE.default,
    });
    const loaded = computed(() => hasSpan(query.data.value, toValue(want)));
    const wantKey = computed(() => `${toValue(want).from} ${toValue(want).to}`);
    // Also runs when a request ends: the range may have changed while it was on its way.
    watch(
        [wantKey, query.fetchStatus],
        ([key, status], [oldKey]) => {
            if (status !== "idle" || !query.data.value || loaded.value) return;
            if (query.isError.value && key === oldKey) return; // the page offers Retry
            void query.refetch();
        },
        { immediate: true },
    );
    return {
        logs: computed(() => {
            const { from, to } = toValue(want);
            return (query.data.value?.logs ?? []).filter((l) => l.date >= from && l.date <= to);
        }),
        /** The newest log of all, in the range or not. */
        latest: computed(() => query.data.value?.latest ?? null),
        /** Every day of the range is known. */
        loaded,
        isError: computed(() => query.isError.value && !loaded.value),
        /** Whether `day` is known: it has a log in the cache, or none at all. */
        hasDay: (day: Ymd) => hasSpan(query.data.value, { from: day, to: day }),
        logOn: (day: Ymd) => query.data.value?.logs.find((l) => l.date === day),
        error: query.error,
        refetch: query.refetch,
    };
}
