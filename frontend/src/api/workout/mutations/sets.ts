import { type QueryClient, useMutationState, useQueryClient } from "@tanstack/vue-query";
import { computed } from "vue";
import { keepOwner } from "~/api/owner";
import { removeOutbox } from "~/api/outbox";
import { isClientError, ownerOf } from "~/api/queryClient";
import { useOptimisticMutation, usePendingIds } from "~/api/optimistic";
import * as endpoints from "~/api/workout/endpoints";
import type {
    DeleteSetResponse,
    LoggedExercise,
    LogSetResponse,
    UpdateSetResponse,
    WorkoutLogsPreviousResponse,
} from "~/api/workout/types";
import { type DurableHook, registerDurable } from "~/api/outboxReplay";
import { workoutKeys } from "~/api/workout/keys";
import {
    appendSet,
    type DeleteSetVars,
    dropRemovedExercise,
    type FailedSetWrites,
    findGroup,
    type LocalSetIntents,
    type LogSetVars,
    mergeLoggedExercise,
    patchSet,
    removeSetByKey,
    restoreSet,
    type SaveNotesVars,
    type SetIntentState,
    setNotes,
    setRef,
    type UpdateSetVars,
} from "~/api/workout/cache/sets";
import type { Ymd } from "~/utils/day";

/**
 * All writes to one exercise's sets on one day (create, edit, delete, notes) run one after another.
 * An edit or delete of a set that is still being created waits for the create, and the notes save
 * (a full replace on the legacy endpoint) never races a set create. Cache patches apply at once.
 */
export const setsScope = (v: { date: Ymd; exercise_id: number }) => ({ id: `sets:${v.date}:${v.exercise_id}` });

type SetMutationVars = Partial<LogSetVars & UpdateSetVars & SaveNotesVars> & { date?: Ymd };

/**
 * Set writes are idempotent, so transient failures retry twice. A 4xx (set deleted elsewhere,
 * client_id conflict, bad input) won't change on retry, and backing off would hold up every later
 * write in the exercise's scope, so it fails at once.
 */
export const retrySetWrite = (failureCount: number, error: unknown) => failureCount < 2 && !isClientError(error);

/**
 * Forget failed ('mark') creates/edits of a set once it is deleted, so `deriveSetRows` doesn't
 * rebuild the row from their variables and the outbox doesn't replay them on the next load. Done only
 * after the delete succeeds: if it fails, the row is restored and must still show "Didn't save" with
 * Retry (it was never saved).
 */
function dismissFailedSetWrites(qc: QueryClient, v: DeleteSetVars) {
    const cache = qc.getMutationCache();
    for (const m of cache.findAll({ mutationKey: workoutKeys.mutations.sets, status: 'error' })) {
        const kind = m.options.mutationKey?.[3];
        const mv = m.state.variables as SetMutationVars | undefined;
        if ((kind !== 'create' && kind !== 'update') || mv?.client_id !== v.client_id || mv.date !== v.date) continue;
        cache.remove(m);
        removeOutbox(m.options.mutationKey!, mv, ownerOf(qc));
    }
}

/**
 * What other set mutations still own on this day, so a reconcile doesn't overwrite it. `self` is
 * the reconciling call's variables (TanStack keeps the object identity), excluded from the scan.
 */
function localSetIntents(qc: QueryClient, date: Ymd, exerciseId: number, self: unknown): LocalSetIntents {
    const keepFields = new Set<string>();
    const deleting = new Set<string>();
    let keepNotes = false;
    for (const m of qc.getMutationCache().findAll({ mutationKey: workoutKeys.mutations.sets })) {
        const v = m.state.variables as SetMutationVars | undefined;
        if (!v || v === self || v.date !== date) continue;
        const kind = m.options.mutationKey?.[3];
        const pending = m.state.status === 'pending';
        const failed = m.state.status === 'error';
        if ((kind === 'create' || kind === 'update') && (pending || failed) && v.client_id) keepFields.add(v.client_id);
        if (kind === 'delete' && pending && v.client_id) deleting.add(v.client_id);
        if (kind === 'notes' && pending && v.exercise_id === exerciseId) keepNotes = true;
    }
    return { keepFields, deleting, keepNotes };
}

function reconcileExercise(
    qc: QueryClient,
    v: { date: Ymd; exercise_id: number; log_block_id?: number | null },
    exercise: LoggedExercise,
) {
    const intents = localSetIntents(qc, v.date, v.exercise_id, v);
    const block = v.log_block_id ?? exercise.log_block_id;
    qc.setQueryData<WorkoutLogsPreviousResponse>(workoutKeys.days.day(v.date), (day) =>
        day ? mergeLoggedExercise(day, v.exercise_id, exercise, intents, block) : day,
    );
}

