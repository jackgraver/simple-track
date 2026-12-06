/**
 * The logging session against the real set hooks and a real QueryClient (HTTP mocked): repros for
 * the G2 review (rev-g2 #1-#3), where the bug only shows in how the session drives the hooks.
 */
import type { QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { computed, effectScope, nextTick, ref, shallowRef, type EffectScope } from "vue";
import type { Router } from "vue-router";

import { createQueryClient } from "~/api/queryClient";
import type { WorkoutLogsPreviousResponse } from "~/api/workout/api";
import { workoutKeys } from "~/api/workout/keys";
import { findGroup } from "~/api/workout/setsCache";
import type { Exercise, LoggedExercise, LoggedSet } from "~/types/workout";

const http = vi.hoisted(() => ({ apiGET: vi.fn(), apiPOST: vi.fn(), apiPATCH: vi.fn(), apiDELETE: vi.fn() }));
vi.mock("~/api/client", () => http);
const push = vi.hoisted(() => vi.fn());
vi.mock("~/composables/toast/useToast", () => ({ toast: { push } }));
const qcRef = vi.hoisted(() => ({ qc: null as unknown }));
vi.mock("@tanstack/vue-query", async (orig) => ({
    ...(await orig<typeof import("@tanstack/vue-query")>()),
    useQueryClient: () => qcRef.qc,
}));
vi.mock("~/composables/useGlobalRestTimer", () => ({ useGlobalRestTimer: () => ({ start: vi.fn(), endSwitch: vi.fn(), cancelSwitch: vi.fn() }) }));
vi.mock("~/composables/useWebStorageJsonSync", () => ({
    useWebStorageJsonSync: () => ({ restore: () => false, setSaveEnabled: vi.fn(), clear: vi.fn() }),
}));

import { useExerciseLoggingSession } from "./useExerciseLoggingSession";

const DATE = "2026-11-22";
const BENCH = 7;
const KEY = workoutKeys.days.day(DATE);

const exercise: Exercise = { ID: BENCH, name: "Bench", rep_rollover: 10, cues: "", load_type: "free_weights", created_at: "", updated_at: "" };
const set = (ID: number, client_id: string | null, reps = 8): LoggedSet => ({
    ID,
    client_id,
    logged_exercise_id: 77,
    weight: 100,
    reps,
    weight_setup: "",
    created_at: "t",
    updated_at: "t",
});
const logged = (sets: LoggedSet[], extra: Partial<LoggedExercise> = {}): LoggedExercise => ({
    ID: 77,
    workout_log_id: 3,
    exercise_id: BENCH,
    exercise,
    sets,
    notes: "",
    created_at: "",
    updated_at: "",
    ...extra,
});
function day(benchLogged?: LoggedExercise): WorkoutLogsPreviousResponse {
    return {
        day: { ID: 3 } as WorkoutLogsPreviousResponse["day"],
        planned_exercises: [{ planned: exercise, logged: benchLogged }],
        blocks: [],
    };
}
const deleteOk = { success: true, deleted: false, logged_exercise_id: 77, exercise_removed: false };

let qc: QueryClient;
let scope: EffectScope;
let unsubscribe: () => void;

function openSession(key = KEY, exerciseId = BENCH) {
    // The page reads the group from the day query; mirror the cache into a ref the same way.
    const group = shallowRef(findGroup(qc.getQueryData(key), exerciseId) ?? null);
    unsubscribe = qc.getQueryCache().subscribe(() => {
        group.value = findGroup(qc.getQueryData(key), exerciseId) ?? null;
    });
    return scope.run(() =>
        useExerciseLoggingSession({
            exerciseGroup: computed(() => group.value),
            pending: ref(false),
            offset: computed(() => 0),
            router: { push: vi.fn() } as unknown as Router,
        }),
    )!;
}

beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date(2026, 10, 22, 12, 0, 0));
    vi.clearAllMocks();
    http.apiGET.mockReset();
    http.apiPOST.mockReset();
    http.apiDELETE.mockReset();
    vi.stubGlobal("window", { sessionStorage: {}, localStorage: {} });
    qc = createQueryClient(vi.fn());
    qcRef.qc = qc;
    scope = effectScope();
});
afterEach(() => {
    unsubscribe?.();
    scope.stop();
    vi.unstubAllGlobals();
    vi.useRealTimers();
});

