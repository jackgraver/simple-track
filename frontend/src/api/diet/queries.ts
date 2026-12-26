import { queryOptions, useQueries, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, onScopeDispose, toValue, watch } from "vue";
import { type DietDaysEntry, getAllPlans, getDietDays, getDietLogsToday, getFoodTags, getMealById, getMonthPlannedSummary, getSavedMealById, getSavedMeals, searchMyFoods } from "./endpoints";
import { dietKeys } from "./keys";
import type { DietLogsTodayResponse, Food, MyFoodsPage } from "./types";
import { useServerSearchPages } from "~/composables/useServerSearch";
import { siblingCount } from "~/api/optimistic";
import { dateToOffset } from "~/api/workout/dates";
import { ymdForDayOffset } from "~/utils/dateUtil";

const DAY_STALE_MS = 1000 * 60 * 2;
const DETAIL_STALE_MS = 1000 * 60 * 5;

/** The API's day offset for an absolute date, computed when the request is sent (not when it was queued). */
export const apiOffset = (date: string) => dateToOffset(date);

/**
 * Query options for one day. The cache key is the absolute date the offset resolves to now, and the
 * request derives its offset from that date when it runs, so a refetch after midnight (page left open,
 * PWA resumed) still fetches the day under that key rather than the new "today".
 */
export const dietQueries = {
    day: (offset: number) => dietQueries.dayByDate(ymdForDayOffset(offset)),
    dayByDate: (date: string) =>
        queryOptions({
            queryKey: dietKeys.days.day(date),
            queryFn: () => getDietLogsToday(apiOffset(date)),
            staleTime: DAY_STALE_MS,
        }),
    /** Planned meals (unlogged, and all) per day of a month; `monthOffset` 0 = this month, 1 = next. */
    monthPlannedSummary: (monthOffset: number) =>
        queryOptions({
            queryKey: dietKeys.days.monthPlannedSummary(monthOffset),
            queryFn: () => getMonthPlannedSummary(monthOffset),
            staleTime: DAY_STALE_MS,
        }),
    plans: () => queryOptions({ queryKey: dietKeys.plans.all, queryFn: getAllPlans }),
    savedMeals: () =>
        queryOptions({ queryKey: dietKeys.savedMeals.list(), queryFn: getSavedMeals }),
    savedMeal: (id: number) =>
        queryOptions({
            queryKey: dietKeys.savedMeals.detail(id),
            queryFn: () => getSavedMealById(id),
            staleTime: DETAIL_STALE_MS,
        }),
    meal: (id: number) =>
        queryOptions({
            queryKey: dietKeys.meals.detail(id),
            queryFn: () => getMealById(id),
            staleTime: DETAIL_STALE_MS,
        }),
};

export function useDietLogsToday(offset: MaybeRefOrGetter<number>) {
    return useQuery(computed(() => dietQueries.day(toValue(offset))));
}

/**
 * Several days by offset (e.g. a week) in one request. The response is copied into each day's own
 * entry (`dietQueries.day`), which is what the page reads, so optimistic day patches show here and
 * single-day pages get cache hits. A day that a mutation is writing, or that changed after the
 * request was sent, keeps its entry.
 */
