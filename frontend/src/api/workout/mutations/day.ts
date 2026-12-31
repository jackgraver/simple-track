import { useMutationState, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";
import { useOptimisticMutation, useServerMutation } from "~/api/optimistic";
import * as endpoints from "~/api/workout/endpoints";
import type { LoggedExercise, WorkoutLogsPreviousResponse } from "~/api/workout/types";
import { workoutKeys } from "~/api/workout/keys";
import { getApiErrorMessage, httpStatus } from "~/api/httpError";
import {
    addExerciseGroup,
    type AddExerciseVars,
    applyAddedExercise,
    removeExerciseGroup,
    type RemoveExerciseVars,
    restoreExerciseGroup,
} from "~/api/workout/cache/day";
import { findGroup } from "~/api/workout/cache/sets";
import { setsScope } from "./sets";
import type { Ymd } from "~/utils/day";

type Day = WorkoutLogsPreviousResponse;

/** Heatmap membership can change with any of these writes; it is a different key from the day. */
const activityKeys = () => [workoutKeys.activity.all];

/**
 * Add an exercise to the day. The group appears at once (needs `exercise` for its name; without it the
 * day is refetched on settle). Shares the exercise's set scope so a first set can't overtake it. The
 * response's saved row replaces the temporary one; `previous`/`max` are server-computed, so the day is
 * refetched once after settle (the single GET this slice keeps).
 */
export function useAddExerciseToWorkout() {
    const qc = useQueryClient();
    return useOptimisticMutation<AddExerciseVars, LoggedExercise>({
        mutationKey: workoutKeys.mutations.addExercise(),
        mutationFn: (v) => endpoints.addExerciseToDay(v.date, v.exerciseId),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day, vars: AddExerciseVars) => addExerciseGroup(day, vars),
                revert: (day: Day, vars: AddExerciseVars, snapshot: Day) => removeAddedGroup(day, snapshot, vars),
            },
        ],
        reconcile: (logged, v, client, { siblingsPending }) => {
            const dayKey = workoutKeys.days.day(v.date);
            const keepSets = siblingsPending(dayKey) > 0;
            client.setQueryData<Day>(dayKey, (day) => (day ? applyAddedExercise(day, v.exerciseId, logged, keepSets) : day));
        },
        invalidate: (v) => [workoutKeys.days.day(v.date), ...activityKeys()],
        scope: (v) => setsScope({ date: v.date, exercise_id: v.exerciseId }),
        errorMessage: () => 'Couldn’t add the exercise',
        queryClient: qc,
    });
}

/** Undo an add when siblings changed the day: drop the group again unless it was already there. */
function removeAddedGroup(day: Day, snapshot: Day, v: AddExerciseVars): Day {
    return findGroup(snapshot, v.exerciseId)?.logged ? day : removeExerciseGroup(day, v.exerciseId);
}

/**
 * Remove an exercise's log from the day. It disappears at once; a 404 (nothing was logged) counts as
 * success, as before. Rollback restores the row; the day is refetched on settle.
 */
export function useRemoveExerciseFromWorkout() {
    const qc = useQueryClient();
    return useOptimisticMutation<RemoveExerciseVars, { success?: boolean }>({
        mutationKey: workoutKeys.mutations.removeExercise(),
        mutationFn: async (v) => {
            try {
                return await endpoints.removeExerciseFromDay(v.date, v.exerciseId);
            } catch (err) {
                if (httpStatus(err) === 404) return { success: true };
                throw err;
            }
        },
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: Day, vars: RemoveExerciseVars) => removeExerciseGroup(day, vars.exerciseId),
                revert: (day: Day, vars: RemoveExerciseVars, snapshot: Day) => restoreExerciseGroup(day, snapshot, vars.exerciseId),
            },
        ],
        // Removing a planned exercise's log makes the server rebuild it (previous/max), so refetch the day.
        invalidate: (v) => [workoutKeys.days.day(v.date), ...activityKeys()],
        scope: (v) => setsScope({ date: v.date, exercise_id: v.exerciseId }),
        errorMessage: () => 'Couldn’t remove the exercise',
        retry: 1,
        queryClient: qc,
    });
}

/** `title` and `preview` are only for showing the pick before the server answers. */
export type SwitchPlanVars = { date: Ymd; planIds: number[]; title?: string; preview?: Day };

/**
 * Set the day's routines (none: a rest day). Waits for the server (it rebuilds the planned exercises) and writes the full
 * day it returns into the cache, so no follow-up GET. A day GET already in flight is cancelled first so
 * it can't land the old plan on top. If another write to the day is still pending the response would
 * erase its optimistic rows, so the day is refetched once the last of those writes settles instead.
 */
export function useSwitchWorkoutPlan() {
    const qc = useQueryClient();
    return useServerMutation<SwitchPlanVars, Day>({
        mutationKey: workoutKeys.mutations.switchPlan(),
        mutationFn: async ({ date, planIds }) => {
            const res = await endpoints.switchWorkoutPlan(date, planIds);
            // The response is newer than any GET still in flight for the day.
            await qc.cancelQueries({ queryKey: workoutKeys.days.day(date), exact: true });
            return res;
        },
        reconcile: (res, v, client, { siblingsPending, deferInvalidate }) => {
            const dayKey = workoutKeys.days.day(v.date);
            if (siblingsPending(dayKey) > 0) {
                deferInvalidate(dayKey);
                return;
            }
            client.setQueryData<Day>(dayKey, res);
        },
        invalidate: () => activityKeys(),
        errorMessage: (err) => getApiErrorMessage(err, 'Couldn’t switch the plan'),
        queryClient: qc,
    });
}

/** The unanswered plan switch for `date`. Read from the mutation cache, so it survives leaving the page and coming back. */
export function usePendingPlanSwitch(date: MaybeRefOrGetter<Ymd>) {
    const pending = useMutationState({
        filters: { mutationKey: workoutKeys.mutations.switchPlan(), exact: true, status: "pending" },
        select: (m) => m.state.variables as SwitchPlanVars,
    });
    return computed(() => pending.value.find((v) => v.date === toValue(date)) ?? null);
}
