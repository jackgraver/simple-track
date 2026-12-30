import { type QueryClient, useMutation, useQueryClient } from "@tanstack/vue-query";
import { useRouter } from "vue-router";
import type {
    DietLogsTodayResponse,
    FoodInput,
    QuickLogPayload,
    SavedMealItemPayload,
    UpdatePlanMacrosPayload,
} from "./types";
import {
    addPlannedMealFromSaved,
    copyPlannedPairs,
    undoPlannedCopy,
    createCompositeFood,
    createFood,
    setFoodTags,
    deleteFood,
    updateFood,
    createMeal,
    createSavedMeal,
    deleteLoggedMeal,
    deletePlannedMeal,
    setPlannedMealSkipped,
    deleteSavedMeal,
    previewSavedMealDelete,
    logEditedMeal,
    logPlannedMeal,
    quickLog,
    reorderPlannedMeals,
    updateLoggedMeal,
    updatePlannedMeal,
    updatePlanMacros,
    updateSavedMeal,
} from "./endpoints";
import {
    applyAddPlanned,
    applyCopyPlanned,
    applyDeletePlanned,
    applyLogPlanned,
    applyQuickLog,
    applyReorder,
    applyRestorePlanned,
    applySkipPlanned,
    applyUnlog,
    isTempId,
    type QuickLogEntry,
    resolveLoggedMealId,
    revertAddPlanned,
    revertCopyPlanned,
    revertDeletePlanned,
    revertLogPlanned,
    revertQuickLog,
    revertReorder,
    revertRestorePlanned,
    revertSkipPlanned,
    revertUnlog,
} from "./cache";
import { CALLER_TOASTS } from "~/api/queryClient";
import { dietKeys } from "./keys";
import { newClientId } from "~/api/ids";
import { type CachePatch, type ReconcileHelpers, useOptimisticMutation, useServerMutation } from "~/api/optimistic";
import { searchListKeys } from "~/api/search/keys";
import { parseDietDayOffsetQuery, withDietDayOffsetQuery } from "~/utils/dateUtil";
import type { CopyMode, CopyPair, CopyResult, Food, Meal, PlannedMeal, PlannedRef, SavedMeal } from "~/api/diet/types";
import type { Ymd } from "~/utils/day";

/** The day a mutation targets, `YYYY-MM-DD`: its cache key and its request, fixed when the caller builds the variables. */
type DayVars = { date: Ymd };

const dayKey = (v: DayVars) => dietKeys.days.day(v.date);

const monthSummaries = () => [dietKeys.days.monthPlannedSummaryAll];

/**
 * Day mutations run one after another per day (reorder validates the exact planned set, so it must not
 * overtake an add), while their cache patches still apply instantly.
 */
const dayScope = (v: DayVars) => ({ id: `diet-day:${v.date}` });

/** The server's full day replaces the cache only when no other write to that day is in flight. */
function reconcileDay(data: DietLogsTodayResponse, v: DayVars, qc: QueryClient, h: ReconcileHelpers) {
    if (h.siblingsPending(dayKey(v)) === 0) qc.setQueryData(dayKey(v), data);
}

type DayPatch<V> = CachePatch<V, DietLogsTodayResponse>;

// No client_id: log and unlog are idempotent on the server by (day, meal), so they need none.
type LogVars = DayVars & { mealId: number; dayId: number };

type AddPlannedVars = DayVars & { savedMeal: SavedMeal; client_id: string };

type DeletePlannedVars = DayVars & { plannedMealId: number; ref: PlannedRef; client_id: string };

type RestorePlannedVars = DayVars & { rows: PlannedMeal[] };

type SkipPlannedVars = DayVars & { plannedMealId: number; skipped: boolean };

type ReorderVars = DayVars & { ids: number[]; refs: PlannedRef[]; client_id: string };

export function useLogPlannedMeal() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.logPlanned(),
        mutationFn: (v: LogVars) =>
            logPlannedMeal(v.mealId, v.dayId),
        optimistic: (v: LogVars): DayPatch<LogVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyLogPlanned(old, v.mealId),
                revert: (cur, _v, snap) => revertLogPlanned(cur, v.mealId, snap),
            },
        ],
        reconcile: reconcileDay,
        invalidate: monthSummaries,
        scope: dayScope,
        retry: 1, // idempotent on the server (D1)
        errorMessage: () => "Couldn’t log that meal",
    });
}

