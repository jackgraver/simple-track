import { QueryClient } from "@tanstack/vue-query";
import { AxiosError, type AxiosResponse } from "axios";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, type EffectScope } from "vue";

import { createQueryClient, queryClient as ownClient } from "~/api/queryClient";
import type { WeightHistory } from "./cache/weight";
import { trackingKeys } from "./keys";
import type { BodyWeightLog, GroceryItem, UserProfile, WaterLog, WaterSettings } from "./types";

const api = vi.hoisted(() => ({
    createGroceryItem: vi.fn(),
    completeGroceryItem: vi.fn(),
    saveWater: vi.fn(),
    deleteWater: vi.fn(),
    saveWaterSettings: vi.fn(),
    saveWeight: vi.fn(),
    deleteWeight: vi.fn(),
    saveProfile: vi.fn(),
}));
vi.mock("~/api/tracking/endpoints", () => api);
vi.mock("~/composables/toast/useToast", () => ({ toast: { push: vi.fn() } }));
const qcRef = vi.hoisted(() => ({ qc: null as unknown }));
vi.mock("@tanstack/vue-query", async (orig) => ({
    ...(await orig<typeof import("@tanstack/vue-query")>()),
    useQueryClient: () => qcRef.qc,
}));

import {
    useCompleteGroceryItem,
    useCreateGroceryItem,
    useDeleteWater,
    useDeleteWeight,
    useSaveActivityLevel,
    useSaveWater,
    useSaveWaterGoal,
    useSaveWaterUnit,
    useSaveWeight,
} from "./mutations";

const row = (ID: number, name: string, client_id?: string): GroceryItem => ({ ID, name, completed_at: null, client_id });
const flush = () => vi.advanceTimersByTimeAsync(0);

let qc: QueryClient;
let scope: EffectScope;
beforeEach(() => {
    vi.useFakeTimers();
    vi.clearAllMocks();
    qc = createQueryClient(vi.fn());
    qcRef.qc = qc;
    scope = effectScope();
    qc.setQueryData(trackingKeys.groceryItems, [row(1, "milk"), row(2, "eggs")]);
});
afterEach(() => {
    scope.stop();
    vi.useRealTimers();
});

describe("useCreateGroceryItem", () => {
    it("shows the row instantly and swaps in the server row", async () => {
        let resolve!: (r: GroceryItem) => void;
        api.createGroceryItem.mockReturnValue(new Promise((r) => (resolve = r)));
        const m = scope.run(() => useCreateGroceryItem())!;
        m.mutate({ client_id: "c1", name: "rice" });
        await flush();
        expect(qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.slice(-1)[0]).toMatchObject({ name: "rice", client_id: "c1" });
        expect(api.createGroceryItem).toHaveBeenCalledWith("rice", "c1");
        resolve(row(7, "rice", "c1"));
        await flush();
        const list = qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!;
        expect(list.filter((r) => r.client_id === "c1")).toEqual([row(7, "rice", "c1")]);
    });

    it("swaps in the server row by id when the listed row has no client_id", async () => {
        let resolve!: (r: GroceryItem) => void;
        api.createGroceryItem.mockReturnValue(new Promise((r) => (resolve = r)));
        const m = scope.run(() => useCreateGroceryItem())!;
        m.mutate({ client_id: "c1", name: "eggs" });
        await flush();
        qc.setQueryData(trackingKeys.groceryItems, [row(1, "milk"), row(2, "eggs")]);
        resolve(row(2, "eggs", "c1"));
        await flush();
        expect(qc.getQueryData(trackingKeys.groceryItems)).toEqual([row(1, "milk"), row(2, "eggs", "c1")]);
    });

    it("rolls back on failure", async () => {
        api.createGroceryItem.mockRejectedValue(new Error("boom"));
        const m = scope.run(() => useCreateGroceryItem())!;
        m.mutate({ client_id: "c1", name: "rice" });
        await vi.advanceTimersByTimeAsync(5000);
        expect(qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.map((r) => r.ID)).toEqual([1, 2]);
    });
});

