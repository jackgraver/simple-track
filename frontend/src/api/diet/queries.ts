import { queryOptions, useQueries, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import { getAllPlans, getDietLogsToday, getMealById, getMonthPlannedSummary, getSavedMealById, getSavedMeals } from "./endpoints";
import { dietKeys } from "./keys";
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
    day: (offset: number) => {
        const date = ymdForDayOffset(offset);
        return queryOptions({
            queryKey: dietKeys.days.day(date),
            queryFn: () => getDietLogsToday(apiOffset(date)),
            staleTime: DAY_STALE_MS,
        });
    },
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

/** The `n` days before today (offset 1..n), sharing cache entries with `useDietLogsToday`. */
export function useRecentDietDays(n: number) {
    return useQueries({
        queries: Array.from({ length: n }, (_, i) => dietQueries.day(i + 1)),
    });
}

/** Several days by offset (e.g. a week), sharing cache entries with `useDietLogsToday`. */
export function useDietDays(offsets: MaybeRefOrGetter<number[]>) {
    return useQueries({
        queries: computed(() => toValue(offsets).map((o) => dietQueries.day(o))),
    });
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
export function useMonthPlannedSummaries(monthOffsets: MaybeRefOrGetter<number[]>) {
    return useQueries({
        queries: computed(() => toValue(monthOffsets).map((m) => dietQueries.monthPlannedSummary(m))),
    });
}