/**
 * The real meal id of each saved quick log, by client_id, so a delete queued behind a quick log can
 * find the real meal id. Written in reconcile: when the scope lets the delete go, the quick log's
 * mutation is not marked 'success' yet (TanStack dispatches that after onSettled). Small and
 * short-lived: an entry is dropped when a delete uses it.
 */
const quickLogMealIds = new Map<string, number>();

type UnlogVars = LogVars & { /** The meal's client_id, for a quick log that is still saving. */ mealClientId?: string | null };

/**
 * Delete a logged meal, saved or still saving. It queues behind the log in the day's scope; a quick
 * log's temp id is swapped for the real one from that log's answer at send time (`quickLogMealIds`).
 */
export function useDeleteLoggedMeal() {
    const qc = useQueryClient();
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.unlog(),
        mutationFn: async (v: UnlogVars) => {
            const mealId = isTempId(v.mealId) ? (quickLogMealIds.get(v.mealClientId ?? '') ?? null) : v.mealId;
            if (v.mealClientId) quickLogMealIds.delete(v.mealClientId);
            return mealId === null ? null : deleteLoggedMeal(mealId, v.dayId);
        },
        optimistic: (v: UnlogVars): DayPatch<UnlogVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyUnlog(old, v.mealId),
                revert: (cur, _v, snap) => revertUnlog(cur, v.mealId, snap),
            },
        ],
        reconcile: (data, v, qcl, h) => {
            if (data) reconcileDay(data, v, qcl, h);
        },
        scope: dayScope,
        retry: 1, // idempotent on the server (D1)
        errorMessage: () => "Couldn’t remove that meal",
        queryClient: qc,
    });
}

// Planning across days: the week board edits 7 days, so each call names its own day.

export function useAddPlannedFromSavedAt() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.addPlanned(),
        mutationFn: (v: AddPlannedVars) =>
            addPlannedMealFromSaved(v.savedMeal.ID, v.date, v.client_id),
        optimistic: (v: AddPlannedVars): DayPatch<AddPlannedVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyAddPlanned(old, v.savedMeal, v.client_id),
                revert: (cur) => revertAddPlanned(cur, v.client_id),
            },
        ],
        reconcile: reconcileDay,
        invalidate: monthSummaries,
        scope: dayScope,
        retry: 1, // client_id makes a replay create nothing
        errorMessage: (_e, v) => `Couldn’t add ${v.savedMeal.name}`,
    });
}

export function useDeletePlannedMealAt() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.deletePlanned(),
        mutationFn: (v: DeletePlannedVars) =>
            deletePlannedMeal(v.ref, v.date),
        optimistic: (v: DeletePlannedVars): DayPatch<DeletePlannedVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyDeletePlanned(old, v.plannedMealId),
                revert: (cur, _v, snap) => revertDeletePlanned(cur, v.plannedMealId, snap),
            },
        ],
        reconcile: reconcileDay,
        invalidate: monthSummaries,
        scope: dayScope,
        errorMessage: () => "Couldn’t remove that meal",
    });
}

/**
 * Undo for `useDeletePlannedMealAt`: the same rows come back (id, place, foods, saved meal). Deletes are
 * soft, and undoing a copy restores the rows it replaced, so that endpoint does it with nothing copied.
 */
export function useRestorePlannedMealsAt() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.restorePlanned(),
        mutationFn: (v: RestorePlannedVars) =>
            undoPlannedCopy(
                [],
                v.rows.map((r) => r.ID),
            ),
        optimistic: (v: RestorePlannedVars): DayPatch<RestorePlannedVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyRestorePlanned(old, v.rows),
                revert: (cur) => revertRestorePlanned(cur, v.rows),
            },
        ],
        invalidate: (v) => [dayKey(v), dietKeys.days.monthPlannedSummaryAll, dietKeys.savedMeals.all],
        scope: dayScope,
        retry: 1, // idempotent on the server
        errorMessage: () => "Couldn’t bring that back",
    });
}

