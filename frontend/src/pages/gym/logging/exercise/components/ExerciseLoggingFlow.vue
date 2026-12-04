<script setup lang="ts">
import { computed, defineAsyncComponent, h, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { dialogManager } from "~/composables/dialog/useDialog";
import { useOnline } from "~/api/online";
import { useGlobalRestTimer } from "~/composables/useGlobalRestTimer";
import { DEFAULT_EXERCISE_LOAD_TYPE, type ExerciseLoadType } from "~/types/workout";
import { ChartLine } from "lucide-vue-next";
import { Button, IconButton, SegmentedControl, Skeleton } from "~/shared/ui";
import type { SetSide } from "~/types/workout";
import { useWorkoutStore } from "../../store/useWorkoutStore";
import { useLoggingRouteContext } from "../../composables/useLoggingRouteContext";
import { formatSets } from "../../domain/formatSets";
import { findBlockExercise, parseBlockRef, parseExerciseIdParam } from "../domain/exerciseRouteGroup";
import { previousRepsForSetAtWeight } from "../domain/loggedSetDefaults";
import {
    formatExerciseWeightSetup,
    isPlateLoadedExercise,
    parseWeightSetup,
    type WeightSetupDialogResult,
} from "../domain/weightSetup";
import { overloadStatus, plannedSetCount, visibleMachineSettings } from "../domain/liveLogging";
import {
    completePairCount,
    hasSides,
    isOpen,
    pairSets,
    previousSideSet,
    defaultFirstSide,
    recommendedFirstSide,
    setsForProgression,
    sideLabel,
} from "../domain/unilateral";
import { useExerciseLoggingSession } from "../composables/useExerciseLoggingSession";
import { countUnsavedSets } from "../composables/waitForPendingSets";
import WeightSetupDialog from "../dialog/WeightSetupDialog.vue";
import WeightSheet, { type WeightSheetResult } from "../dialog/WeightSheet.vue";
import FirstSideDialog from "../dialog/FirstSideDialog.vue";
import FailedSetsDialog, { type FailedSetsDialogResult } from "../dialog/FailedSetsDialog.vue";
import { unsavedSets, unsavedSetsTitle } from "../domain/failedSets";
import LoggingHeader from "./LoggingHeader.vue";
import NumberSlider from "./NumberSlider.vue";
import RestClock from "./RestClock.vue";
import SetupPanel from "./SetupPanel.vue";
import TodayVsLastList from "./TodayVsLastList.vue";

// The chart (and chart.js, ~60KB compressed) only matters once the sheet opens: load it then.
// Same skeleton the panel shows while its data loads, after the same short delay.
const ExerciseProgressionChartPanel = defineAsyncComponent({
    loader: () => import("~/pages/gym/progression/ExerciseProgressionChartPanel.vue"),
    loadingComponent: () => h(Skeleton, { shape: "block", height: "16rem" }),
    delay: 150,
});

// One screen for the whole lift → log → rest loop (docs/projects/ui-overhaul/DECISIONS.md, 2026-11-21).
// Top to bottom: rest clock, weight + setup, the set just logged, reps slider, one primary action.
const route = useRoute();
const router = useRouter();
const { offset, goBackToLogging } = useLoggingRouteContext();
const store = useWorkoutStore(offset);
const { blocks, pending } = store;

const exerciseId = computed(() => parseExerciseIdParam(route));
const found = computed(() => {
    if (exerciseId.value == null || pending.value) return null;
    return findBlockExercise(blocks.value, exerciseId.value, parseBlockRef(route));
});
const exerciseGroup = computed(() => found.value?.group ?? null);
const logBlockId = computed(() => found.value?.block.id ?? null);
const session = useExerciseLoggingSession({ exerciseGroup, logBlockId, pending, offset, router });

/* ---------- exercise facts ---------- */
const exercise = computed(() => session.exerciseGroup?.planned ?? session.exerciseGroup?.logged?.exercise ?? null);
const exerciseName = computed(() => exercise.value?.name ?? "");
const cues = computed(() => exercise.value?.cues ?? "");
const machineSettings = computed(() => visibleMachineSettings(exercise.value?.machine_settings));
const previousSets = computed(() =>
    (session.exerciseGroup?.previous?.sets ?? []).map((set) => ({
        weight: set.weight,
        reps: set.reps,
        side: set.side ?? null,
        pair_id: set.pair_id ?? null,
        client_id: set.client_id ?? null,
    })),
);
// Unilateral sets count one per pair (its weaker side) for targets, overload and the verdict.
const previousForProgression = computed(() => setsForProgression(previousSets.value));
const repRollover = computed(() => {
    const g = session.exerciseGroup;
    const rollover = g?.planned?.rep_rollover ?? g?.logged?.exercise?.rep_rollover ?? g?.previous?.exercise?.rep_rollover;
    return typeof rollover === "number" && Number.isFinite(rollover) && rollover > 0 ? rollover : undefined;
});
const loadType = computed<ExerciseLoadType>(
    () => (exercise.value?.load_type ?? DEFAULT_EXERCISE_LOAD_TYPE) as ExerciseLoadType,
);
const plates = computed(() => {
    if (!isPlateLoadedExercise(loadType.value)) return null;
    const setup = session.currentWeightSetup.trim();
    if (!setup) return "";
    const parsed = parseWeightSetup(setup);
    if (!parsed.parsed) return setup;
    return formatExerciseWeightSetup(loadType.value, parsed.platesPerSide) || "No plates";
});

/* ---------- sets ---------- */
// Unilateral: complete left + right pairs. A pair with one side logged isn't done yet.
const loggedCount = computed(() =>
    session.unilateral ? completePairCount(session.loggedSets) : session.loggedSets.length,
);
/** One side of the latest set is logged and the other isn't yet. */
const pairOpen = computed(() => {
    if (!session.unilateral) return false;
    const pairs = pairSets(session.loggedSets);
    const last = pairs[pairs.length - 1];
    return !!last && isOpen(last);
});
const targetSets = computed(() => plannedSetCount(previousForProgression.value));
const plannedDone = computed(() => loggedCount.value >= targetSets.value && !pairOpen.value);
const editing = computed(() => session.editingSetIndex != null);
const overload = computed(() => overloadStatus(previousForProgression.value, repRollover.value, session.currentWeight));

/* ---------- reps slider ---------- */
const extraSetOpen = ref(false);
const showSlider = computed(() => editing.value || !plannedDone.value || extraSetOpen.value);
const previousRep = computed(() => {
    const side = session.currentSide;
    if (!side) return previousRepsForSetAtWeight(previousSets.value, session.currentSetNumber - 1, session.currentWeight);
    const lastTime = previousSideSet(previousSets.value, session.currentSetNumber - 1, side);
    return previousRepsForSetAtWeight(lastTime ? [lastTime] : [], 0, session.currentWeight);
});

/* ---------- side (unilateral) ---------- */
const sideOptions: { label: string; value: SetSide }[] = [
    { label: "Left", value: "left" },
    { label: "Right", value: "right" },
];
const sideSuffix = computed(() => (session.currentSide ? ` · ${sideLabel(session.currentSide)}` : ""));
// Only to fix a logged set's side: new sides just alternate.
const showSidePicker = computed(() => editing.value && session.currentSide != null);
const sliderMarkers = computed(() => {
    const markers: { value: number; label: string; color?: "orange"; labelPosition?: "bottom" }[] = [];
    if (previousRep.value != null) {
        markers.push({ value: previousRep.value, label: "Last time", color: "orange", labelPosition: "bottom" });
    }
    if (repRollover.value != null) markers.push({ value: repRollover.value, label: "Rollover" });
    return markers;
});

/* ---------- view ---------- */
// Expanded until the first set is logged; after that it is the one-line summary (tap opens the weight sheet).
const setupExpanded = computed(() => session.loggedSets.length === 0);
watch(exerciseId, () => {
    extraSetOpen.value = false;
});

const restTimer = useGlobalRestTimer();

/* ---------- first side (unilateral) ---------- */
// Asked on entering a unilateral exercise that has no sets yet, before anything can be logged. Asked
// once per visit: deleting every set later doesn't bring it back. ✕ or Esc backs out to the list.
const sideAskedFor = ref<string | null>(null);
const recommendedSide = computed(() => recommendedFirstSide(previousSets.value));
// No weaker side to recommend (no complete pair, or an even one): fall back to last session's first side.
const lastFirstSide = computed(() => (previousSets.value?.length ? defaultFirstSide(previousSets.value) : null));
const needsFirstSide = computed(
    () =>
        exerciseId.value != null &&
        session.unilateral &&
        session.loggedSets.length === 0 &&
        sideAskedFor.value !== String(exerciseId.value),
);
const askFirstSide = async () => {
    sideAskedFor.value = String(exerciseId.value);
    const side = await dialogManager.custom<SetSide>({
        title: "Please select starting side",
        component: FirstSideDialog,
        // A blocking question: a centred dialog on phones too, not the swipe-away bottom sheet.
        presentation: "dialog",
        componentProps: {
            side: recommendedSide.value ?? session.currentSide ?? "left",
            recommended: recommendedSide.value,
            lastTime: recommendedSide.value ? null : lastFirstSide.value,
        },
    });
    if (side == null) {
        goBackToLogging();
        return;
    }
    session.setSide(side);
};
watch(needsFirstSide, (need) => {
    if (need) void askFirstSide();
}, { immediate: true });

/* ---------- actions ---------- */
// No scrolling after a log: the clock is already at the top, and a jump on top of the setup card
// collapsing read as a flicker on the phone. No busy state either: the set appears on tap
// (optimistic, saved in the background; a failed save is marked in the list below).
const logSet = () => {
    cancelFinish();
    if (session.addNextSet()) extraSetOpen.value = false;
};

const editingRow = computed(() =>
    session.editingSetIndex != null ? session.loggedSets[session.editingSetIndex] : undefined,
);
/** Today's list shows paired cards (any set has a side), same rule as TodayVsLastList. */
const pairedView = computed(() => hasSides(session.loggedSets));
// Asks first, like the ✕ on the plain list (TodayVsLastList).
const deleteEditedSide = async () => {
    const index = session.editingSetIndex;
    const row = editingRow.value;
    if (index == null || !row) return;
    const ok = await dialogManager.confirm({
        title: row.side
            ? `Confirm Delete Set ${session.currentSetNumber} ${sideLabel(row.side)} Side`
            : `Confirm Delete Set ${session.currentSetNumber}`,
        confirmText: "Delete",
        cancelText: "Cancel",
        tone: "danger",
        buttonAlign: "center",
    });
    // The row may have moved while the dialog was open; delete only if it's still the one being edited.
    if (ok && session.editingSetIndex === index && editingRow.value === row) session.deleteSet(index);
};

// Tap a set in the list below to edit it with the slider; tap it again (or "Back to set N") to stop.
// No scrolling: starting or stopping can show/hide the slider above the list, so the page is shifted
// by the same amount and the tapped row stays under the finger (iOS Safari has no scroll anchoring).
const selectSet = (index: number, row?: HTMLElement) => {
    const before = row?.getBoundingClientRect().top;
    if (session.editingSetIndex === index) session.cancelEditingSet();
    else session.editSet(index);
    if (row && before != null) {
        void nextTick(() => {
            const shift = row.getBoundingClientRect().top - before;
            if (shift) window.scrollBy({ top: shift, behavior: "instant" });
        });
    }
};

const online = useOnline();
const finishing = ref(false);
const failedDialogOpen = ref(false);
let finishWait: AbortController | null = null;
let unmounted = false;
const waitingLabel = computed(() => (online.value ? "Saving…" : "Waiting for connection…"));
const finishLabel = computed(() => (finishing.value ? waitingLabel.value : `Finish ${exerciseName.value}`));
const finishEarlyLabel = computed(() => (finishing.value ? waitingLabel.value : "Finish early"));

// Back to the session list, where the next exercise is waiting. A unilateral's clock has been
// counting from its first side; finishing it restarts the rest from 0:00.
const completeFinish = () => {
    if (session.finishLogging()) {
        if (session.unilateral) restTimer.start(exerciseName.value);
        goBackToLogging();
    }
};

const openFailedDialog = async () => {
    const unsaved = unsavedSets(session.loggedSets);
    const keys = unsaved.map((s) => s.key);
    failedDialogOpen.value = true;
    const action = await dialogManager.custom<FailedSetsDialogResult>({
        title: unsavedSetsTitle(unsaved),
        component: FailedSetsDialog,
        componentProps: { rows: () => session.loggedSets, keys, retry: session.retryUnsaved },
    });
    if (!failedDialogOpen.value) return;
    failedDialogOpen.value = false;
    if (action === "discarded") {
        await session.discardUnsaved(keys);
        if (!unmounted && session.loggedSets.length > 0) void finish();
    } else if (action === "saved") void finish();
};

const cancelFinish = () => {
    finishWait?.abort();
    finishWait = null;
    finishing.value = false;
};

const finish = async () => {
    if (finishing.value || failedDialogOpen.value) return;
    const unsaved = countUnsavedSets(session.loggedSets);
    if (unsaved.failed === 0 && unsaved.pending > 0) {
        const wait = new AbortController();
        finishWait = wait;
        finishing.value = true;
        const result = await session.waitForPendingSets(wait.signal);
        if (wait.signal.aborted || result === "cancelled") return;
        finishWait = null;
        finishing.value = false;
    }
    if (countUnsavedSets(session.loggedSets).failed > 0) await openFailedDialog();
    else completeFinish();
};

watch([editing, extraSetOpen], ([isEditing, extraOpen]) => {
    if (isEditing || extraOpen) cancelFinish();
});

onBeforeUnmount(() => {
    unmounted = true;
    cancelFinish();
    if (!failedDialogOpen.value) return;
    failedDialogOpen.value = false;
    dialogManager.cancel();
});

const openPlatesDialog = async () => {
    const result = await dialogManager.custom<WeightSetupDialogResult>({
        title: "Plates",
        component: WeightSetupDialog,
        componentProps: {
            currentSetup: session.currentWeightSetup,
            targetWeightLbs: session.currentWeight,
            loadType: loadType.value,
        },
        wide: true,
    });
    if (result == null) return;
    session.updateWeightSetup(result.weightSetup);
    if (result.syncWeight) session.commitWeightFromInput(result.totalLbs);
};

// Today's weight is the automatic +5: the setup card offers "stay" vs "go up" until the first set.
// A weight typed in the sheet that's neither of the two ends the choice.
const progressionChoice = computed(() => {
    const p = session.weightProgression;
    if (!p || session.draftSideStarted) return null;
    return session.currentWeight === p.nextWeight || session.currentWeight === p.previousWeight ? p : null;
});

const openWeightSheet = async () => {
    const result = await dialogManager.custom<WeightSheetResult>({
        title: `Weight & setup · ${exerciseName.value}`,
        component: WeightSheet,
        componentProps: {
            weight: session.currentWeight,
            step: session.weightIncrement,
            overload: overload.value,
            plates: plates.value,
            machineSettings: machineSettings.value,
            cues: cues.value,
        },
    });
    if (result == null) return;
    session.commitWeightFromInput(result.weight);
    if (result.action === "plates") await openPlatesDialog();
};

const openProgression = () => {
    const id = exerciseId.value;
    if (id == null) return;
    void dialogManager.custom<void>({
        title: `${exerciseName.value} Progression`,
        component: ExerciseProgressionChartPanel,
        componentProps: { exerciseId: id, lastTimeSets: previousForProgression.value, initialRange: "6m" },
        wide: true,
    });
};
</script>

<template>
    <div class="flex w-full flex-col gap-7 pb-6">
        <LoggingHeader
            :title="exerciseName"
            :subtitle="
                editing
                    ? `Editing set ${session.currentSetNumber}${sideSuffix}`
                    : plannedDone
                      ? loggedCount > targetSets
                          ? `${loggedCount} sets · done`
                          : `${loggedCount} of ${targetSets} sets · done`
                      : `Set ${session.currentSetNumber} of ${targetSets}${sideSuffix}`
            "
            @back="goBackToLogging"
        >
            <template #right>
                <IconButton label="Progression chart" @click="openProgression"><ChartLine /></IconButton>
            </template>
        </LoggingHeader>

        <RestClock />

        <SetupPanel
            :expanded="setupExpanded"
            :weight="session.currentWeight"
            :overload="overload"
            :last-time="formatSets(previousSets)"
            :machine-settings="machineSettings"
            :plates="plates"
            :cues="cues"
            :progression="progressionChoice"
            @edit="openWeightSheet"
            @choose="session.chooseWeightProgression"
        />
        <!-- Unilateral, editing a logged side: fix which side it was. -->
        <section v-if="showSidePicker && session.currentSide" class="flex flex-col gap-1" aria-label="Side">
            <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Side</p>
            <SegmentedControl
                :model-value="session.currentSide"
                :options="sideOptions"
                label="Side"
                @update:model-value="session.setSide"
            />
        </section>

        <!-- Pinned above the tab bar so the reps slider and Log/Finish stay on screen on short phones. -->
        <div class="sticky bottom-at-tabbar z-raised -mx-4 -mb-2 flex flex-col gap-2 bg-canvas px-4 py-2 lg:static lg:mx-0 lg:mb-0 lg:gap-4 lg:p-0">
            <section v-if="showSlider" class="relative" aria-label="Reps">
                <!-- Sits in the empty space beside the big number (which is always centred), level with it. -->
                <p
                    class="absolute top-0 left-0 m-0 flex h-8 max-w-[calc(50%-4rem)] items-center text-xs leading-tight font-semibold tracking-wide uppercase"
                    :class="editing ? 'text-accent' : 'text-fg-muted'"
                >
                    {{ editing ? `Editing set ${session.currentSetNumber}${sideSuffix}` : "Reps" }}
                </p>
                <NumberSlider
                    label=""
                    :model-value="session.currentReps"
                    :markers="sliderMarkers"
                    integer-only
                    :max="50"
                    @update:model-value="session.commitRepsFromInput"
                />
            </section>
            <Button v-if="showSlider" variant="primary" size="lg" block @click="logSet">
                {{
                    editing
                        ? `Save Set ${session.currentSetNumber}${sideSuffix}`
                        : `Log Set ${session.currentSetNumber}${sideSuffix}`
                }}
            </Button>
            <!-- Phone, before the first set: the header only has the menu, so offer the way out of a wrong pick. -->
            <Button
                v-if="setupExpanded && !editing"
                variant="ghost"
                class="self-center lg:hidden"
                @click="goBackToLogging"
            >
                Pick a different exercise
            </Button>
            <Button
                v-if="plannedDone && !editing && !extraSetOpen"
                variant="primary"
                size="lg"
                block
                :loading="finishing"
                @click="finish"
            >
                {{ finishLabel }}
            </Button>
            <Button
                v-if="plannedDone && !editing && !extraSetOpen && !finishing"
                variant="ghost"
                class="self-center"
                @click="extraSetOpen = true"
            >
                + Add set {{ loggedCount + 1 }}
            </Button>
            <Button v-if="plannedDone && finishing" variant="ghost" class="self-center" @click="cancelFinish">
                Cancel
            </Button>
            <Button v-if="extraSetOpen && !editing" variant="ghost" class="self-center" @click="extraSetOpen = false">
                Cancel extra set
            </Button>
            <!-- The paired cards have no ✕: a side (or a bilateral set among them) is deleted from its edit mode. -->
            <Button v-if="editing && editingRow && pairedView" variant="danger" size="lg" block @click="deleteEditedSide">
                {{
                    editingRow.side
                        ? `Delete ${sideLabel(editingRow.side).toLowerCase()} side`
                        : `Delete set ${session.currentSetNumber}`
                }}
            </Button>
        </div>
        <div class="flex flex-col gap-7">
            <TodayVsLastList
                :sets="session.loggedSets"
                :previous="previousSets"
                :done="loggedCount"
                :editing-index="session.editingSetIndex"
                :target="targetSets"
                @select="selectSet"
                @delete="session.deleteSet"
                @retry="session.retrySet"
            />
            <div v-if="session.loggedSets.length > 0 && !plannedDone && !editing" class="flex justify-center gap-2">
                <Button variant="ghost" size="sm" :loading="finishing" @click="finish">
                    {{ finishEarlyLabel }}
                </Button>
                <Button v-if="finishing" variant="ghost" size="sm" @click="cancelFinish">Cancel</Button>
            </div>
        </div>
    </div>
</template>