export function useDietDays(offsets: MaybeRefOrGetter<number[]>) {
    const qc = useQueryClient();
    const dates = computed(() => toValue(offsets).map(ymdForDayOffset));

    const range = useQuery(
        computed(() => {
            const ds = dates.value;
            return queryOptions({
                queryKey: dietKeys.days.range(ds),
                queryFn: async () => {
                    const sentAt = Date.now();
                    const days = await getDietDays(ds.map(apiOffset));
                    ds.forEach((date, i) => {
                        const key = dietKeys.days.day(date);
                        const updatedAt = qc.getQueryState(key)?.dataUpdatedAt ?? 0;
                        if (updatedAt <= sentAt && siblingCount(qc, key) === 0) qc.setQueryData(key, toDay(days[i]!));
                    });
                    return days;
                },
                staleTime: DAY_STALE_MS,
            });
        }),
    );

    // Read-only observers: they keep the day entries alive and reactive without fetching one by one.
    const dayQueries = useQueries({
        queries: computed(() => dates.value.map((date) => ({ ...dietQueries.dayByDate(date), enabled: false }))),
    });

    // The range response outlives a day entry that was garbage-collected: put it back.
    watch(
        () => range.data.value,
        (days) => {
            if (!days || days.length !== dates.value.length) return;
            dates.value.forEach((date, i) => {
                const key = dietKeys.days.day(date);
                if (qc.getQueryData(key) === undefined)
                    qc.setQueryData(key, toDay(days[i]!), { updatedAt: range.dataUpdatedAt.value });
            });
        },
        { immediate: true },
    );

    // Day entries aren't fetched on their own here, so invalidating one refetches the range, unless the
    // same call invalidated the range too (a `dietKeys.days.all` prefix): it refetches the range itself.
    const unsubscribe = qc.getQueryCache().subscribe((event) => {
        if (event.type !== "updated" || event.action.type !== "invalidate") return;
        const key = event.query.queryKey;
        if (key[2] !== "day" || !dates.value.includes(key[3] as string)) return;
        queueMicrotask(() => {
            const rangeState = qc.getQueryState(dietKeys.days.range(dates.value));
            if (!event.query.state.isInvalidated || rangeState?.isInvalidated) return;
            void range.refetch({ cancelRefetch: false });
        });
    });
    onScopeDispose(unsubscribe);

    const days = computed(() => dayQueries.value.map((q) => q.data));
    const missing = computed(() => days.value.some((d) => d === undefined));
    return {
        days,
        isPending: computed(() => missing.value && range.isPending.value),
        error: computed(() => range.error.value),
        refetch: () => range.refetch(),
    };
}

function toDay({ offset: _, ...day }: DietDaysEntry): DietLogsTodayResponse {
    return day;
}

export function usePlans() {
    return useQuery(dietQueries.plans());
}

/** The saved-meal list, shared (same query key) by the day editor and the range planner. */
export function useSavedMeals() {
    const query = useQuery(dietQueries.savedMeals());
    const savedMeals = computed(() => query.data.value ?? []);
    return { ...query, savedMeals };
}

function idOrNull(id: MaybeRefOrGetter<number | null>): number | null {
    const v = toValue(id);
    return v ? v : null;
}

export function useMeal(id: MaybeRefOrGetter<number | null>) {
    return useQuery(
        computed(() => {
            const mealId = idOrNull(id);
            return { ...dietQueries.meal(mealId ?? 0), enabled: mealId !== null };
        }),
    );
}

export function useSavedMeal(id: MaybeRefOrGetter<number | null>) {
    return useQuery(
        computed(() => {
            const savedMealId = idOrNull(id);
            return { ...dietQueries.savedMeal(savedMealId ?? 0), enabled: savedMealId !== null };
        }),
    );
}


/** Month planned summaries for several months (e.g. the span a copy would cover). */
export function useMonthPlannedSummaries(monthOffsets: MaybeRefOrGetter<number[]>, enabled: MaybeRefOrGetter<boolean> = true) {
    return useQueries({
        queries: computed(() =>
            toValue(monthOffsets).map((m) => ({ ...dietQueries.monthPlannedSummary(m), enabled: toValue(enabled) })),
        ),
    });
}

export function useFoodTags() {
    return useQuery({ queryKey: dietKeys.foodTags, queryFn: getFoodTags, staleTime: DETAIL_STALE_MS });
}

/** "My foods": the foods the caller may edit, ranked for `text` or by name, paged on scroll. */
export function useMyFoods(text: MaybeRefOrGetter<string>) {
    return useServerSearchPages({
        key: dietKeys.foods.mine,
        text,
        fetch: (q, offset, limit, signal) => searchMyFoods({ q, offset, limit }, signal),
        items: (page: MyFoodsPage): Food[] => page.foods ?? [],
        total: (page) => page.total,
    });
}
