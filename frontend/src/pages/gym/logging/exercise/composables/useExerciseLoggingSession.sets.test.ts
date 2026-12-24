/**
 * The logging session against the real set hooks and a real QueryClient (HTTP mocked): repros for
 * the G2 review (rev-g2 #1-#3), where the bug only shows in how the session drives the hooks.
 */
import type { QueryClient } from "@tanstack/vue-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { computed, effectScope, nextTick, ref, shallowRef, type EffectScope } from "vue";
import type { Router } from "vue-router";

import { createQueryClient } from "~/api/queryClient";
import type { Exercise, LoggedExercise, LoggedSet, WorkoutLogsPreviousResponse } from "~/api/workout/types";
import { workoutKeys } from "~/api/workout/keys";
import { findGroup } from "~/api/workout/cache/sets";
import { forgetUser, setUserStorageOwner } from "~/utils/userStorage";

const http = vi.hoisted(() => ({ apiGET: vi.fn(), apiPOST: vi.fn(), apiPATCH: vi.fn(), apiDELETE: vi.fn() }));
vi.mock("~/api/client", () => http);
const push = vi.hoisted(() => vi.fn());
vi.mock("~/composables/toast/useToast", () => ({ toast: { push } }));
const qcRef = vi.hoisted(() => ({ qc: null as unknown }));
vi.mock("@tanstack/vue-query", async (orig) => ({
    ...(await orig<typeof import("@tanstack/vue-query")>()),
    useQueryClient: () => qcRef.qc,
}));
const timer = vi.hoisted(() => ({ start: vi.fn(), endSwitch: vi.fn(), cancelSwitch: vi.fn() }));
vi.mock("~/composables/useGlobalRestTimer", () => ({ useGlobalRestTimer: () => timer }));

import { useExerciseLoggingSession } from "./useExerciseLoggingSession";

const DATE = "2026-11-22";
const BENCH = 7;
const KEY = workoutKeys.days.day(DATE);