export function useSkipPlannedMeal() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.skipPlanned(),
        mutationFn: (v: SkipPlannedVars) => setPlannedMealSkipped(v.plannedMealId, v.skipped, v.date),
        optimistic: (v: SkipPlannedVars): DayPatch<SkipPlannedVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applySkipPlanned(old, v.plannedMealId, v.skipped),
                revert: (cur, _v, snap) => revertSkipPlanned(cur, v.plannedMealId, snap),
            },
        ],
        reconcile: reconcileDay,
        invalidate: monthSummaries,
        scope: dayScope,
        retry: 1,
        errorMessage: (_err, v: SkipPlannedVars) => (v.skipped ? "Couldn’t skip that meal" : "Couldn’t unskip that meal"),
    });
}

export function useReorderPlannedMealsAt() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.reorderPlanned(),
        mutationFn: (v: ReorderVars) => reorderPlannedMeals(v.refs, v.date),
        optimistic: (v: ReorderVars): DayPatch<ReorderVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyReorder(old, v.ids),
                revert: (cur, _v, snap) => revertReorder(cur, snap),
            },
        ],
        reconcile: reconcileDay,
        scope: dayScope,
        retry: 1, // idempotent
        errorMessage: () => "Couldn’t change the order",
    });
}

type CopyDayVars = DayVars & { fromDate: Ymd; rows: Pick<PlannedMeal, "meal" | "saved_meal_id">[]; client_id: string };

/** One day's meals onto an empty day, shown at once. The server answers with ids (for Undo), so the day refetches. */
export function useCopyPlannedDayAt() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.copyPlannedDay(),
        mutationFn: (v: CopyDayVars) => copyPlannedPairs([{ from_date: v.fromDate, to_date: v.date }], "skip"),
        optimistic: (v: CopyDayVars): DayPatch<CopyDayVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyCopyPlanned(old, v.rows, v.client_id),
                revert: (cur) => revertCopyPlanned(cur, v.client_id),
            },
        ],
        invalidate: (v) => [dayKey(v), dietKeys.days.monthPlannedSummaryAll, dietKeys.savedMeals.all],
        scope: dayScope,
        errorMessage: () => "Couldn’t copy that day",
    });
}

/** Copy planned days in bulk (copy weeks forward). Every day and the meal usage counts refetch. */
export function useCopyPlannedPairs() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // the dialog toasts the error
        mutationFn: ({ pairs, mode }: { pairs: CopyPair[]; mode: CopyMode }) => copyPlannedPairs(pairs, mode),
        onSuccess: () => invalidateAfterCopy(queryClient),
    });
}

/** Take back a bulk copy with the ids it returned. */
export function useUndoPlannedCopy() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: (r: Pick<CopyResult, "created_ids" | "replaced_ids">) => undoPlannedCopy(r.created_ids, r.replaced_ids),
        onSuccess: () => invalidateAfterCopy(queryClient),
    });
}

function invalidateAfterCopy(queryClient: QueryClient) {
    queryClient.invalidateQueries({ queryKey: dietKeys.days.all });
    queryClient.invalidateQueries({ queryKey: dietKeys.savedMeals.all });
}

export function useSavePlanMacros() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // the targets page toasts the error
        mutationFn: ({ planId, macros }: { planId: number; macros: UpdatePlanMacrosPayload }) =>
            updatePlanMacros(planId, macros),
        onSuccess: async () => {
            await Promise.all([
                queryClient.invalidateQueries({ queryKey: dietKeys.days.all }),
                queryClient.invalidateQueries({ queryKey: dietKeys.plans.all }),
            ]);
        },
    });
}

const SAVED_MEALS_SEARCH_PATH = '/diet/meals/saved-meal/all';

function invalidateSavedMeals(queryClient: QueryClient) {
    queryClient.invalidateQueries({ queryKey: dietKeys.savedMeals.all });
    queryClient.invalidateQueries({
        queryKey: searchListKeys.path(SAVED_MEALS_SEARCH_PATH),
    });
}

function invalidateDietQueries(queryClient: QueryClient) {
    queryClient.invalidateQueries({ queryKey: dietKeys.days.all });
    invalidateSavedMeals(queryClient);
}

