import { type QueryClient, useMutation, useQueryClient } from "@tanstack/vue-query";
import {
    completeGroceryItem,
    createDrinkSizePreset,
    createGroceryItem,
    createGroceryItems,
    deleteDrinkSizePreset,
    deleteGroceryItem,
    deleteWater,
    deleteWeight,
    importWeightCsv,
    moveGroceryItemToBottom,
    parseGroceryList,
    saveProfile,
    saveSteps,
    saveWater,
    saveWaterSettings,
    saveWeight,
    updateDrinkSizePreset,
} from "~/api/tracking/endpoints";
import { getApiErrorMessage, httpStatus } from "~/api/httpError";
import { useOptimisticMutation } from "~/api/optimistic";
import { addRow, removeRow, replaceRow, restoreRow } from "~/api/listCache";
import {
    type AddGroceryItemVars,
    type GroceryItemRef,
    groceryPathRef,
    moveGroceryItemToBottomInList,
    optimisticGroceryItem,
    revertMoveToBottom,
} from "~/api/tracking/cache/grocery";
import { progressKeys } from "~/api/progress/keys";
import { CALLER_TOASTS, queryClient as ownQueryClient } from "~/api/queryClient";
import {
    type AddWaterVars,
    type DeleteWaterVars,
    optimisticWaterLog,
    reconcileByDay,
    revertUpsertByDay,
    saveStepsPatch,
    waterPathRef,
} from "~/api/tracking/cache/logs";
import {
    deleteWeightInHistory,
    reconcileWeightInHistory,
    revertWeightInHistory,
    saveWeightInHistory,
    type WeightHistory,
} from "~/api/tracking/cache/weight";
import type { BodyWeightLog, GroceryItem, StepLog, UserProfile, WaterLog, WaterSettings } from "~/api/tracking/types";
import { trackingKeys } from "~/api/tracking/keys";
import type { Ymd } from "~/utils/day";

export function useSaveProfile() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // settings/profile toasts the error
        mutationFn: saveProfile,
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: trackingKeys.profile });
        },
    });
}

/** The whole profile with a new activity level: the endpoint replaces the row. */
type ActivityLevelVars = Omit<UserProfile, "ID">;

export function useSaveActivityLevel() {
    return useOptimisticMutation<ActivityLevelVars, UserProfile>({
        mutationKey: trackingKeys.mutations.saveActivityLevel,
        mutationFn: saveProfile,
        scope: () => ({ id: "profile" }),
        optimistic: () => [
            {
                queryKey: trackingKeys.profile,
                apply: (old: UserProfile | null, v) => old && { ...old, activity_level: v.activity_level },
                revert: (cur: UserProfile | null, v, snap: UserProfile | null) =>
                    cur && snap && cur.activity_level === v.activity_level ? { ...cur, activity_level: snap.activity_level } : cur,
            },
        ],
        // Refetched after a failure too: the level rolled back to may be an earlier change that also failed.
        invalidate: () => [trackingKeys.profile],
        errorMessage: () => "Could not save activity level",
    });
}

