import type { ComputedRef, Ref } from "vue";
import { computed, getCurrentScope, onScopeDispose, reactive, ref, watch } from "vue";
import type { Router } from "vue-router";
import { useQueryClient } from "@tanstack/vue-query";
import { buildLoggingListQuery } from "../../composables/useLoggingRouteContext";
import type {
    ExerciseGroup,
    LoggedSetWithStatus,
} from "../../store/useWorkoutStore";
import { toast } from "~/composables/toast/useToast";
import { userKey } from "~/utils/userStorage";
import { useGlobalRestTimer } from "~/composables/useGlobalRestTimer";
import { useWebStorageJsonSync } from "~/composables/useWebStorageJsonSync";
import { newClientId } from "~/api/ids";
import { offsetToDate } from "~/api/workout/dates";
import {
    findFailedSetWrites,
    notesSavePending,
    useDeleteSet,
    useLogSet,
    useSaveExerciseNotes,
    useSetIntents,
    useUpdateSet,
} from "~/api/workout/queries";
import { deriveSetRows, planSetRetry, type SetFields } from "~/api/workout/setsCache";
import { initialWeight } from "../domain/loggedSetDefaults";
import { initialReps, setBeforeDraft } from "../domain/initialReps";
import {
    canonicalPlates,
    loadFromPlates,
    plateConfigFor,
    type PlateConfig,
    type PlateCounts,
    platesForWeight,
    plateSetupText,
    platesOfSet,
    toPlateSetup,
    weightStepFor,
} from "../domain/plates";
import { getWeightProgression, type WeightProgression } from "../domain/weightProgression";
import { waitForPendingSets as waitForRows, type PendingSetsResult } from "./waitForPendingSets";
import type { SetSide } from "~/types/workout";
import { sideStarts } from "../domain/sideStarts";
import {
    carriedSideWeight,
    defaultFirstSide,
    hasSides,
    isOpen,
    nextPairNumber,
    nextSide,
    openPairFor,
    otherSide,
    pairIdOf,
    pairIndexOfRow,
    pairSets,
    setsForProgression,
} from "../domain/unilateral";

type StoredDraft = {
    weight: number;
    reps: number;
    plates: PlateCounts;
    notes: string;
    dirty: boolean;
    editingSetIndex: number | null;
};

/** Plain shape for templates (refs unwrapped via reactive session object). */
export type ExerciseLoggingSessionViewModel = {
    exerciseGroup: ExerciseGroup | null;
    /** Set number being logged or edited. Unilateral: a set number is a left + right pair. */
    currentSetNumber: number;
    /** Logged one side at a time: the exercise's setting, or today's sets already have sides. */
    unilateral: boolean;
    /** Side of the next log (or of the set being edited); null when bilateral. */
    currentSide: SetSide | null;
    /** Pick the side: the first side before set 1, a correction later, or a fix while editing. */
    setSide: (side: SetSide) => void;
    /** Derived from the query cache + pending/failed set mutations; never a local copy. */
    loggedSets: LoggedSetWithStatus[];
    currentWeight: number;
    currentReps: number;
    /** Plates for the next set (plate-loaded exercises; {} otherwise). */
    currentPlates: PlateCounts;
    /** Base weight and per-side/total, null when the exercise isn't plate-loaded. */
    plateConfig: PlateConfig | null;
    notes: string;
    weightProgression: WeightProgression | null;
    /** The draft's side (bilateral: the exercise) has a set today, so the go up / stay choice is closed. */
    draftSideStarted: boolean;
    editingSetIndex: number | null;
    /** The user's weight step for the exercise, else 5 lb. */
    weightIncrement: number;
    stepWeight: (direction: "plus" | "minus") => void;
    stepReps: (direction: "plus" | "minus") => void;
    commitWeightFromInput: (value: number) => void;
    commitRepsFromInput: (value: number) => void;
    addNextSet: () => boolean;
    finishLogging: () => boolean;
    /** Settles when no set is pending or one fails; "cancelled" once any of `signals` aborts or the session is gone. */
    waitForPendingSets: (...signals: AbortSignal[]) => Promise<PendingSetsResult>;
    retrySet: (setIndex: number) => void;
    retryUnsaved: () => void;
    /** Delete the given sets that haven't saved yet (failed or still saving); resolves once they're off the list. */
    discardUnsaved: (keys: readonly string[]) => Promise<void>;
    deleteSet: (setIndex: number) => void;
    editSet: (setIndex: number) => void;
    cancelEditingSet: () => void;
    goBackToList: () => void;
    /** Set the plates (plate-loaded exercises); the weight becomes what they make. */
    updatePlates: (plates: PlateCounts) => void;
    /** Before the first set: go up to the earned weight, or stay at last session's. Reversible. */
    chooseWeightProgression: (choice: "up" | "stay") => void;
};