function afterMealLogNavigate(router: ReturnType<typeof useRouter>) {
    const route = router.currentRoute.value;
    const name = route.name;
    if (name === 'diet-log') {
        const offset = parseDietDayOffsetQuery(route.query.offset);
        router.push({
            name: 'diet',
            query: withDietDayOffsetQuery(offset, {}),
        });
        return;
    }
    if (name === 'home') {
        return;
    }
    router.push({ name: 'gym' });
}

export type QuickLogVars = DayVars & QuickLogEntry;

/** Build the variables at call time: fixes the retry-safe `client_id`. */
export function quickLogVars(payload: Omit<QuickLogPayload, 'date' | 'client_id'>, date: Ymd): QuickLogVars {
    return { ...payload, date, client_id: newClientId() };
}

export function useQuickLog() {
    return useOptimisticMutation({
        mutationKey: dietKeys.mutations.quickLog(),
        mutationFn: (v: QuickLogVars) => quickLog(v),
        optimistic: (v: QuickLogVars): DayPatch<QuickLogVars>[] => [
            {
                queryKey: dayKey(v),
                apply: (old) => applyQuickLog(old, v),
                revert: (cur, _v, snap) => revertQuickLog(cur, v, snap),
            },
        ],
        reconcile: (data, v, qc, h) => {
            const mealId = resolveLoggedMealId(-1, v.client_id, [data]);
            if (mealId !== null) quickLogMealIds.set(v.client_id, mealId);
            reconcileDay(data, v, qc, h);
        },
        // The rollback may restore a row whose own save failed or got its real id in the meantime.
        invalidate: (v, data) => (data || !v.replace_client_ids ? monthSummaries() : [...monthSummaries(), dayKey(v)]),
        scope: dayScope,
        retry: 1, // client_id makes a replay create nothing
        errorMessage: (_e, v) => `Couldn’t log ${v.name}`,
    });
}

export function useCreateSavedMeal() {
    const queryClient = useQueryClient();

    return useMutation({
        meta: CALLER_TOASTS, // useLogMealSubmit toasts the error
        mutationFn: (payload: { name: string; items: SavedMealItemPayload[] }) =>
            createSavedMeal(payload),
        onSuccess: () => {
            invalidateSavedMeals(queryClient);
        },
    });
}

export function useDeleteSavedMeal() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (vars: { savedMealId: number; force?: boolean }) =>
            deleteSavedMeal(vars.savedMealId, { force: vars.force }),
        onSuccess: () => {
            invalidateDietQueries(queryClient);
        },
    });
}

/** How many unlogged planned meals a delete would take with it. Deletes nothing. */
export function usePreviewSavedMealDelete() {
    return useMutation({
        mutationFn: (savedMealId: number) => previewSavedMealDelete(savedMealId),
    });
}

export function useCreateCompositeFood() {
    const queryClient = useQueryClient();

    return useMutation({
        meta: CALLER_TOASTS, // LogMealGroupBlock toasts the error
        mutationFn: (payload: { name: string; items: { food_id: number; amount: number }[] }) =>
            createCompositeFood(payload),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: searchListKeys.all });
        },
    });
}

export function useCreateMeal() {
    const queryClient = useQueryClient();
    const router = useRouter();

    return useMutation({
        meta: CALLER_TOASTS, // useLogMealSubmit toasts the error
        mutationFn: ({
            meal,
            log,
        }: {
            meal: Meal;
            log?: { date: Ymd; saveToLibrary?: boolean };
        }) => createMeal(meal, log),
        onSuccess: (_, variables) => {
            invalidateDietQueries(queryClient);
            if (variables.log) {
                afterMealLogNavigate(router);
            }
        },
    });
}

export function useLogEditedMeal() {
    const queryClient = useQueryClient();
    const router = useRouter();

    return useMutation({
        meta: CALLER_TOASTS, // useLogMealSubmit toasts the error
        mutationFn: (vars: {
            meal: Meal;
            plannedSourceMealId?: number;
            dayId: number;
        }) =>
            logEditedMeal(vars.meal, {
                plannedSourceMealId: vars.plannedSourceMealId,
                dayId: vars.dayId,
            }),
        onSuccess: () => {
            invalidateDietQueries(queryClient);
            afterMealLogNavigate(router);
        },
    });
}