export function useSaveWeight() {
    return useOptimisticMutation<{ date: Ymd; weightLbs: number }, BodyWeightLog>({
        mutationKey: trackingKeys.mutations.saveWeight,
        mutationFn: ({ date, weightLbs }) => saveWeight(date, weightLbs),
        // Upsert by date: same-day saves must reach the server in order.
        scope: (v) => ({ id: `weight:${v.date}` }),
        optimistic: () => [
            {
                queryKey: trackingKeys.weight,
                apply: (old: WeightHistory, vars) => saveWeightInHistory(old, vars),
                revert: (cur: WeightHistory, vars, snap: WeightHistory) => revertWeightInHistory(cur, vars.date, snap),
            },
        ],
        reconcile: (saved, _v, qc, { siblingsPending }) => {
            if (siblingsPending(trackingKeys.weight) > 0) return;
            qc.setQueryData<WeightHistory>(trackingKeys.weight, (cur) => cur && reconcileWeightInHistory(cur, saved));
        },
        invalidate: () => [trackingKeys.weight, progressKeys.weeks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save weight"),
    });
}

export function useDeleteWeight() {
    return useOptimisticMutation<Pick<BodyWeightLog, "date">, void>({
        mutationKey: trackingKeys.mutations.deleteWeight,
        mutationFn: async ({ date }) => {
            try {
                await deleteWeight(date);
            } catch (err) {
                if (httpStatus(err) !== 404) throw err;
            }
        },
        // Same scope as the day's saves, so deleting a log still being saved waits for it.
        scope: (v) => ({ id: `weight:${v.date}` }),
        optimistic: () => [
            {
                queryKey: trackingKeys.weight,
                apply: (old: WeightHistory, vars) => deleteWeightInHistory(old, vars.date),
                revert: (cur: WeightHistory, vars, snap: WeightHistory) => revertWeightInHistory(cur, vars.date, snap),
            },
        ],
        invalidate: () => [trackingKeys.weight, progressKeys.weeks],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't delete weight"),
    });
}

export function useImportWeightCsv() {
    const queryClient = useQueryClient();
    return useMutation({
        mutationFn: (csv: string) => importWeightCsv(csv),
        meta: CALLER_TOASTS, // ImportWeightDialog toasts the error
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: trackingKeys.weight });
        },
    });
}

export function useSaveSteps() {
    return useOptimisticMutation<{ date: Ymd; steps: number }, StepLog>({
        mutationKey: trackingKeys.mutations.saveSteps,
        mutationFn: ({ date, steps }) => saveSteps(date, steps),
        scope: (v) => ({ id: `steps:${v.date}` }),
        optimistic: () => [
            {
                queryKey: trackingKeys.steps,
                apply: (old: StepLog[], vars) => saveStepsPatch(old, vars),
                revert: (cur: StepLog[], vars, snap: StepLog[]) => revertUpsertByDay(cur, vars.date, snap),
            },
        ],
        reconcile: (saved, _v, qc, { siblingsPending }) => {
            if (siblingsPending(trackingKeys.steps) > 0) return;
            qc.setQueryData<StepLog[]>(trackingKeys.steps, (cur) => cur && reconcileByDay(cur, saved));
        },
        invalidate: () => [trackingKeys.steps],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't save steps"),
    });
}

const groceryScope = (clientId: string) => "grocery:" + clientId;

/** Optimistic add: appends a temp row (client_id), swaps in the server row on success. */
export function useCreateGroceryItem() {
    return useOptimisticMutation<AddGroceryItemVars, GroceryItem>({
        mutationKey: trackingKeys.mutations.groceryCreate,
        mutationFn: ({ client_id, name }) => createGroceryItem(name, client_id),
        // Safe to retry: the server de-duplicates by client_id.
        retry: 2,
        // A tick on the row waits for its create (same scope), then completes it by client_id.
        scope: (v) => ({ id: groceryScope(v.client_id) }),
        optimistic: () => [
            {
                queryKey: trackingKeys.groceryItems,
                apply: (old: GroceryItem[], vars) => addRow(old, optimisticGroceryItem(vars)),
                revert: (cur: GroceryItem[], vars) => removeRow(cur, { client_id: vars.client_id }),
            },
        ],
        reconcile: (item, v, qc) =>
            qc.setQueryData<GroceryItem[]>(trackingKeys.groceryItems, (cur) =>
                cur && replaceRow(cur, { id: item.ID, client_id: v.client_id }, item),
            ),
        invalidate: () => [trackingKeys.groceryItems],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn’t add item"),
    });
}

export function useParseGroceryList() {
    return useMutation({
        meta: CALLER_TOASTS, // AddListDialog toasts the error
        mutationFn: (text: string) => parseGroceryList(text),
    });
}

export function useCreateGroceryItems() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // AddListDialog toasts the error
        mutationFn: (names: string[]) => createGroceryItems(names),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: trackingKeys.groceryItems });
        },
    });
}

