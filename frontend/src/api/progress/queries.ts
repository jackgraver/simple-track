import { keepPreviousData, queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/vue-query';
import { computed, type MaybeRefOrGetter, toValue } from 'vue';
import {
    applyAction,
    createGoal,
    deleteGoal,
    deleteHabitTarget,
    deletePhase,
    endPhase,
    fetchChanges,
    fetchGoals,
    fetchHabitTargets,
    fetchPhases,
    fetchSettings,
    fetchWeek,
    fetchWeekNote,
    fetchWeekNotes,
    reorderGoals,
    saveHabitTargets,
    saveSettings,
    saveWeekNote,
    startPhase,
    updateGoal,
    updatePhase,
} from '~/api/progress/api';
import { progressKeys } from '~/api/progress/keys';
import type { LiftGoal, LiftGoalInput, ProgressActionInput, Phase, PhaseInput, WeekNoteInput } from '~/api/progress/types';
import { dietKeys } from '~/api/diet/keys';
import { STALE } from '~/api/queryClient';
import { useOptimisticMutation } from '~/api/optimistic';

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

/** Phases, goals, targets and settings all change what a week's summary shows. */
function useInvalidate() {
    const qc = useQueryClient();
    return (...keys: (readonly unknown[])[]) => {
        for (const queryKey of [...keys, progressKeys.weeks]) void qc.invalidateQueries({ queryKey });
    };
}

export function useSaveProgressSettings() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: saveSettings,
        // Week boundaries and "today" move with the settings, so every week summary and note is stale.
        onSuccess: () => invalidate(progressKeys.settings, progressKeys.weekNotes, progressKeys.phases),
    });
}

export function useStartPhase() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (body: PhaseInput) => startPhase(body),
        onSuccess: () => invalidate(progressKeys.phases),
    });
}

export function useUpdatePhase() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (v: { id: number; body: PhaseInput }) => updatePhase(v.id, v.body),
        onSuccess: () => invalidate(progressKeys.phases),
    });
}

export function useEndPhase() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (v: { id: number; ended_on?: string; reason?: string }) =>
            endPhase(v.id, { ended_on: v.ended_on, reason: v.reason }),
        onSuccess: () => invalidate(progressKeys.phases),
    });
}

export function useDeletePhase() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (id: number) => deletePhase(id),
        onSuccess: () => invalidate(progressKeys.phases),
    });
}

export function useCreateGoal() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (body: LiftGoalInput) => createGoal(body),
        onSuccess: () => invalidate(progressKeys.goals),
    });
}

export function useUpdateGoal() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (v: { id: number; body: LiftGoalInput }) => updateGoal(v.id, v.body),
        onSuccess: () => invalidate(progressKeys.goals),
    });
}

export function useReorderGoals() {
    return useOptimisticMutation<{ ids: number[] }, void>({
        mutationKey: ['progress', 'mutation', 'reorder-goals'] as const,
        mutationFn: ({ ids }) => reorderGoals(ids),
        scope: () => ({ id: 'progress:goal-order' }),
        optimistic: () => [
            {
                queryKey: progressKeys.goals,
                apply: (old: LiftGoal[], v) => {
                    const at = new Map(v.ids.map((id, i) => [id, i]));
                    return old.map((g) => ({ ...g, position: at.get(g.ID) ?? g.position }));
                },
            },
        ],
        invalidate: () => [progressKeys.goals, progressKeys.weeks],
        errorMessage: () => "Couldn't reorder the goals",
    });
}

export function useDeleteGoal() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (id: number) => deleteGoal(id),
        onSuccess: () => invalidate(progressKeys.goals),
    });
}

export function useSaveHabitTargets() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: saveHabitTargets,
        onSuccess: () => invalidate(progressKeys.habitTargets),
    });
}

export function useDeleteHabitTarget() {
    const invalidate = useInvalidate();
    return useMutation({
        mutationFn: (id: number) => deleteHabitTarget(id),
        onSuccess: () => invalidate(progressKeys.habitTargets),
    });
}

export function useSaveWeekNote() {
    const qc = useQueryClient();
    return useMutation({
        mutationFn: (v: { start: string; body: WeekNoteInput }) => saveWeekNote(v.start, v.body),
        onSuccess: () => {
            void qc.invalidateQueries({ queryKey: progressKeys.weekNotes });
            // The current week is cached under 'current', not its start date, so invalidate every week.
            void qc.invalidateQueries({ queryKey: progressKeys.weeks });
        },
    });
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

/** An action edits targets, phases or the diet plan, so all of those and every week summary are stale. */
export function useApplyProgressAction() {
    const qc = useQueryClient();
    return useMutation({
        mutationFn: (body: ProgressActionInput) => applyAction(body),
        onSuccess: () => {
            for (const queryKey of [
                progressKeys.weeks,
                progressKeys.changes,
                progressKeys.phases,
                progressKeys.habitTargets,
                dietKeys.plans.all,
                dietKeys.days.all,
            ])
                void qc.invalidateQueries({ queryKey });
        },
    });
}