/**
 * Log one set. Appears at once; on failure the row stays, marked, with an inline retry ('mark').
 * Idempotent by `client_id`, so automatic retries and Retry never duplicate it. The activity
 * heatmap is invalidated only when this was (or, on a replay, may have been) the day's first set.
 */
export function useLogSet() {
    const qc = useQueryClient();
    return useOptimisticMutation<LogSetVars, LogSetResponse>({
        mutationKey: workoutKeys.mutations.logSet(),
        mutationFn: (v) =>
            endpoints.logSet({
                client_id: v.client_id,
                date: v.date,
                exercise_id: v.exercise_id,
                ...(v.log_block_id != null && { log_block_id: v.log_block_id }),
                reps: v.reps,
                weight: v.weight,
                weight_setup: v.weight_setup,
                ...(v.plate_setup && { plate_setup: v.plate_setup }),
                // Omitted for a bilateral set.
                ...(v.side && { side: v.side }),
                ...(v.side && v.pair_id && { pair_id: v.pair_id }),
            }),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: WorkoutLogsPreviousResponse) => appendSet(day, v),
                revert: (day: WorkoutLogsPreviousResponse) => removeSetByKey(day, v),
            },
        ],
        reconcile: (res, v) => reconcileExercise(qc, v, res.exercise),
        // A replay (`created: false`) can be the day's first set whose first answer was lost; the
        // server reports `first_set_of_day: false` then, so refresh the heatmap to be sure.
        invalidate: (_v, res) => (res && (res.first_set_of_day || !res.created) ? [workoutKeys.activity.all] : []),
        scope: setsScope,
        onFailure: 'mark',
        retry: retrySetWrite,
        durable: true,
        queryClient: qc,
    });
}

/**
 * Edit a set (by key). Marked on failure like a create; PATCH is idempotent. A 404 means the set
 * was deleted (on another device): the edit is dropped, not kept as a failed row.
 */
export function useUpdateSet() {
    const qc = useQueryClient();
    return useOptimisticMutation<UpdateSetVars, UpdateSetResponse>({
        mutationKey: workoutKeys.mutations.updateSet(),
        mutationFn: (v) =>
            endpoints.updateSet(setRef(v.client_id), {
                reps: v.reps,
                weight: v.weight,
                weight_setup: v.weight_setup,
                // null clears it; omitted leaves it alone.
                ...(v.plate_setup !== undefined && { plate_setup: v.plate_setup }),
                // "" makes it bilateral; omitted leaves the side alone.
                ...(v.side !== undefined && { side: v.side ?? "" }),
                // "" clears it; omitted leaves it alone.
                ...(v.pair_id !== undefined && { pair_id: v.pair_id ?? "" }),
            }),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: WorkoutLogsPreviousResponse) => patchSet(day, v),
            },
        ],
        reconcile: (res, v) => reconcileExercise(qc, v, res.exercise),
        scope: setsScope,
        onFailure: 'mark',
        goneMessage: () => 'That set was deleted elsewhere, so the edit wasn’t saved',
        retry: retrySetWrite,
        durable: true,
        queryClient: qc,
    });
}

/**
 * Delete a set (by key). Removed at once; on failure it goes back where it was, with a Retry toast.
 * The server answers 200 for an already-deleted (or never-saved) set, so retries are safe, and an
 * unsaved row is deleted on the server too in case its failed create did commit. Failed writes of the
 * set are dismissed only on success, so a failed delete leaves an unsaved row marked as unsaved.
 */
export function useDeleteSet() {
    const qc = useQueryClient();
    return useOptimisticMutation<DeleteSetVars, DeleteSetResponse>({
        mutationKey: workoutKeys.mutations.deleteSet(),
        mutationFn: (v) => endpoints.deleteSet(setRef(v.client_id)),
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: WorkoutLogsPreviousResponse) => removeSetByKey(day, v),
                revert: (day: WorkoutLogsPreviousResponse, _v, snapshot: WorkoutLogsPreviousResponse) =>
                    restoreSet(day, v, snapshot),
            },
        ],
        reconcile: (res, v) => {
            dismissFailedSetWrites(qc, v);
            if (!res.exercise_removed) return;
            qc.setQueryData<WorkoutLogsPreviousResponse>(workoutKeys.days.day(v.date), (day) =>
                day ? dropRemovedExercise(day, v.exercise_id, v.log_block_id) : day,
            );
        },
        // The day may have lost its last log; only then can the heatmap change.
        invalidate: (_v, res) => (res?.exercise_removed ? [workoutKeys.activity.all] : []),
        scope: setsScope,
        errorMessage: () => 'Couldn’t delete the set',
        retry: retrySetWrite,
        durable: true,
        queryClient: qc,
    });
}

registerDurable(workoutKeys.mutations.logSet(), useLogSet as unknown as () => DurableHook);
registerDurable(workoutKeys.mutations.updateSet(), useUpdateSet as unknown as () => DurableHook);
registerDurable(workoutKeys.mutations.deleteSet(), useDeleteSet as unknown as () => DurableHook);

