import { keepPreviousData, queryOptions, useQuery } from '@tanstack/vue-query';
import { computed, toValue, type MaybeRefOrGetter } from 'vue';
import {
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
import type { Phase } from './types';
import { STALE } from '~/api/queryClient';

export const progressQueries = {
    settings: () =>
        queryOptions({ queryKey: progressKeys.settings, queryFn: fetchSettings, staleTime: STALE.default }),
    phases: () => queryOptions({ queryKey: progressKeys.phases, queryFn: fetchPhases, staleTime: STALE.default }),
    goals: () => queryOptions({ queryKey: progressKeys.goals, queryFn: fetchGoals, staleTime: STALE.default }),
    habitTargets: () =>
        queryOptions({ queryKey: progressKeys.habitTargets, queryFn: fetchHabitTargets, staleTime: STALE.default }),
    weekNotes: (from: string, to: string) =>
        queryOptions({ queryKey: progressKeys.weekNotesRange(from, to), queryFn: () => fetchWeekNotes(from, to) }),
    weekNote: (start: string) =>
        queryOptions({ queryKey: progressKeys.weekNote(start), queryFn: () => fetchWeekNote(start) }),
    changes: (from: string, to: string) =>
        queryOptions({ queryKey: progressKeys.changesRange(from, to), queryFn: () => fetchChanges(from, to) }),
    week: (start: string) => queryOptions({ queryKey: progressKeys.week(start), queryFn: () => fetchWeek(start) }),
};

/** The phase with no end date, if any (the list is newest first). */
export function activePhase(phases: Phase[] | undefined): Phase | null {
    return phases?.find((p) => p.ended_on == null) ?? null;
}

export function useProgressSettings() {
    return useQuery(progressQueries.settings());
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

export function useWeekNotes(from: MaybeRefOrGetter<string>, to: MaybeRefOrGetter<string>) {
    return useQuery(computed(() => progressQueries.weekNotes(toValue(from), toValue(to))));
}

export function useWeekNote(start: MaybeRefOrGetter<string>) {
    return useQuery(computed(() => progressQueries.weekNote(toValue(start))));
}

export function useProgressWeek(start: MaybeRefOrGetter<string>) {
    return useQuery(computed(() => ({ ...progressQueries.week(toValue(start)), placeholderData: keepPreviousData })));
}

export function useProgressChanges(from: MaybeRefOrGetter<string | null>, to: MaybeRefOrGetter<string | null>) {
    return useQuery(
        computed(() => {
            const f = toValue(from);
            const t = toValue(to);
            return { ...progressQueries.changes(f ?? '', t ?? ''), enabled: !!f && !!t };
        }),
    );
}