/**
 * The lift → log → rest loop for one exercise. Sets are written per set and optimistically:
 * the row appears on tap, the rest clock starts on tap, and a failed save stays
 * in the list marked "Didn't save" with an inline retry. The only local state is the draft (weight,
 * reps, plates, notes, which set is being edited).
 */
export function useExerciseLoggingSession(options: {
    exerciseGroup: ComputedRef<ExerciseGroup | null>;
    logBlockId?: ComputedRef<number | null>;
    pending: Ref<boolean>;
    offset: ComputedRef<number>;
    router: Router;
}): ExerciseLoggingSessionViewModel {
    const { exerciseGroup, pending, offset, router } = options;
    const logBlockId = () => options.logBlockId?.value ?? null;
    const loggingRoute = () => ({
        name: "logging" as const,
        query: buildLoggingListQuery(offset.value),
    });

    const qc = useQueryClient();
    const logSet = useLogSet();
    const updateSet = useUpdateSet();
    const deleteSetMutation = useDeleteSet();
    const saveNotes = useSaveExerciseNotes();
    const intents = useSetIntents();

    /**
     * The day this page reads and writes. A computed over the route offset only, so it is fixed when
     * the page opens (it stays on that day past midnight, like the day query's key). Each action
     * copies it into its mutation variables, and the server reads it as its own local calendar day.
     */
    const date = computed(() => offsetToDate(offset.value));

    const currentWeight = ref(0);
    const currentReps = ref(0);
    const currentPlates = ref<PlateCounts>({});
    const weightProgression = ref<WeightProgression | null>(null);
    /** Each side's own opening weight when last session's sides differed (see `sideStarts`), else null. */
    const startsBySide = ref<ReturnType<typeof sideStarts>>(null);
    const editingSetIndex = ref<number | null>(null);

    const draftDirty = ref(false);
    /**
     * The next set's draft, put aside while a logged set is being edited (the edit takes over the
     * sliders), with the set it followed. Null when not editing, or after a reload mid-edit.
     */
    let parkedDraft: {
        weight: number;
        reps: number;
        plates: PlateCounts;
        dirty: boolean;
        chosenSide: SetSide | null;
        side: SetSide | null;
        anchor: string;
    } | null = null;
    const notes = ref("");
    const globalTimer = useGlobalRestTimer();
    const MAX_REPS = 50;

    const normalizeReps = (value: number) => {
        if (!Number.isFinite(value)) return 0;
        return Math.min(MAX_REPS, Math.max(0, Math.round(value)));
    };

    const exerciseIdentity = computed(() => {
        const group = exerciseGroup.value;
        return (
            group?.planned?.ID ??
            group?.logged?.exercise_id ??
            group?.logged?.exercise?.ID ??
            0
        );
    });

    const loggedSets = computed<LoggedSetWithStatus[]>(() =>
        deriveSetRows(exerciseGroup.value?.logged?.sets, intents.value, {
            date: date.value,
            exercise_id: exerciseIdentity.value,
            log_block_id: logBlockId(),
        }),
    );

    /* ---------- unilateral ---------- */
    const unilateral = computed(() => {
        const group = exerciseGroup.value;
        const flag = group?.planned?.unilateral ?? group?.logged?.exercise?.unilateral ?? false;
        return flag || hasSides(loggedSets.value);
    });
    /** A side picked by hand for the next log; cleared once it's logged. */
    const chosenSide = ref<SetSide | null>(null);
    /** Side of the set being edited (changeable, to fix a set logged on the wrong side). */
    const editingSide = ref<SetSide | null>(null);
    /** Side of the next log (the draft's), whether or not a logged set is being edited. */
    const draftSide = computed<SetSide | null>(() => {
        if (!unilateral.value) return null;
        return chosenSide.value ?? nextSide(loggedSets.value, defaultFirstSide(exerciseGroup.value?.previous?.sets));
    });
    const currentSide = computed<SetSide | null>(() =>
        unilateral.value && editingSetIndex.value != null ? editingSide.value : draftSide.value,
    );
    const setSide = (side: SetSide) => {
        if (!unilateral.value) return;
        if (editingSetIndex.value != null) {
            if (editingSide.value == null) return; // a bilateral set stays bilateral
            editingSide.value = side;
        } else {
            chosenSide.value = side;
            applyCarriedSideWeight();
            seedReps();
        }
    };

    const currentSetNumber = computed(() => {
        if (unilateral.value) {
            return editingSetIndex.value != null
                ? pairIndexOfRow(loggedSets.value, editingSetIndex.value) + 1
                : nextPairNumber(loggedSets.value);
        }
        return editingSetIndex.value != null
            ? editingSetIndex.value + 1
            : loggedSets.value.length + 1;
    });

    const exerciseDisplayName = computed(() => {
        const group = exerciseGroup.value;
        return group?.planned?.name ?? group?.logged?.exercise?.name ?? "";
    });

    const exercise = computed(() => exerciseGroup.value?.planned ?? exerciseGroup.value?.logged?.exercise ?? null);
    const plateConfig = computed(() => plateConfigFor(exercise.value));
    const weightIncrement = computed(() => weightStepFor(exercise.value));

    /**
     * Plate-loaded exercises: the weight is always what the plates make. A weight that comes from
     * elsewhere (history, the automatic increase, going back from it) is loaded heaviest first and
     * becomes the nearest weight the plates can make; plates that already make it stay. `keepPlates`:
     * the plates are given (a set's own), so only the weight follows.
     */
    const loadWeight = (keepPlates = false) => {
        const config = plateConfig.value;
        if (!config) return;
        const fits = keepPlates || loadFromPlates(config, currentPlates.value) === currentWeight.value;
        currentPlates.value = fits ? canonicalPlates(currentPlates.value) : platesForWeight(currentWeight.value, config).plates;
        currentWeight.value = loadFromPlates(config, currentPlates.value);
    };

    /** Take a set's plates into the draft, after its weight; a set without stored plates gets them
     *  worked out from its weight. */
    const takePlates = (plates: PlateCounts | null) => {
        currentPlates.value = plates ?? {};
        loadWeight(plates != null);
    };

    /** The plates for each weight of the go up / stay choice, worked out once when it's offered, so
     *  the toggle only swaps them. Null when there's no choice or the exercise isn't plate-loaded. */
    let choicePlates: Record<"up" | "stay", PlateCounts> | null = null;

    /**
     * Offer the automatic increase (null: none earned), as the plates can make it: a 2.5 lb step
     * needs 1.25 lb plates, so it's no increase at all. `lastPlates`: the plates last session ended
     * on, which "stay" goes back to. Returns the plates the draft opens with (going up), else
     * `lastPlates`.
     */
    const offerProgression = (p: WeightProgression | null, lastPlates: PlateCounts | null): PlateCounts | null => {
        const config = plateConfig.value;
        choicePlates = null;
        if (!p || !config) {
            weightProgression.value = p;
            return lastPlates;
        }
        const up = platesForWeight(p.nextWeight, config);
        if (!(up.load > p.previousWeight)) {
            weightProgression.value = null;
            return lastPlates;
        }
        const stay =
            lastPlates && loadFromPlates(config, lastPlates) === p.previousWeight
                ? canonicalPlates(lastPlates)
                : platesForWeight(p.previousWeight, config).plates;
        weightProgression.value = { ...p, nextWeight: up.load, increase: up.load - p.previousWeight };
        choicePlates = { up: up.plates, stay };
        return up.plates;
    };

    const setupForSave = (): Pick<SetFields, "weight_setup" | "plate_setup"> => {
        const config = plateConfig.value;
        if (!config) return { weight_setup: "", plate_setup: null };
        return {
            weight_setup: plateSetupText(config, currentPlates.value),
            plate_setup: toPlateSetup(config, currentPlates.value),
        };
    };

    const draftStorageKey = computed(
        () =>
            userKey(
                `gym-draft:v3:date:${date.value}:exercise:${exerciseIdentity.value}:block:${logBlockId() ?? ""}`,
            ) ?? "",
    );

    const draftStorage = useWebStorageJsonSync<StoredDraft>({
        storage: window.sessionStorage,
        key: draftStorageKey,
        watchSources: [
            currentWeight,
            currentReps,
            currentPlates,
            notes,
            draftDirty,
            editingSetIndex,
        ],
        getSnapshot: () => ({
            weight: currentWeight.value,
            reps: currentReps.value,
            plates: currentPlates.value,
            notes: notes.value,
            dirty: draftDirty.value,
            editingSetIndex: editingSetIndex.value,
        }),
        canPersist: () => exerciseIdentity.value !== 0,
        tryRestore: (parsed, { remove }) => {
            if (typeof parsed.weight !== "number") return false;
            if (parsed.dirty !== true) {
                remove();
                return false;
            }
            currentWeight.value = parsed.weight;
            currentReps.value = normalizeReps(parsed.reps ?? 0);
            currentPlates.value = canonicalPlates(parsed.plates && typeof parsed.plates === "object" ? parsed.plates : {});
            if (typeof parsed.notes === "string" && parsed.notes.length > 0) {
                notes.value = parsed.notes;
            }
            draftDirty.value = true;
            editingSetIndex.value =
                typeof parsed.editingSetIndex === "number" &&
                Number.isInteger(parsed.editingSetIndex) &&
                parsed.editingSetIndex >= 0
                    ? parsed.editingSetIndex
                    : null;
            return true;
        },
    });

    /** After an uneven pair the next side starts at its own weight (see `carriedSideWeight`). */
    const applyCarriedSideWeight = () => {
        const side = currentSide.value;
        const carried = side ? carriedSideWeight(loggedSets.value, side) : null;
        if (carried) {
            currentWeight.value = carried.weight;
            takePlates(carried.plates);
            return;
        }
        // A side with nothing logged today opens at its own weight from last session, when the
        // sides differed there (so the left starts where the left finished, not at the weaker right).
        const start = side ? startsBySide.value?.[side] : null;
        if (!side || !start || sideStartedToday(side)) return;
        const plates = offerProgression(start.progression, start.plates);
        currentWeight.value = weightProgression.value?.nextWeight ?? start.weight;
        takePlates(plates);
    };

    /** Has `side` (bilateral: anything) been logged today? Once it has, its weight is the draft's to carry. */
    const sideStartedToday = (side: SetSide | null) =>
        loggedSets.value.some((s) => side == null || s.side == null || s.side === side);
    /** The weight choice (go up / stay) is open until the draft's side has its first set. */
    const draftSideStarted = computed(() => sideStartedToday(currentSide.value));

    /**
     * Point the draft's reps at the next set's starting reps (see `initialReps`, the only reps rule):
     * the previous set on its side, else last session at the draft's weight, else 6. `rows`: this
     * session's rows when the cache hasn't caught up yet (a set just edited or deleted).
     */
    const seedReps = (rows: readonly LoggedSetWithStatus[] = loggedSets.value) => {
        if (editingSetIndex.value != null) return;
        currentReps.value = normalizeReps(
            initialReps(exerciseGroup.value?.previous?.sets, rows, currentSide.value, currentWeight.value),
        );
    };

    /** Fill the draft for a newly opened exercise. Cache updates afterwards (optimistic patches,
     *  reconciles, refetches) only change the rows, never the draft. */
    const initializeExercise = () => {
        const group = exerciseGroup.value;
        if (!group) return;

        notes.value = group.logged?.notes ?? group.previous?.notes ?? "";
        editingSetIndex.value = null;
        editingSide.value = null;
        chosenSide.value = null;
        parkedDraft = null;

        // Unilateral history counts one set per pair (its weaker side) for the weight; reps are
        // looked up per side (`seedReps`).
        const previousForProgression = setsForProgression(group.previous?.sets);
        const { weight, plates } = initialWeight(group.logged?.sets, previousForProgression);
        const earned =
            (group.logged?.sets?.length ?? 0) === 0
                ? getWeightProgression(previousForProgression, group.previous?.exercise?.rep_rollover, weightIncrement.value)
                : null;
        const openingPlates = offerProgression(earned, plates);
        // No history: a plate-loaded lift starts on the empty bar, the least it can weigh.
        currentWeight.value = weightProgression.value?.nextWeight ?? (weight || (plateConfig.value?.base ?? 0));
        takePlates(openingPlates);
        // Kept even with sets logged today, so a side not yet started after a reload mid-session still
        // opens at its own weight (applyCarriedSideWeight skips sides that already have a set today).
        startsBySide.value = sideStarts(group.previous?.sets, group.previous?.exercise?.rep_rollover, weightIncrement.value);
        applyCarriedSideWeight();
        seedReps();
        draftDirty.value = false;

        if (draftStorage.restore()) {
            // Coming back before set 1 with one of the two weights (go up / stay): keep the choice.
            const p = weightProgression.value;
            const stillChoosing =
                p != null && !draftSideStarted.value && [p.previousWeight, p.nextWeight].includes(currentWeight.value);
            if (!stillChoosing) weightProgression.value = null;
            if (editingSetIndex.value != null && !loggedSets.value[editingSetIndex.value]) {
                editingSetIndex.value = null;
            }
            if (editingSetIndex.value != null) editingSide.value = loggedSets.value[editingSetIndex.value]?.side ?? null;
        }
        draftStorage.setSaveEnabled(true);
    };

    // Initialise once per (day, exercise), not on every cache change.
    const sessionKey = computed(() =>
        pending.value || !exerciseGroup.value
            ? null
            : `${date.value}:${exerciseIdentity.value}`,
    );
    watch(
        sessionKey,
        (key) => {
            if (key) initializeExercise();
        },
        { immediate: true },
    );

    /** The set the draft follows (see `setBeforeDraft`): its key and reps, "" for a side's set 1. */
    const anchorOf = (rows: readonly LoggedSetWithStatus[], side: SetSide | null) => {
        const before = setBeforeDraft(rows, side);
        return before ? `${before.key}:${before.reps}` : "";
    };
    const draftAnchor = computed(() => anchorOf(loggedSets.value, draftSide.value));
    // The draft follows the set before it: when that set changes (edited, deleted, a new one logged)
    // or the next side does (a log lands, a delete, a side picked by hand), re-seed the reps, even
    // over reps changed by hand. Refetches that leave that set as it was don't touch the draft, and
    // neither does starting or ending an edit (see `parkedDraft`).
    // Unilateral: a new side also starts at its own weight if the last pair was uneven.
    watch([draftSide, draftAnchor], ([side], [sideBefore]) => {
        if (editingSetIndex.value != null || sessionKey.value == null) return;
        if (side !== sideBefore) applyCarriedSideWeight();
        seedReps();
    });

    // An exercise added from the list opens before its history is in the cache (it arrives when
    // the day refetches after the add). Fill the draft again then, unless logging has started.
    watch(
        () => exerciseGroup.value?.previous,
        (previous, before) => {
            if (!previous || before || sessionKey.value == null) return;
            if (draftDirty.value || editingSetIndex.value != null || loggedSets.value.length > 0) return;
            initializeExercise();
        },
    );

    /**
     * Save the notes when they differ from the cached exercise's (no-op otherwise). `afterSet`: a set
     * was just logged, so the save may go out even though the cache doesn't show a logged exercise
     * yet (the create's patch lands a tick later). It queues behind that create in the exercise's
     * scope, and reads the saved exercise when it is sent.
     */
    const syncNotes = (day: string, exerciseId: number, afterSet = false) => {
        const saved = exerciseGroup.value?.logged?.notes ?? "";
        const vars = { date: day, exercise_id: exerciseId, log_block_id: logBlockId(), notes: notes.value };
        if (notes.value === saved || notesSavePending(qc, vars)) return;
        // Without a logged exercise there is nothing to attach notes to yet; the first set does it.
        if (!afterSet && !exerciseGroup.value?.logged && loggedSets.value.length === 0) return;
        saveNotes.mutate(vars);
    };

    /**
     * Change the weight. On a side's first set (bilateral: set 1) the reps follow last session at
     * that weight (`initialReps`). Later sets follow the set before them, not the weight, so a weight
     * change leaves the reps where they are; so does fixing a logged set.
     */
    const updateWeightAndDefaultReps = (value: number) => {
        if (value === currentWeight.value) return;
        draftDirty.value = true;
        currentWeight.value = value;
        loadWeight();
        if (setBeforeDraft(loggedSets.value, currentSide.value)) return;
        seedReps();
    };

    /**
     * Point the draft back at the next set after editing or deleting one. Editing an earlier set
     * leaves the draft as it was; when the set before the draft changed (or there is no parked
     * draft), it starts over: this session's last set's weight, and the reps of the set before it.
     * `rows`: the rows as they will be once the cache catches up (rows update a tick later); the
     * `draftAnchor` watch settles the rest.
     */
    const resumeFromLastSet = (rows: readonly LoggedSetWithStatus[] = loggedSets.value) => {
        const parked = parkedDraft;
        parkedDraft = null;
        if (parked) {
            chosenSide.value = parked.chosenSide;
            if (anchorOf(rows, parked.side) === parked.anchor) {
                currentWeight.value = parked.weight;
                currentReps.value = parked.reps;
                currentPlates.value = parked.plates;
                draftDirty.value = parked.dirty;
                return;
            }
        }
        const row = rows[rows.length - 1];
        if (row) {
            currentWeight.value = row.weight;
            takePlates(platesOfSet(row));
            applyCarriedSideWeight();
        }
        seedReps(rows);
    };


    const stepWeight = (direction: "plus" | "minus") => {
        if (direction === "plus") {
            updateWeightAndDefaultReps(
                (currentWeight.value || 0) + weightIncrement.value,
            );
        } else {
            updateWeightAndDefaultReps(
                Math.max(0, (currentWeight.value || 0) - weightIncrement.value),
            );
        }
    };

    const stepReps = (direction: "plus" | "minus") => {
        draftDirty.value = true;
        if (direction === "plus") {
            currentReps.value = normalizeReps((currentReps.value || 0) + 1);
        } else {
            currentReps.value = normalizeReps((currentReps.value || 0) - 1);
        }
    };

    const commitWeightFromInput = (value: number) => {
        updateWeightAndDefaultReps(value);
    };

    const commitRepsFromInput = (value: number) => {
        draftDirty.value = true;
        currentReps.value = normalizeReps(value);
    };

    /**
     * Log the next set, or save the set being edited. Returns at once: the row is in the list
     * before the request leaves, and the rest clock starts on tap (not on save).
     */
    const addNextSet = (): boolean => {
        const reps = normalizeReps(currentReps.value);
        currentReps.value = reps;
        if (reps <= 0) {
            toast.push("Enter reps before logging the set", "error");
            return false;
        }
        const exerciseId = exerciseIdentity.value;
        if (!exerciseId) return false;
        const day = date.value;
        const side = currentSide.value;
        const fields: SetFields = {
            weight: currentWeight.value,
            reps,
            ...setupForSave(),
            ...(side && { side }),
        };
        const rows = loggedSets.value;

        const editingIndex = editingSetIndex.value;
        if (editingIndex != null) {
            const row = rows[editingIndex];
            if (!row) return false;
            if (side && row.side && side !== row.side) {
                const pairs = pairSets(rows);
                const at = pairs.findIndex((p) => p.left?.index === editingIndex || p.right?.index === editingIndex);
                const other = pairs[at]?.[side]?.set;
                const before = pairs[at - 1];
                if (!other && before && isOpen(before) && !before[side]) {
                    // A lone side logged on the wrong side (Left twice): it completes the set before it.
                    fields.pair_id = pairIdOf(before);
                } else if (other) {
                    // Moving a side of a full pair swaps the pair's sides, so it stays a pair.
                    saveEditedSet(other, day, exerciseId, {
                        weight: other.weight,
                        reps: other.reps,
                        weight_setup: other.weight_setup,
                        plate_setup: other.plate_setup,
                        side: row.side,
                    });
                }
            }
            saveEditedSet(row, day, exerciseId, fields);
            // A fix to an earlier set isn't a new set: the rest clock keeps running.
        } else {
            const clientId = newClientId();
            const open = side ? openPairFor(rows, side) : undefined;
            // Both sides of a set number carry the first side's id (stored, so pairs survive deletes).
            const pairId = side ? ((open && pairIdOf(open)) ?? clientId) : null;
            logSet.mutate({
                client_id: clientId,
                date: day,
                exercise_id: exerciseId,
                log_block_id: logBlockId(),
                created_at: new Date().toISOString(),
                ...fields,
                ...(pairId && { pair_id: pairId }),
            });
            if (!side) {
                globalTimer.start(exerciseDisplayName.value);
            } else if (open) {
                // Second side: rest keeps counting from the first side.
                globalTimer.endSwitch(exerciseDisplayName.value);
            } else {
                globalTimer.start(exerciseDisplayName.value, otherSide(side));
            }
        }
        syncNotes(day, exerciseId, true);

        draftDirty.value = false;
        editingSetIndex.value = null;
        editingSide.value = null;
        chosenSide.value = null;
        // A new set leaves the draft at what was just logged. After fixing a set, go back to the next
        // set, with the edit applied (rows update a tick later).
        // (Unilateral: the `draftAnchor` watch moves the draft to the next side's reps and weight.)
        if (editingIndex != null) resumeFromLastSet(rows.map((r, i) => (i === editingIndex ? { ...r, ...fields } : r)));
        return true;
    };

    /**
     * Sets are saved as they're logged, so finishing only saves changed notes and drops the draft.
     * The slider position is never logged here. The caller decides where to go.
     */
    const finishLogging = (): boolean => {
        const rows = loggedSets.value;
        if (rows.length === 0) {
            toast.push("Log at least one set first", "error");
            return false;
        }
        const unsaved = rows.filter((r) => r.status === "error").length;
        if (unsaved > 0) {
            toast.push(
                unsaved === 1
                    ? "One set didn't save. Retry or delete it first."
                    : `${unsaved} sets didn't save. Retry or delete them first.`,
                "error",
            );
            return false;
        }

        editingSetIndex.value = null;
        if (exerciseIdentity.value) syncNotes(date.value, exerciseIdentity.value);
        draftDirty.value = false;
        draftStorage.clear();
        return true;
    };

    const disposed = new AbortController();
    if (getCurrentScope()) onScopeDispose(() => disposed.abort());
    const waitForPendingSets = (...signals: AbortSignal[]) => waitForRows(() => loggedSets.value, [disposed.signal, ...signals]);

    /** Re-send a failed row: its create (with the newest values) if that failed, else its edit. */
    const runRetry = (key: string, fields?: SetFields): boolean => {
        const plan = planSetRetry(findFailedSetWrites(qc, key), fields);
        if (plan?.kind === "create") {
            if (plan.dismissUpdate) updateSet.dismiss(plan.dismissUpdate);
            logSet.retry(plan.vars);
        } else if (plan?.kind === "update") {
            updateSet.retry(plan.vars);
        }
        return plan != null;
    };

    /**
     * Save an edit to any row. Saved or still being created: a PATCH by client_id, which waits in the
     * exercise's scope for the create (offline, both wait for the connection). Failed: re-send the
     * failed write with the new values instead, since an edit behind a failed create would fail too.
     */
    const saveEditedSet = (row: LoggedSetWithStatus, day: string, exerciseId: number, fields: SetFields) => {
        if (row.status === "error" && runRetry(row.key, fields)) return;
        updateSet.mutate({ client_id: row.key, date: day, exercise_id: exerciseId, log_block_id: logBlockId(), ...fields });
    };

    const retrySet = (setIndex: number) => {
        const row = loggedSets.value[setIndex];
        if (!row || row.status !== "error") return;
        runRetry(row.key);
    };

    const retryUnsaved = () => {
        for (const row of loggedSets.value) {
            if (row.status === "error") runRetry(row.key);
        }
    };

    const discardUnsaved = (keys: readonly string[]): Promise<void> => {
        const rows = loggedSets.value;
        const indices = rows.flatMap((row, i) => (keys.includes(row.key) && row.status !== "success" ? [i] : []));
        const gone = new Set(indices.map((i) => rows[i]!.key));
        for (const i of [...indices].reverse()) deleteSet(i);
        return new Promise((resolve) => {
            const stop = watch(
                () => loggedSets.value.some((row) => gone.has(row.key)),
                (shown) => {
                    if (shown) return;
                    queueMicrotask(() => stop());
                    resolve();
                },
                { immediate: true },
            );
        });
    };

    /**
     * Delete any row, saved or not. The server delete is idempotent (by client_id), so it is safe
     * even if a failed create did reach the server. `useDeleteSet` dismisses the row's failed writes
     * only once the delete succeeds: that also covers a create that fails while the delete waits
     * behind it, and a failed delete leaves an unsaved row marked "Didn't save".
     */
    const deleteSet = (setIndex: number) => {
        const rows = loggedSets.value;
        const row = rows[setIndex];
        const exerciseId = exerciseIdentity.value;
        if (!row || !exerciseId) return;
        // The only side of the open pair: the switch wait it started is over (the clock keeps counting).
        if (row.side) {
            const pairs = pairSets(rows);
            const last = pairs[pairs.length - 1];
            if (last && isOpen(last) && last[row.side]?.index === setIndex) {
                globalTimer.cancelSwitch(exerciseDisplayName.value);
            }
        }
        const wasEditing = editingSetIndex.value === setIndex;
        if (wasEditing) editingSetIndex.value = null;
        else if (editingSetIndex.value != null && editingSetIndex.value > setIndex) editingSetIndex.value--;
        deleteSetMutation.mutate({ client_id: row.key, date: date.value, exercise_id: exerciseId, log_block_id: logBlockId() });
        if (wasEditing) {
            // Leave the deleted set's values behind: go back to this session's last set, as on cancel.
            editingSide.value = null;
            draftDirty.value = false;
            resumeFromLastSet(rows.filter((_, i) => i !== setIndex));
        }
    };

    const editSet = (setIndex: number) => {
        const set = loggedSets.value[setIndex];
        if (!set) return;
        if (editingSetIndex.value == null) {
            parkedDraft = {
                weight: currentWeight.value,
                reps: currentReps.value,
                plates: currentPlates.value,
                dirty: draftDirty.value,
                chosenSide: chosenSide.value,
                side: draftSide.value,
                anchor: draftAnchor.value,
            };
        }

        currentWeight.value = set.weight;
        currentReps.value = normalizeReps(set.reps);
        takePlates(platesOfSet(set));
        draftDirty.value = true;

        editingSetIndex.value = setIndex;
        editingSide.value = set.side ?? null;
    };

    const cancelEditingSet = () => {
        if (editingSetIndex.value == null) return;
        editingSetIndex.value = null;
        editingSide.value = null;
        resumeFromLastSet();
    };

    const goBackToList = () => {
        router.push(loggingRoute());
    };

    const updatePlates = (plates: PlateCounts) => {
        const config = plateConfig.value;
        if (!config) return;
        currentPlates.value = canonicalPlates(plates);
        draftDirty.value = true;
        updateWeightAndDefaultReps(loadFromPlates(config, currentPlates.value));
    };

    // Keeps `weightProgression` so the choice can be flipped back until the first set is logged.
    const chooseWeightProgression = (choice: "up" | "stay") => {
        const p = weightProgression.value;
        if (!p || draftSideStarted.value) return;
        const plates = choicePlates?.[choice];
        if (plates) updatePlates(plates);
        else updateWeightAndDefaultReps(choice === "up" ? p.nextWeight : p.previousWeight);
    };

    return reactive({
        exerciseGroup,
        currentSetNumber,
        unilateral,
        currentSide,
        setSide,
        loggedSets,
        currentWeight,
        currentReps,
        currentPlates,
        plateConfig,
        notes,
        weightProgression,
        draftSideStarted,
        editingSetIndex,
        weightIncrement,
        stepWeight,
        stepReps,
        commitWeightFromInput,
        commitRepsFromInput,
        addNextSet,
        finishLogging,
        waitForPendingSets,
        retrySet,
        retryUnsaved,
        discardUnsaved,
        deleteSet,
        editSet,
        cancelEditingSet,
        goBackToList,
        updatePlates,
        chooseWeightProgression,
    }) as ExerciseLoggingSessionViewModel;
}