describe("deleting sets whose create failed", () => {
    it("#1: a pending set deleted before its create fails stays deleted", async () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0")])));
        http.apiPOST.mockRejectedValue(new Error("offline"));
        http.apiDELETE.mockResolvedValue(deleteOk);
        const s = openSession();

        expect(s.addNextSet()).toBe(true);
        await vi.advanceTimersByTimeAsync(0);
        expect(s.loggedSets.map((r) => r.status)).toEqual(["success", "pending"]);
        s.deleteSet(1); // tapped while the POST is still spinning

        await vi.advanceTimersByTimeAsync(10_000); // create fails (with retries), then the DELETE runs
        expect(http.apiDELETE).toHaveBeenCalledTimes(1);
        expect(s.loggedSets.map((r) => r.key)).toEqual(["s0"]);
        expect(s.finishLogging()).toBe(true);
    });

    it("#2: a failed delete of a never-saved row leaves it marked \"Didn't save\"", async () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0")])));
        http.apiPOST.mockRejectedValue(new Error("offline"));
        http.apiDELETE.mockRejectedValue(new Error("offline"));
        const s = openSession();

        s.addNextSet();
        await vi.advanceTimersByTimeAsync(10_000);
        expect(s.loggedSets[1]).toMatchObject({ status: "error", failed: "create" });

        s.deleteSet(1);
        await vi.advanceTimersByTimeAsync(0);
        expect(s.loggedSets.map((r) => r.key)).toEqual(["s0"]); // hidden while the delete runs
        await vi.advanceTimersByTimeAsync(10_000);

        expect(s.loggedSets[1]).toMatchObject({ status: "error", failed: "create", id: null });
        expect(s.finishLogging()).toBe(false);
    });

    it("a successful delete of a failed row clears it for good", async () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0")])));
        http.apiPOST.mockRejectedValue(new Error("offline"));
        http.apiDELETE.mockResolvedValue(deleteOk);
        const s = openSession();

        s.addNextSet();
        await vi.advanceTimersByTimeAsync(10_000);
        s.deleteSet(1);
        await vi.advanceTimersByTimeAsync(0);
        expect(s.loggedSets.map((r) => r.key)).toEqual(["s0"]);
        qc.setQueryData(KEY, day(logged([set(11, "s0")]))); // a later refetch
        expect(s.loggedSets.map((r) => r.key)).toEqual(["s0"]);
    });
});

describe("reps default for the next set", () => {
    it("follows the previous set of this session, not last session's reps", async () => {
        const lastSession = logged([set(1, "p0", 12), set(2, "p1", 12), set(3, "p2", 12)]);
        qc.setQueryData(KEY, {
            ...day(),
            planned_exercises: [{ planned: exercise, logged: undefined, previous: lastSession }],
        });
        http.apiPOST.mockRejectedValue(new Error("offline"));
        const s = openSession();

        s.commitRepsFromInput(8);
        expect(s.addNextSet()).toBe(true);
        expect(s.currentReps).toBe(8); // not 12 from last session's set 2
        s.commitRepsFromInput(7);
        expect(s.addNextSet()).toBe(true);
        expect(s.currentReps).toBe(7);
    });

    it("a weight change after the first set keeps this session's reps", () => {
        const lastSession = logged([set(1, "p0", 12), { ...set(2, "p1", 12), weight: 110 }]);
        qc.setQueryData(KEY, {
            ...day(logged([set(11, "s0", 7)])),
            planned_exercises: [{ planned: exercise, logged: logged([set(11, "s0", 7)]), previous: lastSession }],
        });
        const s = openSession();
        expect(s.currentReps).toBe(7);
        s.commitWeightFromInput(110); // last session did 12 at 110 for set 2
        expect(s.currentReps).toBe(7);
    });

    it("saving a fix to an earlier set goes back to the last set's weight and reps", () => {
        qc.setQueryData(KEY, day(logged([{ ...set(11, "s0", 10), weight: 90 }, set(12, "s1", 8)])));
        http.apiPATCH.mockReturnValue(new Promise(() => {}));
        const s = openSession();
        s.editSet(0);
        expect(s.currentWeight).toBe(90);
        s.commitRepsFromInput(9);
        expect(s.addNextSet()).toBe(true);
        expect(s.currentWeight).toBe(100);
        expect(s.currentReps).toBe(8);
    });
});

