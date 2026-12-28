import { useMutation, useQueryClient } from '@tanstack/vue-query';
import {
    applyAction,
    createGoal,
    deleteGoal,
    deleteHabitTarget,
    deletePhase,
    endPhase,
    reorderGoals,
    saveHabitTargets,
    saveMacroRanges,
    saveSettings,
    saveWeekNote,
    startPhase,
    updateGoal,
    updatePhase,
} from './endpoints';
import { progressKeys } from './keys';
import type { LiftGoal, LiftGoalInput, ProgressActionInput, PhaseInput, WeekNoteInput } from './types';
import { dietKeys } from '~/api/diet/keys';
import { useOptimisticMutation } from '~/api/optimistic';
import { setDayZone } from '~/utils/today';
import type { Ymd } from '~/utils/day';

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
        onSuccess: (saved) => {
            setDayZone(saved.timezone);
            invalidate(progressKeys.settings, progressKeys.weekNotes, progressKeys.phases);
        },
    });
}

export function useSaveMacroRanges() {
    const qc = useQueryClient();
    return useMutation({
        mutationFn: saveMacroRanges,
        onSuccess: () => qc.invalidateQueries({ queryKey: progressKeys.settings }),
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
        mutationFn: (v: { id: number; ended_on?: Ymd; reason?: string }) =>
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
        mutationFn: (v: { start: Ymd; body: WeekNoteInput }) => saveWeekNote(v.start, v.body),
        onSuccess: () => {
            void qc.invalidateQueries({ queryKey: progressKeys.weekNotes });
            // The current week is cached under 'current', not its start date, so invalidate every week.
            void qc.invalidateQueries({ queryKey: progressKeys.weeks });
        },
    });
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
