import type { QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { effectScope, type EffectScope } from "vue";

import { createQueryClient } from "~/api/queryClient";
import type { Exercise, LoggedExercise, WorkoutLogsPreviousResponse } from "~/api/workout/types";
import { workoutKeys } from "../keys";

const http = vi.hoisted(() => ({ apiGET: vi.fn(), apiPOST: vi.fn(), apiPATCH: vi.fn(), apiDELETE: vi.fn() }));
vi.mock("~/api/client", () => http);
const push = vi.hoisted(() => vi.fn());
vi.mock("~/composables/toast/useToast", () => ({ toast: { push } }));
const qcRef = vi.hoisted(() => ({ qc: null as unknown }));
vi.mock("@tanstack/vue-query", async (orig) => ({
    ...(await orig<typeof import("@tanstack/vue-query")>()),
    useQueryClient: () => qcRef.qc,
}));

import { useAddExerciseToWorkout, useRemoveExerciseFromWorkout, useSwitchWorkoutPlan } from "./day";
import { workoutQueries } from "../queries";
import { refreshToday } from "~/utils/today";

const DATE = "2026-11-22" as const;
const KEY = workoutKeys.days.day(DATE);
const ex = (ID: number): Exercise => ({ ID, name: `E${ID}`, rep_rollover: 10, cues: "" });
const lg = (exercise_id: number, ID = 90): LoggedExercise => ({
    ID,
    workout_log_id: 3,
    exercise_id,
    exercise: ex(exercise_id),
    sets: [],
    notes: "",
});
const day = (over: Partial<WorkoutLogsPreviousResponse> = {}): WorkoutLogsPreviousResponse => ({
    day: { ID: 3 } as WorkoutLogsPreviousResponse["day"],
    planned_exercises: [],
    blocks: [],
    ...over,
});
const get = () => qc.getQueryData<WorkoutLogsPreviousResponse>(KEY)!;
const flush = () => vi.advanceTimersByTimeAsync(0);
const flushRetries = () => vi.advanceTimersByTimeAsync(10_000);

function deferred<T>() {
    let resolve!: (v: T) => void;
    let reject!: (e: unknown) => void;
    const promise = new Promise<T>((res, rej) => {
        resolve = res;
        reject = rej;
    });
    return { promise, resolve, reject };
}

let qc: QueryClient;
let scope: EffectScope;
beforeEach(() => {
    vi.useFakeTimers();
    // DATE is "today" in these tests: the day offset sent to the API is computed from the clock,
    // so without pinning it the suite breaks the day after DATE.
    vi.setSystemTime(new Date(2026, 10, 22, 12, 0, 0));
    refreshToday();
    vi.clearAllMocks();
    qc = createQueryClient(vi.fn());
    qcRef.qc = qc;
    scope = effectScope();
});
afterEach(() => {
    scope.stop();
    vi.useRealTimers();
});

describe("useAddExerciseToWorkout", () => {
    it("shows the group at once, then swaps in the saved row", async () => {
        qc.setQueryData(KEY, day());
        const d = deferred<unknown>();
        http.apiPOST.mockReturnValue(d.promise);
        const m = scope.run(() => useAddExerciseToWorkout())!;
        m.mutate({ date: DATE, exerciseId: 5, exercise: ex(5) });
        await flush();
        expect(get().planned_exercises[0].logged).toMatchObject({ ID: 0, exercise_id: 5 });
        d.resolve({ exercise: lg(5, 91) });
        await flush();
        expect(get().planned_exercises[0].logged?.ID).toBe(91);
    });
    it("removes the group and toasts with Retry on failure", async () => {
        qc.setQueryData(KEY, day());
        http.apiPOST.mockRejectedValue(new Error("boom"));
        const m = scope.run(() => useAddExerciseToWorkout())!;
        m.mutate({ date: DATE, exerciseId: 5, exercise: ex(5) });
        await flush();
        expect(get().planned_exercises).toEqual([]);
        expect(push).toHaveBeenCalledWith(expect.any(String), "error", expect.objectContaining({ action: expect.anything() }));
    });
});

describe("useRemoveExerciseFromWorkout", () => {
    it("hides the group at once, restores it on failure", async () => {
        qc.setQueryData(KEY, day({ planned_exercises: [{ logged: lg(5) }] }));
        const d = deferred<unknown>();
        http.apiDELETE.mockReturnValue(d.promise);
        const m = scope.run(() => useRemoveExerciseFromWorkout())!;
        m.mutate({ date: DATE, exerciseId: 5 });
        await flush();
        expect(get().planned_exercises).toEqual([]);
        d.reject(new Error("boom"));
        await flushRetries();
        expect(get().planned_exercises).toEqual([{ logged: lg(5) }]);
    });
    it("treats a 404 as success", async () => {
        qc.setQueryData(KEY, day({ planned_exercises: [{ logged: lg(5) }] }));
        const err = Object.assign(new Error("nf"), { isAxiosError: true, response: { status: 404 } });
        http.apiDELETE.mockRejectedValue(err);
        const m = scope.run(() => useRemoveExerciseFromWorkout())!;
        m.mutate({ date: DATE, exerciseId: 5 });
        await flush();
        expect(push).not.toHaveBeenCalled();
        expect(get().planned_exercises).toEqual([]);
    });
});

describe("useSwitchWorkoutPlan", () => {
    it("writes the response into the day and does not refetch it", async () => {
        qc.setQueryData(KEY, day());
        const spy = vi.spyOn(qc, "invalidateQueries");
        const res = day({ planned_exercises: [{ planned: ex(1) }] });
        http.apiPATCH.mockResolvedValue(res);
        const m = scope.run(() => useSwitchWorkoutPlan())!;
        await m.mutateAsync({ date: DATE, planIds: [4] });
        expect(get()).toEqual(res);
        expect(spy).not.toHaveBeenCalledWith(expect.objectContaining({ queryKey: KEY }));
    });
});

describe("review fixes (nfix)", () => {
    it("#2 switch plan with a sibling pending: the day is refetched once the sibling settles", async () => {
        qc.setQueryData(KEY, day());
        const sib = deferred<unknown>();
        http.apiPOST.mockReturnValue(sib.promise);
        const add = scope.run(() => useAddExerciseToWorkout())!;
        add.mutate({ date: DATE, exerciseId: 5, exercise: ex(5) });
        await flush();
        http.apiPATCH.mockResolvedValue(day({ planned_exercises: [{ planned: ex(1) }] }));
        const sw = scope.run(() => useSwitchWorkoutPlan())!;
        await sw.mutateAsync({ date: DATE, planIds: [4] });
        sib.resolve({ exercise: lg(5, 91) });
        await flush();
        // The add's reconcile wrote the day (clearing any stale flag); the deferred invalidate still lands.
        expect(qc.getQueryState(KEY)?.isInvalidated).toBe(true);
    });

    it("#3 switch plan cancels a day GET in flight so the old plan can't land on top", async () => {
        qc.setQueryData(KEY, day());
        const get$ = deferred<unknown>();
        http.apiGET.mockReturnValue(get$.promise);
        void qc.fetchQuery({ ...workoutQueries.day(DATE), staleTime: 0 }).catch(() => undefined);
        await flush();
        const res = day({ planned_exercises: [{ planned: ex(1) }] });
        http.apiPATCH.mockResolvedValue(res);
        const sw = scope.run(() => useSwitchWorkoutPlan())!;
        await sw.mutateAsync({ date: DATE, planIds: [4] });
        get$.resolve(day());
        await flush();
        expect(get()).toEqual(res);
    });

    it("#6 a failed plan switch toasts the server's message and leaves the day alone", async () => {
        qc.setQueryData(KEY, day());
        http.apiPATCH.mockRejectedValue(new Error("workout plan not found"));
        const sw = scope.run(() => useSwitchWorkoutPlan())!;
        await sw.mutateAsync({ date: DATE, planIds: [4] }).catch(() => undefined);
        expect(push).toHaveBeenCalledWith("workout plan not found", "error");
        expect(get()).toEqual(day());
    });

    it("#7 add then first set: the add's response keeps the pending set in the cache", async () => {
        qc.setQueryData(KEY, day());
        const add = deferred<unknown>();
        http.apiPOST.mockReturnValueOnce(add.promise);
        const m = scope.run(() => useAddExerciseToWorkout())!;
        m.mutate({ date: DATE, exerciseId: 5, exercise: ex(5) });
        await flush();
        // A pending sibling on the day (stands in for the first set create) that has patched the row.
        const sib = deferred<unknown>();
        http.apiPOST.mockReturnValueOnce(sib.promise);
        const other = scope.run(() => useAddExerciseToWorkout())!;
        other.mutate({ date: DATE, exerciseId: 6, exercise: ex(6) });
        await flush();
        const pendingSet = { ID: 0, client_id: "c1", reps: 5, weight: 100 } as unknown as LoggedExercise["sets"][number];
        qc.setQueryData<WorkoutLogsPreviousResponse>(KEY, (d) => ({
            ...d!,
            planned_exercises: d!.planned_exercises.map((g) => ({ ...g, logged: { ...g.logged!, sets: [pendingSet] } })),
        }));
        add.resolve({ exercise: lg(5, 91) });
        await flush();
        expect(get().planned_exercises[0].logged).toMatchObject({ ID: 91, sets: [pendingSet] });
    });
});