describe("the draft follows the set before it", () => {
    it("editing set N-1 moves the draft to its new reps, over reps changed by hand", () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0", 10), set(12, "s1", 8)])));
        http.apiPATCH.mockReturnValue(new Promise(() => {}));
        const s = openSession();
        expect(s.currentReps).toBe(8); // set 3 follows set 2, not set 1
        s.commitRepsFromInput(5);

        s.editSet(1);
        s.commitRepsFromInput(6);
        expect(s.addNextSet()).toBe(true);
        expect(s.currentReps).toBe(6);
    });

    it("editing an earlier set, or cancelling an edit, leaves the draft as it was", async () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0", 10), set(12, "s1", 8)])));
        http.apiPATCH.mockReturnValue(new Promise(() => {}));
        const s = openSession();
        s.commitWeightFromInput(102.5);
        s.commitRepsFromInput(5);

        s.editSet(0);
        expect(s.currentReps).toBe(10);
        s.commitRepsFromInput(9);
        expect(s.addNextSet()).toBe(true);
        await vi.advanceTimersByTimeAsync(0);
        expect(s.loggedSets[0]?.reps).toBe(9);
        expect(s.currentWeight).toBe(102.5);
        expect(s.currentReps).toBe(5);

        s.editSet(1);
        s.commitRepsFromInput(3);
        s.cancelEditingSet();
        expect(s.currentReps).toBe(5);
    });

    it("deleting an earlier set while editing it leaves the draft as it was", async () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0", 10), set(12, "s1", 8)])));
        http.apiDELETE.mockReturnValue(new Promise(() => {}));
        const s = openSession();
        s.commitRepsFromInput(5);
        s.editSet(0);
        s.deleteSet(0);
        await vi.advanceTimersByTimeAsync(0);
        expect(s.currentReps).toBe(5);
    });

    it("deleting set N-1 falls back to the new previous set", async () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0", 10), set(12, "s1", 8)])));
        http.apiDELETE.mockReturnValue(new Promise(() => {}));
        const s = openSession();
        s.commitRepsFromInput(5);

        s.deleteSet(1);
        await vi.advanceTimersByTimeAsync(0);
        expect(s.loggedSets.map((r) => r.key)).toEqual(["s0"]);
        expect(s.currentReps).toBe(10);
    });

    it("a refetch with the same rows leaves reps changed by hand alone", async () => {
        qc.setQueryData(KEY, day(logged([set(11, "s0", 10)])));
        const s = openSession();
        s.commitRepsFromInput(5);
        qc.setQueryData(KEY, day(logged([set(11, "s0", 10)])));
        await nextTick();
        expect(s.currentReps).toBe(5);
    });
});

