// Review finding 3: a day's request names the date it was made for, so a page left open past the
// 4 a.m. day change neither refetches the new "today" under yesterday's key nor writes to the wrong day.
import { VueQueryPlugin, type QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createApp } from "vue";

import { createQueryClient } from "~/api/queryClient";

const api = vi.hoisted(() => ({
    getDietDay: vi.fn(),
    addPlannedMealFromSaved: vi.fn(),
    deletePlannedMeal: vi.fn(),
    reorderPlannedMeals: vi.fn(),
    quickLog: vi.fn(),
    setPlannedMealSkipped: vi.fn(),
    copyPlannedPairs: vi.fn(),
    undoPlannedCopy: vi.fn(),
}));
vi.mock("./endpoints", () => api);
vi.mock("vue-router", () => ({ useRouter: () => ({}) }));
vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));

import { dietQueries } from "./queries";
import {
    quickLogVars,
    useAddPlannedFromSavedAt,
    useCopyPlannedDayAt,
    useDeletePlannedMealAt,
    useQuickLog,
    useReorderPlannedMealsAt,
    useRestorePlannedMealsAt,
    useSkipPlannedMeal,
} from "./mutations";
import { dietKeys } from "./keys";
import type { PlannedMeal, SavedMeal } from "~/api/diet/types";
import { refreshToday } from "~/utils/today";

const LATE_NIGHT = new Date(2026, 10, 23, 3, 59, 0);
const NEW_DAY = new Date(2026, 10, 23, 4, 1, 0);

let qc: QueryClient;
function withQueryClient<T>(fn: () => T): T {
    const app = createApp({});
    app.use(VueQueryPlugin, { queryClient: qc });
    return app.runWithContext(fn);
}

beforeEach(() => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(LATE_NIGHT);
    refreshToday();
    // Mutations answer nothing, so reconcile leaves the (empty) cache alone between calls.
    for (const fn of Object.values(api)) fn.mockReset().mockResolvedValue(undefined);
    api.getDietDay.mockResolvedValue({});
    qc = createQueryClient(() => {});
});
afterEach(() => vi.useRealTimers());

describe("diet day across the 4 a.m. day change", () => {
    it("a refetch after it asks for the day in its key, not the new today", async () => {
        const opts = dietQueries.day(0);
        expect(opts.queryKey).toEqual(dietKeys.days.day("2026-11-22"));
        vi.setSystemTime(NEW_DAY);
        refreshToday();
        await qc.fetchQuery(opts);
        expect(api.getDietDay).toHaveBeenCalledWith("2026-11-22");
    });

    it("day mutations send the day they were made for", async () => {
        const date = "2026-11-22"; // the day shown before the change
        const addPlanned = withQueryClient(useAddPlannedFromSavedAt);
        const deletePlanned = withQueryClient(useDeletePlannedMealAt);
        const reorder = withQueryClient(useReorderPlannedMealsAt);
        const quick = withQueryClient(useQuickLog);
        const skip = withQueryClient(useSkipPlannedMeal);
        const copy = withQueryClient(useCopyPlannedDayAt);
        const vars = quickLogVars({ name: "Banana", calories: 100, protein: 1, carbs: 25, fat: 0, fiber: 3 }, date);

        vi.setSystemTime(NEW_DAY);
        refreshToday();
        await addPlanned.mutateAsync({ date, savedMeal: { ID: 5, name: "Oats" } as SavedMeal, client_id: "c1" });
        await deletePlanned.mutateAsync({ date, plannedMealId: 9, ref: { id: 9 }, client_id: "c2" });
        await reorder.mutateAsync({ date, ids: [1, 2], refs: [{ id: 1 }, { id: 2 }], client_id: "c3" });
        await quick.mutateAsync(vars);
        await skip.mutateAsync({ date, plannedMealId: 9, skipped: true });
        await copy.mutateAsync({ date, fromDate: "2026-11-21", rows: [], client_id: "c4" });

        expect(api.addPlannedMealFromSaved).toHaveBeenCalledWith(5, date, "c1");
        expect(api.deletePlannedMeal).toHaveBeenCalledWith({ id: 9 }, date);
        expect(api.reorderPlannedMeals).toHaveBeenCalledWith([{ id: 1 }, { id: 2 }], date);
        expect(api.setPlannedMealSkipped).toHaveBeenCalledWith(9, true, date);
        expect(api.copyPlannedPairs).toHaveBeenCalledWith([{ from_date: "2026-11-21", to_date: date }], "skip");
        expect(api.quickLog).toHaveBeenCalledWith(expect.objectContaining({ date }));
    });
});

describe("useRestorePlannedMealsAt", () => {
    it("waits for the delete it undoes, then restores the same rows", async () => {
        const date = "2026-11-22";
        let deleted!: () => void;
        api.deletePlannedMeal.mockReturnValue(new Promise<void>((r) => (deleted = r)));
        const del = withQueryClient(useDeletePlannedMealAt);
        const restore = withQueryClient(useRestorePlannedMealsAt);

        const deleting = del.mutateAsync({ date, plannedMealId: 9, ref: { id: 9 }, client_id: "c1" });
        const restoring = restore.mutateAsync({ date, rows: [{ ID: 9 } as PlannedMeal] });
        await vi.waitFor(() => expect(api.deletePlannedMeal).toHaveBeenCalledOnce());
        expect(api.undoPlannedCopy).not.toHaveBeenCalled();

        deleted();
        await Promise.all([deleting, restoring]);
        expect(api.undoPlannedCopy).toHaveBeenCalledWith([], [9]);
    });
});