describe("useCompleteGroceryItem", () => {
    it("removes the row now, invalidates list and suggestions on settle", async () => {
        api.completeGroceryItem.mockResolvedValue({ ...row(2, "eggs"), completed_at: "now" });
        const spy = vi.spyOn(qc, "invalidateQueries");
        const m = scope.run(() => useCompleteGroceryItem())!;
        m.mutate({ id: 2 });
        await flush();
        expect(qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.map((r) => r.ID)).toEqual([1]);
        await flush();
        const keys = spy.mock.calls.map((c) => (c[0] as { queryKey: unknown }).queryKey);
        expect(keys).toContainEqual(trackingKeys.groceryItems);
        expect(keys).toContainEqual(trackingKeys.grocerySuggestionsAll);
    });

    it("restores the row when the request fails", async () => {
        api.completeGroceryItem.mockRejectedValue(new Error("boom"));
        const m = scope.run(() => useCompleteGroceryItem())!;
        m.mutate({ id: 1 });
        await vi.advanceTimersByTimeAsync(5000);
        expect(qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.map((r) => r.ID)).toEqual([1, 2]);
    });

    it("a row ticked before its create returns is completed by client_id after the create", async () => {
        let resolveCreate!: (r: GroceryItem) => void;
        api.createGroceryItem.mockReturnValue(new Promise((r) => (resolveCreate = r)));
        api.completeGroceryItem.mockResolvedValue({ ...row(9, "rice", "c1"), completed_at: "now" });
        const create = scope.run(() => useCreateGroceryItem())!;
        const complete = scope.run(() => useCompleteGroceryItem())!;
        create.mutate({ client_id: "c1", name: "rice" });
        await flush();
        const temp = qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.find((r) => r.client_id === "c1")!;
        complete.mutate({ id: temp.ID, client_id: "c1" });
        await flush();
        expect(qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.map((r) => r.ID)).toEqual([1, 2]);
        expect(api.completeGroceryItem).not.toHaveBeenCalled();
        resolveCreate(row(9, "rice", "c1"));
        await flush();
        await flush();
        expect(api.completeGroceryItem).toHaveBeenCalledWith("c1");
        // The create's reconcile did not bring the ticked row back.
        expect(qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.map((r) => r.ID)).toEqual([1, 2]);
    });

    it("does not resurrect a row whose create failed", async () => {
        api.createGroceryItem.mockRejectedValue(new Error("boom"));
        api.completeGroceryItem.mockRejectedValue(new Error("not found"));
        const create = scope.run(() => useCreateGroceryItem())!;
        const complete = scope.run(() => useCompleteGroceryItem())!;
        create.mutate({ client_id: "c1", name: "rice" });
        await flush();
        const temp = qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.find((r) => r.client_id === "c1")!;
        complete.mutate({ id: temp.ID, client_id: "c1" });
        await vi.advanceTimersByTimeAsync(20_000);
        expect(qc.getQueryData<GroceryItem[]>(trackingKeys.groceryItems)!.map((r) => r.ID)).toEqual([1, 2]);
    });
});

describe("water", () => {
    const DATE = "2026-11-22" as const;
    const water = (ID: number, client_id?: string): WaterLog => ({ ID, date: DATE, amount_oz: 16, preset_id: null, client_id });
    const cached = () => qc.getQueryData<WaterLog[]>(trackingKeys.water(DATE))!;
    const add = { client_id: "c1", date: DATE, amountOz: 16 };
    beforeEach(() => {
        qc.setQueryData(trackingKeys.water(DATE), [water(1), water(2), water(3)]);
    });

    it("swaps in the server row, keeping the client_id the response lacks", async () => {
        let resolve!: (r: WaterLog) => void;
        api.saveWater.mockReturnValue(new Promise((r) => (resolve = r)));
        scope.run(() => useSaveWater())!.mutate(add);
        await flush();
        expect(cached()).toHaveLength(4);
        expect(cached()[3]).toMatchObject({ client_id: "c1", amount_oz: 16 });
        resolve(water(42));
        await flush();
        expect(cached()).toEqual([water(1), water(2), water(3), water(42, "c1")]);
    });

    it("a failed add removes only its own row", async () => {
        api.saveWater.mockRejectedValue(new Error("boom"));
        scope.run(() => useSaveWater())!.mutate(add);
        await vi.advanceTimersByTimeAsync(5000);
        expect(cached().map((r) => r.ID)).toEqual([1, 2, 3]);
    });

    it("a failed delete puts the entry back in place, keeping an entry added meanwhile", async () => {
        let reject!: (e: Error) => void;
        api.deleteWater.mockReturnValue(new Promise((_, r) => (reject = r)));
        api.saveWater.mockReturnValue(new Promise(() => {}));
        scope.run(() => useDeleteWater())!.mutate({ id: 2, date: DATE });
        await flush();
        expect(cached().map((r) => r.ID)).toEqual([1, 3]);
        scope.run(() => useSaveWater())!.mutate(add);
        await flush();
        reject(new Error("boom"));
        await flush();
        expect(cached().map((r) => r.client_id ?? r.ID)).toEqual([1, 2, 3, "c1"]);
    });
});