describe("unilateral reps, per side", () => {
    const side = (ID: number, client_id: string, s: "left" | "right", reps: number, pair_id: string): LoggedSet => ({
        ...set(ID, client_id, reps),
        side: s,
        pair_id,
    });
    const uni = { ...exercise, unilateral: true };
    // Last session: L12 R10, then L11 R9 (collapsing to the weaker side would have seeded 10).
    const previous = logged([
        side(1, "p0", "left", 12, "p0"),
        side(2, "p1", "right", 10, "p0"),
        side(3, "p2", "left", 11, "p2"),
        side(4, "p3", "right", 9, "p2"),
    ]);
    const open = () => {
        qc.setQueryData(KEY, { ...day(), planned_exercises: [{ planned: uni, logged: undefined, previous }] });
        http.apiPOST.mockReturnValue(new Promise(() => {}));
        return openSession();
    };

    it("each side's set 1 reads last session's same side; set 2 follows that side's set 1", async () => {
        const s = open();
        expect(s.currentSide).toBe("left");
        expect(s.currentReps).toBe(12);

        s.setSide("right"); // picking a side re-seeds its reps
        expect(s.currentReps).toBe(10);
        s.setSide("left");
        expect(s.currentReps).toBe(12);

        s.commitRepsFromInput(11);
        s.addNextSet(); // left 1: 11
        await vi.advanceTimersByTimeAsync(0);
        expect(s.currentSide).toBe("right");
        expect(s.currentReps).toBe(10); // right set 1: last session's right, not left's 11

        s.commitRepsFromInput(7);
        s.addNextSet(); // right 1: 7
        await vi.advanceTimersByTimeAsync(0);
        expect(s.currentSide).toBe("left");
        expect(s.currentReps).toBe(11); // left 2 follows left 1

        s.addNextSet(); // left 2: 11
        await vi.advanceTimersByTimeAsync(0);
        expect(s.currentSide).toBe("right");
        expect(s.currentReps).toBe(7); // right 2 follows right 1
    });

    it("a weight change on a side's first set looks up that side at the new weight", async () => {
        const s = open();
        s.addNextSet(); // left 1 at 100 x 12
        await vi.advanceTimersByTimeAsync(0);
        expect(s.currentSide).toBe("right");
        s.commitWeightFromInput(110); // never used last time
        expect(s.currentReps).toBe(6);
        s.commitWeightFromInput(100);
        expect(s.currentReps).toBe(10);
    });

    it("history without sides starts each side at last session's weight and reps", () => {
        qc.setQueryData(KEY, {
            ...day(),
            planned_exercises: [{ planned: uni, logged: undefined, previous: logged([set(1, "p0", 9), set(2, "p1", 9)]) }],
        });
        const s = openSession();
        expect(s.currentWeight).toBe(100);
        expect(s.currentReps).toBe(9);
    });
});