export function useUpdateLoggedMeal() {
    const queryClient = useQueryClient();
    const router = useRouter();

    return useMutation({
        meta: CALLER_TOASTS, // useLogMealSubmit toasts the error
        mutationFn: ({
            meal,
            oldMealId,
            dayId,
        }: {
            meal: Meal;
            oldMealId: number;
            dayId: number;
        }) => updateLoggedMeal(meal, oldMealId, { dayId }),
        onSuccess: () => {
            invalidateDietQueries(queryClient);
            afterMealLogNavigate(router);
        },
    });
}

export function useUpdateSavedMeal() {
    const queryClient = useQueryClient();

    return useMutation({
        meta: CALLER_TOASTS, // useLogMealSubmit toasts the error
        mutationFn: (payload: {
            savedMealId: number;
            name: string;
            items: SavedMealItemPayload[];
        }) =>
            updateSavedMeal(payload.savedMealId, {
                name: payload.name,
                items: payload.items,
            }),
        onSuccess: (_data, variables) => {
            queryClient.invalidateQueries({
                queryKey: dietKeys.savedMeals.detail(variables.savedMealId),
            });
            invalidateSavedMeals(queryClient);
        },
    });
}

export function useCreateFood() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS, // CreateFoodDialog toasts the error
        mutationFn: (vars: { food: Food; relatedFoodId?: number }) =>
            createFood(vars.food, vars.relatedFoodId),
        onSuccess: () => {
            void queryClient.invalidateQueries({ queryKey: searchListKeys.all });
            void queryClient.invalidateQueries({ queryKey: dietKeys.foods.mine });
        },
    });
}

export function useSetFoodTags() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: (vars: { foodId: number; tags: string[] }) => setFoodTags(vars.foodId, vars.tags),
        onSuccess: () =>
            Promise.all([
                queryClient.invalidateQueries({ queryKey: searchListKeys.all }),
                queryClient.invalidateQueries({ queryKey: dietKeys.foodTags }),
                queryClient.invalidateQueries({ queryKey: dietKeys.foods.mine }),
            ]),
    });
}

/** Logged and saved meals embed their foods, so an edited food's new macros reach them too. */
function invalidateFoods(queryClient: QueryClient) {
    void queryClient.invalidateQueries({ queryKey: searchListKeys.all });
    void queryClient.invalidateQueries({ queryKey: dietKeys.all });
}

export function useUpdateFood() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: (vars: { id: number; input: FoodInput }) => updateFood(vars.id, vars.input),
        onSuccess: () => invalidateFoods(queryClient),
    });
}

export function useDeleteFood() {
    const queryClient = useQueryClient();
    return useMutation({
        meta: CALLER_TOASTS,
        mutationFn: (id: number) => deleteFood(id),
        onSuccess: () => invalidateFoods(queryClient),
    });
}

// Editing a meal on the /diet day itself: the server answers with the whole day, which replaces the
// cache. Not optimistic (the macros of a changed meal come from the server); the buttons show pending.

type OnDayVars = DayVars & { dayId: number; meal: Meal };

export function useLogEditedOnDay() {
    return useServerMutation({
        mutationKey: dietKeys.mutations.logEditedOnDay(),
        mutationFn: (v: OnDayVars & { plannedSourceMealId: number }) =>
            logEditedMeal({ ...v.meal, ID: 0 }, { plannedSourceMealId: v.plannedSourceMealId, dayId: v.dayId }),
        reconcile: reconcileDay,
        invalidate: monthSummaries,
        scope: dayScope,
        errorMessage: () => "Couldn’t log that meal",
    });
}

export function useUpdateLoggedOnDay() {
    return useServerMutation({
        mutationKey: dietKeys.mutations.updateLoggedOnDay(),
        mutationFn: (v: OnDayVars) => updateLoggedMeal({ ...v.meal, ID: 0 }, v.meal.ID, { dayId: v.dayId }),
        reconcile: reconcileDay,
        scope: dayScope,
        errorMessage: () => "Couldn’t save that meal",
    });
}

export function useUpdatePlannedMealAt() {
    return useServerMutation({
        mutationKey: dietKeys.mutations.updatePlanned(),
        mutationFn: (v: OnDayVars & { plannedMealId: number }) => updatePlannedMeal(v.plannedMealId, v.meal),
        reconcile: reconcileDay,
        scope: dayScope,
        errorMessage: () => "Couldn’t change the plan",
    });
}