/** Optimistic complete: the row leaves the list now. Suggestions (built from completed items) refetch on settle. */
export function useCompleteGroceryItem() {
    const qc = useQueryClient();
    /** Its create failed: the row never reached the server, so a failed complete must not bring it back. */
    const createFailed = (clientId: string | null | undefined) =>
        !!clientId &&
        qc
            .getMutationCache()
            .findAll({ mutationKey: trackingKeys.mutations.groceryCreate, exact: true, status: "error" })
            .some((m) => (m.state.variables as { client_id?: string } | undefined)?.client_id === clientId);
    return useOptimisticMutation<GroceryItemRef, GroceryItem>({
        mutationKey: trackingKeys.mutations.groceryComplete,
        mutationFn: (v) => completeGroceryItem(groceryPathRef(v)),
        // PATCH complete is idempotent on the server.
        retry: 2,
        // Rows added in this session have a client_id: wait for their create before completing.
        scope: (v) => ({ id: v.client_id ? groceryScope(v.client_id) : "grocery:id:" + v.id }),
        optimistic: () => [
            {
                queryKey: trackingKeys.groceryItems,
                apply: (old: GroceryItem[], v) => removeRow(old, v),
                revert: (cur: GroceryItem[], v, snapshot: GroceryItem[]) =>
                    createFailed(v.client_id) ? cur : restoreRow(cur, snapshot, v),
                alwaysRevert: true,
            },
        ],
        invalidate: () => [trackingKeys.groceryItems, trackingKeys.grocerySuggestionsAll],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn’t complete item"),
    });
}

/** Optimistic move to the bottom: the row moves now; a failed save puts it back where it was. */
export function useMoveGroceryItemToBottom() {
    return useOptimisticMutation<GroceryItemRef, GroceryItem>({
        mutationKey: trackingKeys.mutations.groceryMoveToBottom,
        mutationFn: (v) => moveGroceryItemToBottom(groceryPathRef(v)),
        retry: 2,
        scope: (v) => ({ id: v.client_id ? groceryScope(v.client_id) : "grocery:id:" + v.id }),
        optimistic: () => [
            {
                queryKey: trackingKeys.groceryItems,
                apply: (old: GroceryItem[], v) => moveGroceryItemToBottomInList(old, v),
                revert: (cur: GroceryItem[], v, snapshot) => revertMoveToBottom(cur, v, snapshot),
                alwaysRevert: true,
            },
        ],
        invalidate: () => [trackingKeys.groceryItems],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn’t move item"),
    });
}

export function useDeleteGroceryItem() {
    const queryClient = useQueryClient();
    return useMutation({
        mutationFn: (id: number) => deleteGroceryItem(id),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: trackingKeys.groceryItems });
        },
    });
}

/** Log water. Vars need a `client_id` from `newClientId()` (the backend dedupes retries by it). */
export function useSaveWater() {
    return useOptimisticMutation<AddWaterVars, WaterLog>({
        mutationKey: trackingKeys.mutations.addWater,
        mutationFn: ({ date, amountOz, presetId, client_id }) => saveWater(date, amountOz, presetId, client_id),
        // Idempotent through client_id, so a transient failure may be retried safely.
        retry: 1,
        retryDelay: 800,
        scope: (v) => ({ id: `water:${v.client_id}` }),
        optimistic: (v) => [
            {
                queryKey: trackingKeys.water(v.date),
                apply: (old: WaterLog[], vars) => addRow(old, optimisticWaterLog(vars)),
                revert: (cur: WaterLog[], vars) => removeRow(cur, { client_id: vars.client_id }),
            },
        ],
        reconcile: (saved, v, qc) =>
            qc.setQueryData<WaterLog[]>(trackingKeys.water(v.date), (cur) =>
                cur && replaceRow(cur, { client_id: v.client_id }, { ...saved, client_id: v.client_id }),
            ),
        invalidate: (v) => [trackingKeys.water(v.date)],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't log water"),
    });
}