describe("unilateral weight, per side", () => {
    const side = (ID: number, client_id: string, s: "left" | "right", weight: number, reps: number, pair_id: string): LoggedSet => ({
        ...set(ID, client_id, reps),
        weight,
        side: s,
        pair_id,
    });
    const uni = { ...exercise, unilateral: true };
    // Last session: L 30 / R 25, two sets, 8 reps each (under the rollover of 10).
    const uneven = (reps = 8) =>
        logged([
            side(1, "p0", "left", 30, reps, "p0"),
            side(2, "p1", "right", 25, reps, "p0"),
            side(3, "p2", "left", 30, reps, "p2"),
            side(4, "p3", "right", 25, reps, "p2"),
        ]);
    const open = (previous: LoggedExercise) => {
        qc.setQueryData(KEY, { ...day(), planned_exercises: [{ planned: uni, logged: undefined, previous }] });
        http.apiPOST.mockReturnValue(new Promise(() => {}));
        return openSession();
    };

    it("each side opens at its own weight from last session, not the weaker side's", async () => {
        const s = open(uneven());
        expect(s.currentSide).toBe("left");
        expect(s.currentWeight).toBe(30);

        s.addNextSet(); // left 1 at 30
        await vi.advanceTimersByTimeAsync(0);
        expect(s.currentSide).toBe("right");
        expect(s.currentWeight).toBe(25); // not left's 30

        s.addNextSet(); // right 1 at 25
        await vi.advanceTimersByTimeAsync(0);
        expect(s.currentSide).toBe("left");
        expect(s.currentWeight).toBe(30); // left 2: carried per side
    });

    it("picking the other side first opens it at its own weight", () => {
        const s = open(uneven());
        s.setSide("right");
        expect(s.currentWeight).toBe(25);
        s.setSide("left");
        expect(s.currentWeight).toBe(30);
    });

    it("each side's increase is earned and chosen separately", async () => {
        const s = open(uneven(10)); // every set hit the rollover on both sides
        expect(s.currentWeight).toBe(35);
        expect(s.weightProgression).toMatchObject({ previousWeight: 30, nextWeight: 35 });

        s.chooseWeightProgression("stay");
        expect(s.currentWeight).toBe(30);
        s.addNextSet(); // left 1 at 30
        await vi.advanceTimersByTimeAsync(0);

        expect(s.currentSide).toBe("right");
        expect(s.currentWeight).toBe(30); // right's own increase: 25 -> 30
        expect(s.weightProgression).toMatchObject({ previousWeight: 25, nextWeight: 30 });
        expect(s.draftSideStarted).toBe(false); // the choice is open again for the right side
        s.chooseWeightProgression("stay");
        expect(s.currentWeight).toBe(25);
    });

    it("reopened after one side's first set, the other side still opens at its own weight", () => {
        const today = logged([side(10, "t0", "left", 30, 8, "t0")]);
        qc.setQueryData(KEY, { ...day(), planned_exercises: [{ planned: uni, logged: today, previous: uneven() }] });
        const s = openSession();
        expect(s.currentSide).toBe("right");
        expect(s.currentWeight).toBe(25);
    });

    it("sides that finished at the same weight still start together", () => {
        const even = logged([side(1, "p0", "left", 30, 8, "p0"), side(2, "p1", "right", 30, 6, "p0")]);
        const s = open(even);
        expect(s.currentWeight).toBe(30);
        s.setSide("right");
        expect(s.currentWeight).toBe(30);
    });
});

describe("an exercise opened before its history is cached", () => {
    it("fills the draft from last session once the history arrives", async () => {
        qc.setQueryData(KEY, day(logged([])));
        const s = openSession();
        expect(s.currentWeight).toBe(0);

        const withHistory = day(logged([]));
        withHistory.planned_exercises![0]!.previous = logged([set(1, "p0", 6), set(2, "p1", 6)]);
        qc.setQueryData(KEY, withHistory);
        await nextTick();
        expect(s.currentWeight).toBe(100);
        expect(s.currentReps).toBe(6);
    });

    it("leaves the draft alone once the lifter has changed it", async () => {
        qc.setQueryData(KEY, day(logged([])));
        const s = openSession();
        s.commitRepsFromInput(5);

        const withHistory = day(logged([]));
        withHistory.planned_exercises![0]!.previous = logged([set(1, "p0", 6)]);
        qc.setQueryData(KEY, withHistory);
        await nextTick();
        expect(s.currentWeight).toBe(0);
        expect(s.currentReps).toBe(5);
    });
});

describe("weight progression choice", () => {
    // Last session: every set at 100 hit the rollover (10), so today opens at 105.
    const earned = () => {
        const d = day();
        d.planned_exercises![0].previous = logged([set(1, null, 10), set(2, null, 10)]);
        return d;
    };

    it("opens on the increase and flips between stay and go up before the first set", () => {
        qc.setQueryData(KEY, earned());
        const s = openSession();
        expect(s.currentWeight).toBe(105);
        expect(s.weightProgression).toMatchObject({ previousWeight: 100, nextWeight: 105 });

        s.chooseWeightProgression("stay");
        expect(s.currentWeight).toBe(100);
        expect(s.currentReps).toBe(10); // last session's reps at that weight
        expect(s.weightProgression).not.toBeNull(); // still reversible

        s.chooseWeightProgression("up");
        expect(s.currentWeight).toBe(105);
    });

    it("does nothing once a set is logged", async () => {
        qc.setQueryData(KEY, earned());
        http.apiPOST.mockReturnValue(new Promise(() => {}));
        const s = openSession();
        s.addNextSet();
        await vi.advanceTimersByTimeAsync(0);

        s.chooseWeightProgression("stay");
        expect(s.currentWeight).toBe(105);
    });
});

