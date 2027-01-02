import { type QueryFunctionContext, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue, watch } from "vue";

import { STALE } from "~/api/queryClient";
import { addFetched, addSpan, hasSpan, missingSpans, type Span, type WeightHistory } from "~/api/tracking/cache/weight";
import { fetchWeightLogs } from "~/api/tracking/endpoints";
import { trackingKeys } from "~/api/tracking/keys";
import type { Ymd } from "~/utils/day";

/** Fetches what `want` still misses, or everything loaded so far once that is stale. */
async function loadHistory({ client, queryKey }: QueryFunctionContext, want: Span[]): Promise<WeightHistory> {
    const query = client.getQueryCache().find<WeightHistory>({ queryKey, exact: true });
    const loaded = query?.state.data?.spans ?? [];
    const spans = query?.isStaleByTime(STALE.default) ? want.reduce(addSpan, loaded) : want.flatMap((w) => missingSpans(loaded, w));
    const fetched = await Promise.all(spans.map(async (span) => ({ span, page: await fetchWeightLogs(span) })));
    return addFetched(client.getQueryData<WeightHistory>(queryKey), fetched);
}

/**
 * The weight logs of the days in `want`. All ranges share one cache entry that remembers which days
 * it holds, so a range that is already loaded sends no request and a wider one only asks for the rest.
 * `day` is one more day to load, which may be outside the range.
 */
export function useWeightHistory(want: MaybeRefOrGetter<Span>, day?: MaybeRefOrGetter<Ymd>) {
    /** Joined, so no day is asked for twice. */
    const needed = computed(() => {
        const d = toValue(day);
        return addSpan(d ? [{ from: d, to: d }] : [], toValue(want));
    });
    const query = useQuery({
        queryKey: trackingKeys.weight,
        queryFn: (ctx) => loadHistory(ctx, needed.value),
        staleTime: STALE.default,
    });
    const loaded = computed(() => hasSpan(query.data.value, toValue(want)));
    const allLoaded = computed(() => needed.value.every((span) => hasSpan(query.data.value, span)));
    const neededKey = computed(() => needed.value.map((s) => `${s.from} ${s.to}`).join());
    // Also runs when a request ends: the range may have changed while it was on its way.
    watch(
        [neededKey, query.fetchStatus],
        ([key, status], [oldKey]) => {
            if (status !== "idle" || !query.data.value || allLoaded.value) return;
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
        /** The day of the oldest log of all, in the range or not. */
        first: computed(() => query.data.value?.first ?? null),
        /** The newest log of all, in the range or not. */
        latest: computed(() => query.data.value?.latest ?? null),
        /** Every day of the range is known. */
        loaded,
        isError: computed(() => query.isError.value && !allLoaded.value),
        /** Whether `day` is known: it has a log in the cache, or none at all. */
        hasDay: (day: Ymd) => hasSpan(query.data.value, { from: day, to: day }),
        logOn: (day: Ymd) => query.data.value?.logs.find((l) => l.date === day),
        error: query.error,
        refetch: query.refetch,
    };
}
