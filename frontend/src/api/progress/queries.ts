import { keepPreviousData, queryOptions, skipToken, useQuery } from '@tanstack/vue-query';
import { computed, toValue, type MaybeRefOrGetter } from 'vue';
import {
    fetchCaloriePreview,
    fetchChanges,
    fetchGoals,
    fetchHabitTargets,
    fetchPhases,
    fetchSettings,
    fetchWeek,
    fetchWeekNote,
    fetchWeekNotes,
} from './endpoints';
import { progressKeys } from './keys';
import type { Phase, ProgressWeek } from './types';
import { STALE } from '~/api/queryClient';
import type { Ymd } from '~/utils/day';

export const progressQueries = {
    settings: () =>
        queryOptions({ queryKey: progressKeys.settings, queryFn: fetchSettings, staleTime: STALE.default }),
    phases: () => queryOptions({ queryKey: progressKeys.phases, queryFn: fetchPhases, staleTime: STALE.default }),
    goals: () => queryOptions({ queryKey: progressKeys.goals, queryFn: fetchGoals, staleTime: STALE.default }),
    habitTargets: () =>
        queryOptions({ queryKey: progressKeys.habitTargets, queryFn: fetchHabitTargets, staleTime: STALE.default }),
    weekNotes: (from: Ymd, to: Ymd) =>
        queryOptions({ queryKey: progressKeys.weekNotesRange(from, to), queryFn: () => fetchWeekNotes(from, to) }),
    weekNote: (start: Ymd) =>
        queryOptions({ queryKey: progressKeys.weekNote(start), queryFn: () => fetchWeekNote(start) }),
    changes: (from: Ymd | null, to: Ymd | null) =>
        queryOptions({ queryKey: progressKeys.changesRange(from, to), queryFn: from && to ? () => fetchChanges(from, to) : skipToken }),
    /** The targets can change between two openings of the dialog, so nothing is reused. */
    caloriePreview: (deltaKcal: number) =>
        queryOptions({
            queryKey: progressKeys.caloriePreview(deltaKcal),
            queryFn: () => fetchCaloriePreview(deltaKcal),
            staleTime: 0,
            gcTime: 0,
        }),
    week: (start: Ymd | 'current') => queryOptions({ queryKey: progressKeys.week(start), queryFn: () => fetchWeek(start) }),
};

/** The phase with no end date, if any (the list is newest first). */
export function activePhase(phases: Phase[] | undefined): Phase | null {
    return phases?.find((p) => p.ended_on == null) ?? null;
}

export function useProgressSettings() {
    return useQuery(progressQueries.settings());
}

/** What a calorie action would do now, worked out by the server; off while `deltaKcal` is null. */
export function useCaloriePreview(deltaKcal: MaybeRefOrGetter<number | null>) {
    return useQuery(
        computed(() => {
            const delta = toValue(deltaKcal);
            return { ...progressQueries.caloriePreview(delta ?? 0), enabled: delta != null };
        }),
    );
}

export function usePhases() {
    return useQuery(progressQueries.phases());
}

export function useLiftGoals() {
    return useQuery(progressQueries.goals());
}

export function useHabitTargets() {
    return useQuery(progressQueries.habitTargets());
}

export function useWeekNotes(from: MaybeRefOrGetter<Ymd>, to: MaybeRefOrGetter<Ymd>) {
    return useQuery(computed(() => progressQueries.weekNotes(toValue(from), toValue(to))));
}

export function useWeekNote(start: MaybeRefOrGetter<Ymd>) {
    return useQuery(computed(() => progressQueries.weekNote(toValue(start))));
}

export function useProgressWeek(start: MaybeRefOrGetter<Ymd | 'current'>) {
    return useQuery(computed(() => ({ ...progressQueries.week(toValue(start)), placeholderData: keepPreviousData })));
}

export function useProgressChanges(from: MaybeRefOrGetter<Ymd | null>, to: MaybeRefOrGetter<Ymd | null>) {
    return useQuery(computed(() => progressQueries.changes(toValue(from), toValue(to))));
}

/** This week's goal-lift summary for one exercise (null when it isn't a goal lift). */
export function useCurrentLiftSummary(exerciseId: MaybeRefOrGetter<number>, enabled: MaybeRefOrGetter<boolean>) {
    return useQuery(
        computed(() => ({
            ...progressQueries.week('current'),
            enabled: toValue(enabled),
            select: (w: ProgressWeek) => ({
                weekStart: w.start,
                lift: w.summary.lifts?.find((l) => l.exercise_id === toValue(exerciseId)) ?? null,
            }),
        })),
    );
}