describe("waiting for pending sets before finishing", () => {
    // Its own day: earlier tests leave never-settling POSTs queued in the (module-level) scope of DATE.
    const WAIT_KEY = workoutKeys.days.day("2026-11-23");
    beforeEach(() => {
        vi.setSystemTime(new Date(2026, 10, 23, 12, 0, 0));
    });
    const seed = () => qc.setQueryData(WAIT_KEY, day(logged([set(11, "s0")])));
    const open = () => openSession(WAIT_KEY);
    const savedAfter = (ms: number) =>
        http.apiPOST.mockImplementation(async (_url: string, body: { client_id: string }) => {
            await new Promise((r) => setTimeout(r, ms));
            const saved = set(12, body.client_id);
            return { exercise: logged([set(11, "s0"), saved]), set: saved, created: true, first_set_of_day: false };
        });

    it("resolves \"saved\" at once when nothing is pending", async () => {
        seed();
        const s = open();
        await expect(s.waitForPendingSets()).resolves.toBe("saved");
    });

    it("resolves \"saved\" once the pending set saves", async () => {
        seed();
        savedAfter(500);
        const s = open();
        s.addNextSet();
        await vi.advanceTimersByTimeAsync(0);
        expect(s.loggedSets[1]?.status).toBe("pending");

        let result: string | undefined;
        void s.waitForPendingSets().then((r) => (result = r));
        await vi.advanceTimersByTimeAsync(400);
        expect(result).toBeUndefined();
        await vi.advanceTimersByTimeAsync(200);
        expect(result).toBe("saved");
        expect(s.finishLogging()).toBe(true);
    });

    it("waits as long as the set takes to save", async () => {
        seed();
        savedAfter(60_000);
        const s = open();
        s.addNextSet();
        let result: string | undefined;
        void s.waitForPendingSets().then((r) => (result = r));
        await vi.advanceTimersByTimeAsync(59_000);
        expect(result).toBeUndefined();
        await vi.advanceTimersByTimeAsync(1_000);
        expect(result).toBe("saved");
    });

    it("discardUnsaved deletes the given sets that haven't saved and keeps saved ones", async () => {
        seed();
        http.apiPOST.mockRejectedValue(new Error("offline"));
        http.apiDELETE.mockResolvedValue(deleteOk);
        const s = open();
        s.addNextSet();
        await vi.advanceTimersByTimeAsync(10_000);
        const failedKey = s.loggedSets[1]!.key;
        expect(s.loggedSets[1]?.status).toBe("error");

        let discarded = false;
        void s.discardUnsaved(["s0", failedKey]).then(() => (discarded = true));
        await vi.advanceTimersByTimeAsync(0);
        expect(discarded).toBe(true);
        expect(http.apiDELETE).toHaveBeenCalledTimes(1);
        expect(s.loggedSets.map((r) => r.key)).toEqual(["s0"]);
    });

    it("resolves \"failed\" when the pending set fails", async () => {
        seed();
        http.apiPOST.mockRejectedValue(new Error("offline"));
        const s = open();
        s.addNextSet();
        const wait = s.waitForPendingSets();
        await vi.advanceTimersByTimeAsync(10_000);
        await expect(wait).resolves.toBe("failed");
    });

    it("resolves \"failed\" at once when a set has already failed", async () => {
        seed();
        http.apiPOST.mockRejectedValue(new Error("offline"));
        const s = open();
        s.addNextSet();
        await vi.advanceTimersByTimeAsync(10_000);
        await expect(s.waitForPendingSets()).resolves.toBe("failed");
    });

    it("resolves \"cancelled\" when the session goes away mid-wait", async () => {
        seed();
        http.apiPOST.mockReturnValue(new Promise(() => {}));
        const s = open();
        s.addNextSet();
        const wait = s.waitForPendingSets();
        scope.stop();
        await expect(wait).resolves.toBe("cancelled");
        await expect(s.waitForPendingSets()).resolves.toBe("cancelled");
    });

    it("resolves \"cancelled\" when the caller's signal aborts", async () => {
        seed();
        http.apiPOST.mockReturnValue(new Promise(() => {}));
        const s = open();
        s.addNextSet();
        const wait = new AbortController();
        let result: string | undefined;
        void s.waitForPendingSets(wait.signal).then((r) => (result = r));
        await vi.advanceTimersByTimeAsync(10_000);
        expect(result).toBeUndefined();
        wait.abort();
        await vi.advanceTimersByTimeAsync(0);
        expect(result).toBe("cancelled");
        await expect(s.waitForPendingSets(wait.signal)).resolves.toBe("cancelled");
    });
});