/**
 * Save an exercise's notes. There is no notes endpoint yet, so this uses the legacy full replace
 * (`POST /workout/exercises/log`, type "logged"), which deletes every stored set missing from the
 * payload. The payload's sets are therefore the server's own, fetched at send time, never the
 * cache's: the cache can lack a set the server has (a create whose answer was lost, a set logged
 * from another device) or hold values the server doesn't (a failed edit). It runs in the exercise's
 * scope, so every earlier set write of this tab has settled by then.
 */
export function useSaveExerciseNotes() {
    const qc = useQueryClient();
    return useOptimisticMutation<SaveNotesVars, LoggedExercise>({
        mutationKey: workoutKeys.mutations.notes(),
        mutationFn: async (v) => {
            const asOwner = keepOwner();
            const day = await endpoints.getWorkoutDay(v.date);
            const logged = findGroup(day, v.exercise_id, v.log_block_id)?.logged;
            if (!logged || !(logged.ID > 0)) throw new Error('Log a set before saving notes');
            return asOwner(() => endpoints.replaceLoggedExercise({
                ...logged,
                notes: v.notes,
                sets: logged.sets.map(({ client_id: _c, ...s }) => s),
            }));
        },
        optimistic: (v) => [
            {
                queryKey: workoutKeys.days.day(v.date),
                apply: (day: WorkoutLogsPreviousResponse) => setNotes(day, v),
                revert: (day: WorkoutLogsPreviousResponse, _v, snapshot: WorkoutLogsPreviousResponse) =>
                    setNotes(day, {
                        exercise_id: v.exercise_id,
                        log_block_id: v.log_block_id,
                        notes: findGroup(snapshot, v.exercise_id, v.log_block_id)?.logged?.notes ?? '',
                    }),
            },
        ],
        reconcile: (exercise, v) => reconcileExercise(qc, v, exercise),
        scope: setsScope,
        errorMessage: () => 'Couldn’t save notes',
        queryClient: qc,
    });
}

/**
 * Pending and failed set writes (all days), for `deriveSetRows`. Status comes from `usePendingIds`;
 * the variables of unsaved creates/edits come from `useMutationState`, so a row survives a refetch
 * that drops it from the cache.
 */
export function useSetIntents() {
    const qc = useQueryClient();
    const k = workoutKeys.mutations;
    const pendingCreate = usePendingIds(k.logSet(), 'pending', qc);
    const pendingUpdate = usePendingIds(k.updateSet(), 'pending', qc);
    const pendingDelete = usePendingIds(k.deleteSet(), 'pending', qc);
    const failedCreate = usePendingIds(k.logSet(), 'error', qc);
    const failedUpdate = usePendingIds(k.updateSet(), 'error', qc);
    const unsaved = useMutationState(
        {
            filters: {
                mutationKey: k.sets,
                predicate: (m) =>
                    (m.state.status === 'pending' || m.state.status === 'error') &&
                    (m.options.mutationKey?.[3] === 'create' || m.options.mutationKey?.[3] === 'update'),
            },
            select: (m) => ({ kind: m.options.mutationKey?.[3], vars: m.state.variables }),
        },
        qc,
    );
    return computed<SetIntentState>(() => ({
        pending: new Set([...pendingCreate.value, ...pendingUpdate.value, ...pendingDelete.value]),
        deleting: pendingDelete.value,
        failedCreate: failedCreate.value,
        failedUpdate: failedUpdate.value,
        creates: unsaved.value.filter((u) => u.kind === 'create').map((u) => u.vars as LogSetVars),
        updates: unsaved.value.filter((u) => u.kind === 'update').map((u) => u.vars as UpdateSetVars),
    }));
}

/** The latest failed create and edit of a set, so Retry can re-run the right call (see `planSetRetry`). */
export function findFailedSetWrites(qc: QueryClient, key: string): FailedSetWrites {
    const out: FailedSetWrites = {};
    for (const m of qc.getMutationCache().findAll({ mutationKey: workoutKeys.mutations.sets, status: 'error' })) {
        const v = m.state.variables as { client_id?: string } | undefined;
        if (v?.client_id !== key) continue;
        const kind = m.options.mutationKey?.[3];
        if (kind === 'create') out.create = m.state.variables as LogSetVars;
        if (kind === 'update') out.update = m.state.variables as UpdateSetVars;
    }
    return out;
}

/** A notes save for this exercise is already in flight with these notes (avoid re-sending). */
export function notesSavePending(qc: QueryClient, v: SaveNotesVars): boolean {
    return qc
        .getMutationCache()
        .findAll({ mutationKey: workoutKeys.mutations.notes(), status: 'pending' })
        .some((m) => {
            const mv = m.state.variables as SaveNotesVars | undefined;
            return mv?.date === v.date && mv.exercise_id === v.exercise_id && mv.notes === v.notes;
        });
}

