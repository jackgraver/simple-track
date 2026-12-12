import { queryOptions, useQuery } from "@tanstack/vue-query";
import { computed, type MaybeRefOrGetter, toValue } from "vue";
import * as endpoints from "~/api/workout/endpoints";
import type {
    ExerciseSearchPage,
    WorkoutActivityOpts,
    WorkoutLogsPreviousResponse,
    WorkoutTimingOpts,
} from "~/api/workout/types";
import { offsetToDate } from "~/api/workout/dates";
import { workoutKeys } from "~/api/workout/keys";
import { SEARCH_LIMIT, useServerSearch, useServerSearchPages } from "~/composables/useServerSearch";

const STALE_HOT = 1000 * 60 * 2;

const STALE_COLD = 1000 * 60 * 10;

/** The heatmap's default view; the gym week strip reads the same cache entry. */
export const ROLLING_YEAR_ACTIVITY: WorkoutActivityOpts = { mode: "rolling", weeks: 52, days: null };

/** Single source for hooks, prefetch and `ensureQueryData`. Keys are absolute dates. */
export const workoutQueries = {
    /** The offset is derived from the date when the request is sent, so it never goes stale. */
    day: (date: string) =>
        queryOptions({
            queryKey: workoutKeys.days.day(date),
            queryFn: () => endpoints.getWorkoutDay(date),
            staleTime: STALE_HOT,
        }),
    activity: (o: WorkoutActivityOpts) =>
        queryOptions({
            queryKey: workoutKeys.activity.list(o),
            queryFn: () => endpoints.getWorkoutActivity(o),
            staleTime: STALE_HOT,
        }),
    timing: (o: WorkoutTimingOpts) =>
        queryOptions({
            queryKey: workoutKeys.timing.list(o),
            queryFn: () => endpoints.getWorkoutTiming(o),
            staleTime: STALE_COLD,
        }),
    programs: () =>
        queryOptions({
            queryKey: workoutKeys.programs,
            queryFn: endpoints.getWorkoutPrograms,
            staleTime: STALE_COLD,
        }),
};

export function useWorkoutActivity(opts: MaybeRefOrGetter<WorkoutActivityOpts>) {
    return useQuery(computed(() => workoutQueries.activity(toValue(opts))));
}

export function useWorkoutTiming(opts: MaybeRefOrGetter<WorkoutTimingOpts>, enabled: MaybeRefOrGetter<boolean> = true) {
    return useQuery(computed(() => ({ ...workoutQueries.timing(toValue(opts)), enabled: toValue(enabled) })));
}

/** Offset in, date key out: the offset is converted here, at the edge. */
export function useWorkoutLogsPrevious(offset: MaybeRefOrGetter<number> = 0) {
    return useQuery(computed(() => workoutQueries.day(offsetToDate(toValue(offset)))));
}

/** Same cache entry as `useWorkoutLogsPrevious`, narrowed with `select`. */
export function useWorkoutLogToday(
    offset: MaybeRefOrGetter<number> = 0,
    enabled: MaybeRefOrGetter<boolean> = true,
) {
    return useQuery(
        computed(() => ({
            ...workoutQueries.day(offsetToDate(toValue(offset))),
            select: (r: WorkoutLogsPreviousResponse) => r.day,
            enabled: toValue(enabled),
        })),
    );
}

export function useWorkoutPlansAll() {
    return useQuery({
        queryKey: workoutKeys.plans.list(),
        queryFn: endpoints.getWorkoutPlans,
        staleTime: STALE_COLD,
    });
}

/** An exercise's logged sets over time, for its progression chart. */
export function useExerciseProgression(id: MaybeRefOrGetter<number>) {
    return useQuery({
        queryKey: computed(() => workoutKeys.exercises.progression(toValue(id))),
        queryFn: () => endpoints.getExerciseProgression(toValue(id)),
        enabled: computed(() => Number.isFinite(toValue(id))),
    });
}

export function useWorkoutPrograms() {
    return useQuery(workoutQueries.programs());
}

/**
 * Exercise picker search: the server ranks (fuzzy); an empty query lists recent/frequent exercises.
 * `exclude` ids are left out by the server. Keys sit under `workoutKeys.exercises.all`, so creating,
 * renaming or deleting an exercise refreshes every search.
 */
export function useExerciseSearch(text: MaybeRefOrGetter<string>, exclude: MaybeRefOrGetter<readonly number[]> = []) {
    const ids = computed(() => [...toValue(exclude)].sort((a, b) => a - b));
    return useServerSearch({
        key: () => workoutKeys.exercises.search(ids.value.join(',')),
        text,
        fetch: (q, signal) => endpoints.searchExercises({ q, limit: SEARCH_LIMIT, exclude: ids.value }, signal),
    });
}

/** `useExerciseSearch` that pages on (`fetchNextPage`) through everything, for scrolling pickers. */
export function useExerciseSearchPages(text: MaybeRefOrGetter<string>, exclude: MaybeRefOrGetter<readonly number[]> = []) {
    const ids = computed(() => [...toValue(exclude)].sort((a, b) => a - b));
    return useServerSearchPages({
        key: () => workoutKeys.exercises.searchPages(ids.value.join(',')),
        text,
        fetch: (q, offset, limit, signal) => endpoints.searchExercises({ q, offset, limit, exclude: ids.value }, signal),
        items: (page: ExerciseSearchPage) => page.exercises ?? [],
        total: (page) => page.total,
    });
}

// ── Per-set logging ───────────────────────────────────────────────────────────────────────────────