describe("plates follow the weight", () => {
    // Its own id: the optimistic write scopes are module-global, and earlier tests leave the
    // bench's scope held by writes that never settle.
    const SQUAT = 8;
    const barbell: Exercise = { ...exercise, ID: SQUAT, name: "Squat", load_type: "plate_loaded_with_bar", rep_rollover: 10 };
    const lastTime = (weight: number, plates: Record<string, number> | null, weight_setup = ""): LoggedExercise =>
        logged(
            [1, 2, 3].map((n) => ({
                ...set(n, `p${n}`, 10),
                weight,
                weight_setup,
                plate_setup: plates ? { base: 45, mode: "per_side" as const, plates } : null,
            })),
            { exercise: barbell, exercise_id: SQUAT },
        );
    const openWith = (previous: LoggedExercise, planned: Exercise = barbell) => {
        qc.setQueryData(KEY, { ...day(), planned_exercises: [{ planned, previous }] });
        return openSession(KEY, SQUAT);
    };

    it("the automatic increase loads the new weight onto last time's plates, and staying takes it off", async () => {
        const s = openWith(lastTime(135, { 45: 1 }));
        await nextTick();
        expect(s.weightProgression?.nextWeight).toBe(140);
        expect(s.currentWeight).toBe(140);
        expect(s.currentPlates).toEqual({ 45: 1, 2.5: 1 });

        s.chooseWeightProgression("stay");
        expect(s.currentWeight).toBe(135);
        expect(s.currentPlates).toEqual({ 45: 1 });
    });

    it("works the plates out for sets logged before plates were stored", async () => {
        const s = openWith(lastTime(225, null, "free text"));
        await nextTick();
        expect(s.currentWeight).toBe(230);
        expect(s.currentPlates).toEqual({ 45: 2, 2.5: 1 });
    });

    it("uses the user's bar weight for the plates", async () => {
        const s = openWith(lastTime(135, null), { ...barbell, base_weight: 35 });
        await nextTick();
        expect(s.plateConfig).toEqual({ base: 35, mode: "per_side" });
        expect(s.currentWeight).toBe(140);
        expect(s.currentPlates).toEqual({ 45: 1, 5: 1, 2.5: 1 });
    });

    it("uses the user's weight step for the increase and +/-, and saves the plates with the set", async () => {
        http.apiPOST.mockImplementation(async (_url: string, body: LoggedSet & { client_id: string }) => {
            const saved = { ...set(11, body.client_id, body.reps), weight: body.weight, plate_setup: body.plate_setup };
            return {
                exercise: logged([saved], { exercise: barbell, exercise_id: SQUAT }),
                set: saved,
                created: true,
                first_set_of_day: false,
            };
        });
        const s = openWith(lastTime(135, { 45: 1 }), { ...barbell, weight_step: 10 });
        await nextTick();
        // A step of 10 goes up by 10 (5 a side) when the increase is earned...
        expect(s.weightProgression).toMatchObject({ previousWeight: 135, nextWeight: 145, increase: 10 });
        expect(s.currentPlates).toEqual({ 45: 1, 5: 1 });
        // ...and +/- step by 10 too.
        s.chooseWeightProgression("stay");
        expect(s.currentPlates).toEqual({ 45: 1 });
        expect(s.weightIncrement).toBe(10);
        s.stepWeight("plus");
        expect(s.currentWeight).toBe(145);
        expect(s.currentPlates).toEqual({ 45: 1, 5: 1 });

        expect(s.addNextSet()).toBe(true);
        expect(s.loggedSets[0]).toMatchObject({ weight: 145, plate_setup: { plates: { 45: 1, 5: 1 } } });
        await vi.advanceTimersByTimeAsync(0);
        expect(s.loggedSets[0]).toMatchObject({ weight: 145, plate_setup: { plates: { 45: 1, 5: 1 } } });
        expect(http.apiPOST).toHaveBeenCalledWith(
            "/workout/sets",
            expect.objectContaining({
                weight: 145,
                weight_setup: "45 + 5",
                plate_setup: { base: 45, mode: "per_side", plates: { 45: 1, 5: 1 } },
            }),
        );
    });

    it("the increase reloads the plates heaviest first", async () => {
        // 45 + 10 + 10 a side (175), +10: 45 + 25, not 45 + 10 + 10 + 5.
        const s = openWith(lastTime(175, { 45: 1, 10: 2 }), { ...barbell, weight_step: 10 });
        await nextTick();
        expect(s.currentWeight).toBe(185);
        expect(s.currentPlates).toEqual({ 45: 1, 25: 1 });
        // Staying keeps last time's weight, loaded the same way.
        s.chooseWeightProgression("stay");
        expect(s.currentPlates).toEqual({ 45: 1, 10: 2 });
        s.updatePlates({ 45: 1, 10: 2, 5: 1 });
        expect(s.currentPlates).toEqual({ 45: 1, 25: 1 });
    });

    it("the plates set the weight", async () => {
        const s = openWith(lastTime(135, { 45: 1 }));
        await nextTick();
        s.updatePlates({ 45: 1, 25: 1 });
        expect(s.currentWeight).toBe(185);
        expect(s.currentPlates).toEqual({ 45: 1, 25: 1 });
    });

    it("a weight the plates can't make becomes the nearest they can", async () => {
        // An old set at 137.5 (no stored plates), no increase earned.
        const previous = lastTime(137.5, null);
        previous.sets = previous.sets.map((x) => ({ ...x, reps: 5 }));
        const s = openWith(previous);
        await nextTick();
        expect(s.currentWeight).toBe(135);
        expect(s.currentPlates).toEqual({ 45: 1 });
    });

    it("an increase the plates can't make is no increase", async () => {
        // +2.5 total is 1.25 a side: there's no such plate.
        const s = openWith(lastTime(135, { 45: 1 }), { ...barbell, weight_step: 2.5 });
        await nextTick();
        expect(s.weightProgression).toBeNull();
        expect(s.currentWeight).toBe(135);
    });

    it("sends no plates for an exercise that isn't plate-loaded", async () => {
        http.apiPOST.mockImplementation(() => new Promise(() => {}));
        const SQUAT_STACK = 9;
        const stack: Exercise = { ...barbell, ID: SQUAT_STACK, load_type: "weight_stack" };
        qc.setQueryData(KEY, { ...day(), planned_exercises: [{ planned: stack, previous: logged([set(1, "q1", 10)], { exercise: stack, exercise_id: SQUAT_STACK }) }] });
        const s = openSession(KEY, SQUAT_STACK);
        await nextTick();
        expect(s.plateConfig).toBeNull();
        s.addNextSet();
        await vi.advanceTimersByTimeAsync(0);
        const body = http.apiPOST.mock.calls[0]![1];
        expect(body.weight_setup).toBe("");
        expect(body).not.toHaveProperty("plate_setup");
    });
});