describe("water settings", () => {
    const key = trackingKeys.waterSettings;

    it("shows a new goal at once and puts the old one back when saving fails", async () => {
        qc.setQueryData(key, { goal_oz: 64, display_unit: "ml" });
        let reject!: (e: Error) => void;
        api.saveWaterSettings.mockRejectedValueOnce(Object.assign(new Error("x"), { status: 500 }));
        api.saveWaterSettings.mockReturnValueOnce(new Promise((_, r) => (reject = r)));
        const m = scope.run(() => useSaveWaterGoal())!;
        m.mutate(100);
        await flush();
        expect(api.saveWaterSettings).toHaveBeenCalledWith({ goal_oz: 100 });
        expect(qc.getQueryData<WaterSettings>(key)).toEqual({ goal_oz: 100, display_unit: "ml" });
        await vi.advanceTimersByTimeAsync(5_000);
        reject(new Error("still failing"));
        await flush();
        expect(qc.getQueryData<WaterSettings>(key)).toEqual({ goal_oz: 64, display_unit: "ml" });
    });

    it("saves the unit to your own settings while someone else's diet is shown", async () => {
        qc.setQueryData(key, { goal_oz: 90, display_unit: "oz" });
        ownClient.setQueryData(key, { goal_oz: 64, display_unit: "oz" });
        api.saveWaterSettings.mockResolvedValue({ goal_oz: 64, display_unit: "ml" });
        const m = scope.run(() => useSaveWaterUnit())!;
        m.mutate("ml");
        await flush();
        expect(ownClient.getQueryData<WaterSettings>(key)).toEqual({ goal_oz: 64, display_unit: "ml" });
        expect(qc.getQueryData<WaterSettings>(key)).toEqual({ goal_oz: 90, display_unit: "oz" });
        ownClient.clear();
    });
});

describe("useDeleteWeight", () => {
    const weight = (ID: number, date: BodyWeightLog["date"], weight_lbs = 180): BodyWeightLog => ({ ID, date, weight_lbs });
    const cached = () => qc.getQueryData<WeightHistory>(trackingKeys.weight)!;
    const logs = [weight(3, "2026-11-22"), { ...weight(2, "2026-11-21"), bmi: 24 }, weight(1, "2026-11-20")];
    const before: WeightHistory = { logs, first: "2026-11-20", latest: logs[0]!, spans: [{ from: "2026-11-01", to: "2026-11-23" }] };
    beforeEach(() => {
        qc.setQueryData(trackingKeys.weight, before);
    });

    it("removes the day now and puts it back, metrics included, when the request fails", async () => {
        let reject!: (e: Error) => void;
        api.deleteWeight.mockReturnValue(new Promise((_, r) => (reject = r)));
        scope.run(() => useDeleteWeight())!.mutate({ date: "2026-11-21" });
        await flush();
        expect(cached().logs.map((r) => r.ID)).toEqual([3, 1]);
        reject(new Error("boom"));
        await flush();
        expect(cached()).toEqual(before);
    });

    it("waits for the same day's save", async () => {
        let resolve!: (r: BodyWeightLog) => void;
        api.saveWeight.mockReturnValue(new Promise((r) => (resolve = r)));
        api.deleteWeight.mockResolvedValue(undefined);
        scope.run(() => useSaveWeight())!.mutate({ date: "2026-11-23", weightLbs: 179 });
        await flush();
        scope.run(() => useDeleteWeight())!.mutate({ date: "2026-11-23" });
        await flush();
        expect(api.deleteWeight).not.toHaveBeenCalled();
        resolve(weight(4, "2026-11-23", 179));
        await flush();
        expect(api.deleteWeight).toHaveBeenCalledWith("2026-11-23");
        expect(cached()).toEqual(before);
    });

    it("counts a day that is already gone as deleted", async () => {
        api.deleteWeight.mockRejectedValue(new AxiosError("gone", undefined, undefined, undefined, { status: 404 } as AxiosResponse));
        scope.run(() => useDeleteWeight())!.mutate({ date: "2026-11-21" });
        await flush();
        expect(cached().logs.map((r) => r.ID)).toEqual([3, 1]);
    });
});

describe("useSaveActivityLevel", () => {
    const profile: UserProfile = { ID: 1, height_in: 70, age: 30, sex: "male", activity_level: "sedentary" };
    const level = () => qc.getQueryData<UserProfile>(trackingKeys.profile)!.activity_level;
    const change = (m: ReturnType<typeof useSaveActivityLevel>, activity_level: UserProfile["activity_level"]) =>
        m.mutate({ height_in: 70, age: 30, sex: "male", activity_level });

    it("keeps the newer level when the earlier change fails, and refetches", async () => {
        qc.setQueryData(trackingKeys.profile, profile);
        const invalidate = vi.spyOn(qc, "invalidateQueries");
        let failFirst!: (e: Error) => void;
        api.saveProfile.mockReturnValueOnce(new Promise((_, reject) => (failFirst = reject)));
        api.saveProfile.mockRejectedValueOnce(new Error("down"));
        const m = scope.run(() => useSaveActivityLevel())!;
        change(m, "lightly_active");
        change(m, "very_active");
        await flush();
        expect(level()).toBe("very_active");
        expect(api.saveProfile).toHaveBeenCalledTimes(1);

        const onScreen: string[] = [];
        const stop = qc.getQueryCache().subscribe(() => onScreen.push(level()));
        failFirst(new Error("down"));
        await flush();
        stop();
        expect(api.saveProfile).toHaveBeenCalledTimes(2);
        expect(onScreen).not.toContain("sedentary");
        expect(invalidate).toHaveBeenCalledWith({ queryKey: trackingKeys.profile });
    });
});