export function useDeleteWater() {
    return useOptimisticMutation<DeleteWaterVars, void>({
        mutationKey: trackingKeys.mutations.deleteWater,
        // Already gone (404) is the state we wanted.
        // Never-saved entries (create failed) answer 404 too, which is right: nothing to delete.
        mutationFn: async (v) => {
            try {
                await deleteWater(waterPathRef(v));
            } catch (err) {
                if (httpStatus(err) !== 404) throw err;
            }
        },
        // Same scope as the entry's create, so deleting an entry still being saved waits for it.
        scope: (v) => ({ id: v.client_id ? `water:${v.client_id}` : `water:id:${v.id}` }),
        optimistic: (v) => [
            {
                queryKey: trackingKeys.water(v.date),
                apply: (old: WaterLog[], vars) => removeRow(old, vars),
                revert: (cur: WaterLog[], vars, snap: WaterLog[]) => restoreRow(cur, snap, vars),
            },
        ],
        invalidate: (v) => [trackingKeys.water(v.date)],
        errorMessage: (err) => getApiErrorMessage(err, "Couldn't delete water entry"),
    });
}

function useSaveWaterSettings<K extends keyof WaterSettings>(field: K, queryClient?: QueryClient) {
    return useOptimisticMutation<NonNullable<WaterSettings[K]>, WaterSettings>({
        mutationKey: trackingKeys.mutations.saveWaterSettings,
        mutationFn: (value) => saveWaterSettings({ [field]: value }),
        queryClient,
        retry: 1,
        // Upserts of one row: they must reach the server in order.
        scope: () => ({ id: "water-settings" }),
        optimistic: () => [
            {
                queryKey: trackingKeys.waterSettings,
                apply: (old: WaterSettings, value) => ({ ...old, [field]: value }),
                revert: (cur: WaterSettings, _value, snap: WaterSettings) => ({ ...cur, [field]: snap[field] }),
            },
        ],
        reconcile: (saved, _value, qc, { siblingsPending }) => {
            if (siblingsPending(trackingKeys.waterSettings) === 0) qc.setQueryData(trackingKeys.waterSettings, saved);
        },
        invalidate: () => [trackingKeys.waterSettings],
        errorMessage: (err) => getApiErrorMessage(err, field === "goal_oz" ? "Couldn’t save the goal" : "Couldn’t save the unit"),
    });
}

/** The goal of whoever's diet the page shows. */
export function useSaveWaterGoal() {
    return useSaveWaterSettings("goal_oz");
}

/** Always the signed-in user's own unit. */
export function useSaveWaterUnit() {
    return useSaveWaterSettings("display_unit", ownQueryClient);
}

export function useCreateDrinkSizePreset() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // the water sizes page toasts the error
        mutationFn: ({
            name,
            amountOz,
        }: {
            name: string;
            amountOz: number;
        }) => createDrinkSizePreset(name, amountOz),
        onSuccess: () => {
            queryClient.invalidateQueries({
                queryKey: trackingKeys.waterPresets,
            });
        },
    });
}

export function useUpdateDrinkSizePreset() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // the water sizes page toasts the error
        mutationFn: ({
            id,
            name,
            amountOz,
        }: {
            id: number;
            name: string;
            amountOz: number;
        }) => updateDrinkSizePreset(id, name, amountOz),
        onSuccess: () => {
            queryClient.invalidateQueries({
                queryKey: trackingKeys.waterPresets,
            });
            queryClient.invalidateQueries({ queryKey: trackingKeys.waterLogsAll });
        },
    });
}

export function useDeleteDrinkSizePreset() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // the water sizes page toasts the error
        mutationFn: (id: number) => deleteDrinkSizePreset(id),
        onSuccess: () => {
            queryClient.invalidateQueries({
                queryKey: trackingKeys.waterPresets,
            });
            queryClient.invalidateQueries({ queryKey: trackingKeys.waterLogsAll });
        },
    });
}