const exercise: Exercise = { ID: BENCH, name: "Bench", rep_rollover: 10, cues: "", load_type: "free_weights" };
const set = (ID: number, client_id: string | null, reps = 8): LoggedSet => ({
    ID,
    client_id,
    logged_exercise_id: 77,
    weight: 100,
    reps,
    weight_setup: "",
    CreatedAt: "t",
});
const logged = (sets: LoggedSet[], extra: Partial<LoggedExercise> = {}): LoggedExercise => ({
    ID: 77,
    workout_log_id: 3,
    exercise_id: BENCH,
    exercise,
    sets,
    notes: "",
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
    http.apiPATCH.mockReset();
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

describe("discarding unsaved sets", () => {
    // Its own day: earlier tests leave never-settling POSTs queued in the (module-level) scope of DATE.
    const WAIT_KEY = workoutKeys.days.day("2026-11-23");
    beforeEach(() => {
        vi.setSystemTime(new Date(2026, 10, 23, 12, 0, 0));
    });
    const seed = () => qc.setQueryData(WAIT_KEY, day(logged([set(11, "s0")])));
    const open = () => openSession(WAIT_KEY);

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

// Own ids: earlier tests leave never-settling writes queued in the bench's (module-level) scope.
const PULLDOWN = 21;
const pulldown: Exercise = { ...exercise, ID: PULLDOWN, name: "Pulldown", unilateral: true };
const row: Exercise = { ...exercise, ID: 22, name: "Row" };

const sided = (client_id: string, side: "left" | "right", pair_id: string, weight = 100, reps = 8): LoggedSet => ({
    ...set(client_id.charCodeAt(0), client_id, reps),
    weight,
    side,
    pair_id,
});

/** Put the exercise in the cache with today's `sets`, behind an API that saves every write. */
function serve(ex: Exercise, sets: LoggedSet[]) {
    let stored = sets;
    let nextId = 500;
    const answer = () => logged(stored, { exercise: ex, exercise_id: ex.ID });
    const load = () =>
        qc.setQueryData(KEY, {
            ...day(),
            planned_exercises: [{ planned: ex, logged: stored.length ? answer() : undefined }],
        });
    load();
    http.apiPOST.mockImplementation(async (_url: string, body: LoggedSet) => {
        const saved = { ...body, ID: nextId++, logged_exercise_id: 77, CreatedAt: "t" };
        stored = [...stored, saved];
        return { exercise: answer(), set: saved, created: true, first_set_of_day: false };
    });
    http.apiPATCH.mockImplementation(async (url: string, body: Partial<LoggedSet>) => {
        stored = stored.map((x) => (url === `/workout/sets/${x.client_id}` ? { ...x, ...body } : x));
        return { exercise: answer(), set: stored.find((x) => url.endsWith(`/${x.client_id}`)) };
    });
    http.apiDELETE.mockImplementation(async (url: string) => {
        stored = stored.filter((x) => url !== `/workout/sets/${x.client_id}`);
        return { ...deleteOk, deleted: true, exercise_removed: stored.length === 0 };
    });
    return {
        /** The day as another device left it. */
        replace: (next: LoggedSet[]) => {
            stored = next;
            load();
        },
    };
}
const settle = () => vi.advanceTimersByTimeAsync(0);
const free = { weight_setup: "", plate_setup: null };
const NO_TIMER_CALLS = { start: [], endSwitch: [], cancelSwitch: [] };
const timerCalls = () => ({
    start: timer.start.mock.calls,
    endSwitch: timer.endSwitch.mock.calls,
    cancelSwitch: timer.cancelSwitch.mock.calls,
});

describe("moving a logged set to the other side", () => {
    it.each([
        { edited: 0, to: "right", key: "a", otherKey: "b", other: { weight: 90, reps: 6, side: "left" }, weight: 100 },
        { edited: 1, to: "left", key: "b", otherKey: "a", other: { weight: 100, reps: 8, side: "right" }, weight: 90 },
    ] as const)("full pair, set $key: the other row is saved first, on the freed side, keeping its values", async (c) => {
        serve(pulldown, [sided("a", "left", "a", 100, 8), sided("b", "right", "a", 90, 6)]);
        const s = openSession(KEY, PULLDOWN);
        s.editSet(c.edited);
        s.setSide(c.to);
        expect(s.currentSide).toBe(c.to);
        s.commitRepsFromInput(9);
        expect(s.addNextSet()).toBe(true);
        await settle();

        expect(http.apiPATCH.mock.calls).toStrictEqual([
            [`/workout/sets/${c.otherKey}`, { ...free, ...c.other }],
            [`/workout/sets/${c.key}`, { ...free, weight: c.weight, reps: 9, side: c.to }],
        ]);
        expect(s.loggedSets.map((r) => [r.key, r.side, r.pair_id])).toEqual([
            ["a", "right", "a"],
            ["b", "left", "a"],
        ]);
        expect(s.loggedSets[c.edited]).toMatchObject({ weight: c.weight, reps: 9 });
        expect(s.currentSetNumber).toBe(2); // still one pair
        expect(s.currentSide).toBe("right"); // set 2 starts on the side set 1 now starts with
        expect(http.apiPOST).not.toHaveBeenCalled();
        expect(timerCalls()).toEqual(NO_TIMER_CALLS);
    });

    it("full pair: each row keeps its own plates", async () => {
        const plates = (n: number) => ({ base: 45, mode: "per_side" as const, plates: { 45: n } });
        serve({ ...pulldown, load_type: "plate_loaded_with_bar" }, [
            { ...sided("a", "left", "a", 225), weight_setup: "45 x2", plate_setup: plates(2) },
            { ...sided("b", "right", "a", 135), weight_setup: "from b", plate_setup: plates(1) },
        ]);
        const s = openSession(KEY, PULLDOWN);
        s.editSet(0);
        s.setSide("right");
        s.addNextSet();
        await settle();
        expect(http.apiPATCH.mock.calls.map(([, body]) => body)).toEqual([
            { weight: 135, reps: 8, weight_setup: "from b", plate_setup: plates(1), side: "left" },
            expect.objectContaining({ weight: 225, reps: 8, plate_setup: plates(2), side: "right" }),
        ]);
    });

    it("a lone side logged twice on the same side completes the open pair before it", async () => {
        serve(pulldown, [sided("a", "left", "a"), sided("b", "left", "b", 90, 6)]);
        const s = openSession(KEY, PULLDOWN);
        expect(s.currentSetNumber).toBe(2);
        s.editSet(1);
        s.setSide("right");
        s.addNextSet();
        await settle();

        expect(http.apiPATCH.mock.calls).toStrictEqual([
            ["/workout/sets/b", { ...free, weight: 90, reps: 6, side: "right", pair_id: "a" }],
        ]);
        expect(s.loggedSets.map((r) => [r.side, r.pair_id])).toEqual([["left", "a"], ["right", "a"]]);
        expect(s.currentSetNumber).toBe(2);
        expect(s.currentSide).toBe("left");
        expect(timerCalls()).toEqual(NO_TIMER_CALLS);
    });

    it.each([
        { name: "it is the first set", before: [] },
        { name: "the pair before it is full", before: [sided("a", "left", "a"), sided("b", "right", "a")] },
        { name: "the pair before it already has that side", before: [sided("a", "right", "a")] },
        { name: "the set before it is bilateral", before: [set(1, "a")] },
    ])("a lone side only changes side when $name", async ({ before }) => {
        serve(pulldown, [...before, sided("z", "left", "z")]);
        const s = openSession(KEY, PULLDOWN);
        s.editSet(before.length);
        s.setSide("right");
        s.addNextSet();
        await settle();
        expect(http.apiPATCH.mock.calls).toStrictEqual([
            ["/workout/sets/z", { ...free, weight: 100, reps: 8, side: "right" }],
        ]);
        expect(s.loggedSets[before.length]).toMatchObject({ side: "right", pair_id: "z" });
    });

    it.each([0, 1, 2])("saving set %i on its own side sends one PATCH and no pair_id", async (index) => {
        const sets = [sided("a", "left", "a"), sided("b", "right", "a"), sided("c", "left", "c")];
        serve(pulldown, sets);
        const s = openSession(KEY, PULLDOWN);
        s.editSet(index);
        s.setSide("right");
        s.setSide("left");
        s.setSide(sets[index]!.side!);
        s.commitRepsFromInput(9);
        s.addNextSet();
        await settle();
        expect(http.apiPATCH.mock.calls).toStrictEqual([
            [`/workout/sets/${sets[index]!.client_id}`, { ...free, weight: 100, reps: 9, side: sets[index]!.side }],
        ]);
    });

    it("a bilateral set of a unilateral exercise stays bilateral", async () => {
        serve(pulldown, [set(1, "a")]);
        const s = openSession(KEY, PULLDOWN);
        s.editSet(0);
        s.setSide("right");
        expect(s.currentSide).toBeNull();
        s.addNextSet();
        await settle();
        expect(http.apiPATCH.mock.calls).toStrictEqual([["/workout/sets/a", { ...free, weight: 100, reps: 8 }]]);
        expect(s.currentSide).toBe("left"); // the ignored pick doesn't reach the draft
    });
});

describe("rest timer", () => {
    it("a bilateral set starts it", () => {
        serve(row, []);
        openSession(KEY, row.ID).addNextSet();
        expect(timerCalls()).toEqual({ ...NO_TIMER_CALLS, start: [["Row"]] });
    });

    it.each([
        ["left", "right"],
        ["right", "left"],
    ] as const)("%s first starts it waiting for %s, which then only ends the wait", async (first, second) => {
        serve(pulldown, []);
        const s = openSession(KEY, PULLDOWN);
        s.setSide(first);
        s.addNextSet();
        expect(timerCalls()).toEqual({ ...NO_TIMER_CALLS, start: [["Pulldown", second]] });
        await settle();

        timer.start.mockClear();
        expect(s.currentSide).toBe(second);
        s.addNextSet();
        expect(timerCalls()).toEqual({ ...NO_TIMER_CALLS, endSwitch: [["Pulldown"]] });
    });

    it("the same side twice starts it again", () => {
        serve(pulldown, [sided("a", "left", "a")]);
        const s = openSession(KEY, PULLDOWN);
        s.setSide("left");
        s.addNextSet();
        expect(timerCalls()).toEqual({ ...NO_TIMER_CALLS, start: [["Pulldown", "right"]] });
    });

    it("saving an edit leaves it alone", async () => {
        serve(pulldown, [sided("a", "left", "a")]);
        const s = openSession(KEY, PULLDOWN);
        s.editSet(0);
        s.commitRepsFromInput(9);
        s.addNextSet();
        await settle();
        expect(http.apiPATCH).toHaveBeenCalledTimes(1);
        expect(timerCalls()).toEqual(NO_TIMER_CALLS);
    });

    it("deleting the only side of the open last pair ends its wait", () => {
        serve(pulldown, [sided("a", "left", "a"), sided("b", "right", "a"), sided("c", "left", "c")]);
        openSession(KEY, PULLDOWN).deleteSet(2);
        expect(timerCalls()).toEqual({ ...NO_TIMER_CALLS, cancelSwitch: [["Pulldown"]] });
    });

    it.each([
        { name: "a side of an earlier full pair", sets: [sided("a", "left", "a"), sided("b", "right", "a"), sided("c", "left", "c")], at: 0 },
        { name: "an earlier open pair's side", sets: [sided("a", "left", "a"), sided("b", "left", "b")], at: 0 },
        { name: "a side of the last pair when it is full", sets: [sided("a", "left", "a"), sided("b", "right", "a")], at: 1 },
        { name: "a bilateral set", sets: [set(1, "a")], at: 0 },
    ])("deleting $name leaves it alone", async ({ sets, at }) => {
        serve(pulldown, sets);
        openSession(KEY, PULLDOWN).deleteSet(at);
        await settle();
        expect(http.apiDELETE.mock.calls).toEqual([[`/workout/sets/${sets[at]!.client_id}`]]);
        expect(timerCalls()).toEqual(NO_TIMER_CALLS);
    });
});

describe("pair_id of a new set", () => {
    const posted = () => http.apiPOST.mock.calls.map(([, body]) => body);

    it("the first side's own id, shared by the second side; the next pair gets its own", async () => {
        serve(pulldown, []);
        const s = openSession(KEY, PULLDOWN);
        for (let i = 0; i < 3; i++) {
            s.addNextSet();
            await settle();
        }
        const [first, second, third] = posted();
        expect([first.side, second.side, third.side]).toEqual(["left", "right", "left"]);
        expect(first.client_id).toEqual(expect.any(String));
        expect(first.pair_id).toBe(first.client_id);
        expect(second.client_id).not.toBe(first.client_id);
        expect(second.pair_id).toBe(first.client_id);
        expect(third.client_id).not.toBe(first.client_id);
        expect(third.pair_id).toBe(third.client_id);
    });

    it("a side deleted and logged again joins the pair it left, not the remaining row's own id", async () => {
        serve(pulldown, [sided("b", "right", "deleted")]);
        openSession(KEY, PULLDOWN).addNextSet();
        await settle();
        expect(posted()[0]).toMatchObject({ side: "left", pair_id: "deleted" });
    });

    it("a bilateral set has neither side nor pair_id", async () => {
        serve(row, []);
        openSession(KEY, row.ID).addNextSet();
        await settle();
        expect(http.apiPOST.mock.calls[0]![0]).toBe("/workout/sets");
        expect(posted()[0]).not.toHaveProperty("side");
        expect(posted()[0]).not.toHaveProperty("pair_id");
    });
});

describe("leaving edit mode", () => {
    const draftOf = (s: ReturnType<typeof openSession>) => ({
        editing: s.editingSetIndex,
        side: s.currentSide,
        weight: s.currentWeight,
        reps: s.currentReps,
        number: s.currentSetNumber,
    });
    // Set 3 is next, on the left; the lifter picks right, 80 x 5.
    const openWithHandPickedDraft = async () => {
        serve(pulldown, [
            sided("a", "left", "a", 100, 12),
            sided("b", "right", "a", 100, 11),
            sided("c", "left", "c", 100, 10),
            sided("d", "right", "c", 100, 9),
        ]);
        const s = openSession(KEY, PULLDOWN);
        expect(s.currentSide).toBe("left");
        s.setSide("right");
        await nextTick();
        s.commitWeightFromInput(80);
        s.commitRepsFromInput(5);
        return s;
    };
    const handPicked = { editing: null, side: "right", weight: 80, reps: 5, number: 3 };

    it("saving goes back to the draft and the side picked by hand", async () => {
        const s = await openWithHandPickedDraft();
        s.editSet(0);
        expect(draftOf(s)).toEqual({ editing: 0, side: "left", weight: 100, reps: 12, number: 1 });
        s.addNextSet();
        expect(draftOf(s)).toEqual(handPicked);
        await settle();
        expect(draftOf(s)).toEqual(handPicked);
    });

    it("cancelling goes back to the draft from before the first of several edits, and saves nothing", async () => {
        const s = await openWithHandPickedDraft();
        s.editSet(0);
        s.setSide("right");
        s.commitRepsFromInput(1);
        s.editSet(2);
        expect(draftOf(s)).toEqual({ editing: 2, side: "left", weight: 100, reps: 10, number: 2 });
        s.cancelEditingSet();
        expect(draftOf(s)).toEqual(handPicked);
        await settle();
        expect(draftOf(s)).toEqual(handPicked);
        expect(http.apiPATCH).not.toHaveBeenCalled();
    });

    it("cancelling when nothing is being edited does nothing", async () => {
        const s = await openWithHandPickedDraft();
        s.cancelEditingSet();
        expect(draftOf(s)).toEqual(handPicked);
    });

    it("deleting the edited set goes back to the draft", async () => {
        const s = await openWithHandPickedDraft();
        s.editSet(0);
        s.deleteSet(0);
        await settle();
        expect(s.loggedSets.map((r) => r.key)).toEqual(["b", "c", "d"]);
        expect(draftOf(s)).toEqual(handPicked);
    });

    it("deleting the edited set the draft follows starts the draft over, on the side picked by hand", async () => {
        const s = await openWithHandPickedDraft();
        s.editSet(3);
        s.deleteSet(3);
        await settle();
        expect(draftOf(s)).toEqual({ editing: null, side: "right", weight: 100, reps: 11, number: 2 });
    });

    it("a side that wasn't picked by hand follows the rows instead", async () => {
        serve(pulldown, [sided("a", "left", "a", 100, 12), sided("b", "right", "a", 100, 11)]);
        const s = openSession(KEY, PULLDOWN);
        expect(s.currentSide).toBe("left");
        s.editSet(1);
        s.deleteSet(1);
        await settle();
        expect(draftOf(s)).toMatchObject({ editing: null, side: "right", number: 1 });
    });

    it("logging a set clears the side picked by hand", async () => {
        const s = await openWithHandPickedDraft();
        s.addNextSet();
        await settle();
        expect(draftOf(s)).toMatchObject({ editing: null, side: "left", number: 3 });
    });

    it("deleting an earlier set keeps editing the same set, one index down", async () => {
        const s = await openWithHandPickedDraft();
        s.editSet(2);
        s.commitRepsFromInput(7);
        s.deleteSet(0);
        await settle();
        expect(draftOf(s)).toMatchObject({ editing: 1, side: "left", weight: 100, reps: 7 });

        s.addNextSet();
        await settle();
        expect(http.apiPATCH.mock.calls).toStrictEqual([
            ["/workout/sets/c", { ...free, weight: 100, reps: 7, side: "left" }],
        ]);
        expect(draftOf(s)).toEqual(handPicked);
    });

    it("deleting a later set doesn't move the edit", async () => {
        const s = await openWithHandPickedDraft();
        s.editSet(1);
        s.deleteSet(2);
        await settle();
        expect(draftOf(s)).toMatchObject({ editing: 1, side: "right", reps: 11 });
    });

    // Looks like a bug: the index isn't moved back up with the restored row.
    it("when deleting an earlier set fails, the edit is left on the set before the one being edited", async () => {
        serve(row, [set(1, "a"), set(2, "b"), set(3, "c")]);
        http.apiDELETE.mockRejectedValue(new Error("offline"));
        const s = openSession(KEY, row.ID);
        s.editSet(2);
        s.deleteSet(0);
        await vi.advanceTimersByTimeAsync(10_000);
        expect(s.loggedSets.map((r) => r.key)).toEqual(["a", "b", "c"]);
        expect(s.editingSetIndex).toBe(1);
        s.addNextSet();
        await settle();
        expect(http.apiPATCH.mock.calls.map(([url]) => url)).toEqual(["/workout/sets/b"]);
    });

    it("finishing drops the edit unsaved and leaves its weight and reps in the draft", async () => {
        const s = await openWithHandPickedDraft();
        s.editSet(0);
        s.commitRepsFromInput(3);
        expect(s.finishLogging()).toBe(true);
        await settle();
        expect(draftOf(s)).toEqual({ editing: null, side: "right", weight: 100, reps: 3, number: 3 });
        expect(http.apiPATCH).not.toHaveBeenCalled();
        expect(push).not.toHaveBeenCalled();
    });
});

describe("what can't be logged or finished", () => {
    it("0 reps: a toast and nothing sent, for a new set or an edit", async () => {
        serve(row, [set(1, "a")]);
        const s = openSession(KEY, row.ID);
        s.commitRepsFromInput(0);
        expect(s.addNextSet()).toBe(false);
        s.editSet(0);
        s.commitRepsFromInput(0);
        expect(s.addNextSet()).toBe(false);
        await settle();

        expect(push.mock.calls).toEqual([
            ["Enter reps before logging the set", "error"],
            ["Enter reps before logging the set", "error"],
        ]);
        expect(s.editingSetIndex).toBe(0);
        expect(http.apiPOST).not.toHaveBeenCalled();
        expect(http.apiPATCH).not.toHaveBeenCalled();
        expect(timerCalls()).toEqual(NO_TIMER_CALLS);
    });

    it.each([
        [51, 50],
        [50, 50],
        [7.5, 8],
        [7.4, 7],
        [0.4, 0],
        [-3, 0],
        [NaN, 0],
    ])("reps typed as %d become %d", (typed, reps) => {
        serve(row, []);
        const s = openSession(KEY, row.ID);
        s.commitRepsFromInput(typed);
        expect(s.currentReps).toBe(reps);
    });

    it("finishing with no sets", () => {
        serve(row, []);
        expect(openSession(KEY, row.ID).finishLogging()).toBe(false);
        expect(push.mock.calls).toEqual([["Log at least one set first", "error"]]);
    });

    it.each([
        [1, "One set didn't save. Retry or delete it first."],
        [2, "2 sets didn't save. Retry or delete them first."],
    ])("finishing with %i failed", async (failed, message) => {
        serve(row, [set(1, "a")]);
        http.apiPOST.mockRejectedValue(new Error("offline"));
        const s = openSession(KEY, row.ID);
        for (let i = 0; i < failed; i++) s.addNextSet();
        await vi.advanceTimersByTimeAsync(20_000);
        expect(s.loggedSets.filter((r) => r.status === "error")).toHaveLength(failed);

        push.mockClear();
        expect(s.finishLogging()).toBe(false);
        expect(push.mock.calls).toEqual([[message, "error"]]);
    });
});

describe("the draft after a reload", () => {
    const DRAFT = `st:u:1:gym-draft:v3:date:${DATE}:exercise:${PULLDOWN}:block:`;
    let session: Map<string, string>;
    const storage = (m: Map<string, string>) => ({
        getItem: (k: string) => m.get(k) ?? null,
        setItem: (k: string, v: string) => void m.set(k, v),
        removeItem: (k: string) => void m.delete(k),
    });
    const stored = () => JSON.parse(session.get(DRAFT) ?? "null");

    beforeEach(() => {
        session = new Map();
        vi.stubGlobal("window", {
            sessionStorage: storage(session),
            localStorage: storage(new Map([["st:owner", "1"]])),
        });
        setUserStorageOwner(1);
    });
    afterEach(() => forgetUser());

    const pairAndLeft = () => [
        sided("a", "left", "a", 100, 12),
        sided("b", "right", "a", 100, 11),
        sided("c", "left", "c", 100, 10),
    ];
    const reload = async () => {
        await nextTick();
        unsubscribe();
        scope.stop();
        scope = effectScope();
        return openSession(KEY, PULLDOWN);
    };

    it("mid-edit: the edit, its values and the set's side come back, and it saves to the same set", async () => {
        serve(pulldown, pairAndLeft());
        const before = openSession(KEY, PULLDOWN);
        before.editSet(0);
        before.commitWeightFromInput(95);
        before.commitRepsFromInput(6);

        const s = await reload();
        expect(s).toMatchObject({ editingSetIndex: 0, currentSide: "left", currentWeight: 95, currentReps: 6, currentSetNumber: 1 });
        s.addNextSet();
        await settle();
        expect(http.apiPATCH.mock.calls).toStrictEqual([
            ["/workout/sets/a", { ...free, weight: 95, reps: 6, side: "left" }],
        ]);
        expect(http.apiPOST).not.toHaveBeenCalled();
        expect(s).toMatchObject({ editingSetIndex: null, currentSide: "right", currentWeight: 100, currentReps: 11 });
    });

    it("mid-edit: a side changed but not saved goes back to the set's own", async () => {
        serve(pulldown, pairAndLeft());
        const before = openSession(KEY, PULLDOWN);
        before.editSet(0);
        before.setSide("right");
        expect(await reload()).toMatchObject({ editingSetIndex: 0, currentSide: "left" });
    });

    it("a set that is gone: edit mode ends, with the edit's values left in the draft", async () => {
        const server = serve(pulldown, pairAndLeft());
        const before = openSession(KEY, PULLDOWN);
        before.editSet(2);
        before.commitWeightFromInput(95);
        before.commitRepsFromInput(6);
        await nextTick();
        unsubscribe(); // the delete happens while the page is closed
        server.replace(pairAndLeft().slice(0, 2));

        const s = await reload();
        expect(s).toMatchObject({ editingSetIndex: null, currentSide: "left", currentWeight: 95, currentReps: 6, currentSetNumber: 2 });
        s.addNextSet();
        await settle();
        expect(http.apiPATCH).not.toHaveBeenCalled();
        expect(http.apiPOST).toHaveBeenCalledTimes(1);
    });

    it("cancelling after a reload starts the draft over from the logged sets", async () => {
        serve(pulldown, pairAndLeft());
        const before = openSession(KEY, PULLDOWN);
        before.commitWeightFromInput(80);
        before.commitRepsFromInput(5);
        before.editSet(0);

        const s = await reload();
        s.cancelEditingSet();
        expect(s).toMatchObject({ editingSetIndex: null, currentSide: "right", currentWeight: 100, currentReps: 11 });
        await nextTick();
        expect(stored()).toMatchObject({ editingSetIndex: null, dirty: true });
    });

    it.each([
        { touched: false, leave: "save" },
        { touched: true, leave: "save" },
        { touched: false, leave: "cancel" },
        { touched: true, leave: "cancel" },
        { touched: false, leave: "delete" },
        { touched: true, leave: "delete" },
    ])("draft changed before the edit: $touched; after $leave it is kept for a reload only if so", async ({ touched, leave }) => {
        serve(pulldown, pairAndLeft());
        const s = openSession(KEY, PULLDOWN);
        if (touched) s.commitRepsFromInput(5);
        s.editSet(0);
        await nextTick();
        expect(stored()).toMatchObject({ editingSetIndex: 0, dirty: true });
        if (leave === "save") s.addNextSet();
        else if (leave === "cancel") s.cancelEditingSet();
        else s.deleteSet(0);
        await settle();
        expect(stored()).toMatchObject({ editingSetIndex: null, dirty: touched, reps: touched ? 5 : 11 });
    });

    it("finishing mid-edit leaves nothing to restore", async () => {
        serve(pulldown, pairAndLeft());
        const before = openSession(KEY, PULLDOWN);
        before.editSet(0);
        before.commitRepsFromInput(3);
        await nextTick();
        expect(before.finishLogging()).toBe(true);
        expect(stored()).toBeNull();
        expect(await reload()).toMatchObject({ editingSetIndex: null, currentSide: "right", currentWeight: 100, currentReps: 11 });
    });
});
