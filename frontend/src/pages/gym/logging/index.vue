<script setup lang="ts">
import { useWorkoutStore } from "./store/useWorkoutStore";
import ExerciseListView from "./components/ExerciseListView.vue";
import { useRoute, useRouter } from "vue-router";
import { computed } from "vue";
import type { Exercise } from "~/types/workout";
import { ErrorState, SkeletonList, useDelayedFlag } from "~/shared/ui";
import { useLoggingRouteContext } from "./composables/useLoggingRouteContext";
import { dialogManager } from "~/composables/dialog/useDialog";
import FinishWorkoutDialog from "./dialog/FinishWorkoutDialog.vue";
import { buildWorkoutSteps, isResolved, type WorkoutStep } from "./domain/workoutSteps";

const router = useRouter();
const route = useRoute();
const { offset } = useLoggingRouteContext();
const {
    log,
    plannedCardio,
    loggedCardio,
    plannedPreMobility,
    loggedPreMobility,
    plannedPostMobility,
    loggedPostMobility,
    pending,
    error,
    data,
    addExerciseToWorkout,
    removeExerciseFromLog,
    skippedSteps,
    completedAt,
    setStepsSkipped,
    completeDay,
    reopenDay,
    refetch,
} = useWorkoutStore(offset);

// Fast loads show nothing instead of flashing a skeleton.
const showSkeleton = useDelayedFlag(() => pending.value);

const workoutName = computed(() => data.value?.day?.workout_plan?.name || "");

const steps = computed(() =>
    buildWorkoutSteps({
        log: log.value,
        plannedCardio: plannedCardio.value,
        loggedCardio: loggedCardio.value,
        plannedPreMobility: plannedPreMobility.value,
        loggedPreMobility: loggedPreMobility.value,
        plannedPostMobility: plannedPostMobility.value,
        loggedPostMobility: loggedPostMobility.value,
        skippedSteps: skippedSteps.value,
    }),
);

const dateLabel = computed(() => {
    if (offset.value === 0) return "Today";
    if (offset.value === 1) return "Yesterday";
    const d = new Date();
    d.setDate(d.getDate() - offset.value);
    return d.toLocaleDateString(undefined, { weekday: "long", month: "short", day: "numeric" });
});

const selectStep = (step: WorkoutStep) => {
    if (step.kind === "lift" && step.exerciseIndex != null) selectExercise(step.exerciseIndex);
    else if (step.kind === "cardio") selectCardio();
    else if (step.kind === "warmup") selectPreMobility();
    else if (step.kind === "cooldown") selectPostMobility();
};

// Finish stamps the day done. Steps still undone are listed first and get marked skipped; nothing
// logged or skipped at all is just "Back to Gym", and a finished day only navigates.
const finish = async () => {
    const goHome = () => router.push({ name: "gym", query: route.query });
    if (completedAt.value || !steps.value.some(isResolved)) return goHome();
    const left = steps.value.filter((s) => !isResolved(s));
    if (left.length > 0) {
        const ok = await dialogManager.custom<boolean>({
            title: "Finish workout?",
            component: FinishWorkoutDialog,
            componentProps: { skipped: left },
        });
        if (!ok) return;
    }
    completeDay(left.map((s) => s.key));
    goHome();
};

const skipStep = (step: WorkoutStep, skipped: boolean) => setStepsSkipped([step.key], skipped);

// A finished day is changed on purpose: reopening drops the stamp, then the usual logging flow applies.
const reopen = async () => {
    const ok = await dialogManager.confirm({
        title: "Edit this workout?",
        message: "It will no longer be marked done. Finish it again when you're finished.",
        confirmText: "Edit workout",
    });
    if (ok) reopenDay();
};

const selectExercise = (index: number) => {
    const exerciseGroup = log.value[index];
    if (!exerciseGroup) return;

    const exerciseId =
        exerciseGroup.planned?.ID || exerciseGroup.logged?.exercise_id;
    if (!exerciseId) return;

    router.push({
        name: "logging-exercise",
        params: { id: String(exerciseId) },
        query: route.query,
    });
};

const handleAddExercise = (exerciseId: number, exercise?: Exercise) => {
    addExerciseToWorkout(exerciseId, exercise);
    // Add and start in one step: with the exercise known, its group is in the cache at once
    // (optimistic), so open its logger. Without it the row only appears once the add is saved.
    // A failed add rolls back with a toast, and the logger sends the lifter to the gym home.
    if (!exercise) return;
    router.push({
        name: "logging-exercise",
        params: { id: String(exerciseId) },
        query: route.query,
    });
};

const selectCardio = () => {
    router.push({
        name: "logging-cardio",
        query: route.query,
    });
};

const selectPreMobility = () => {
    router.push({
        name: "logging-mobility",
        params: { slot: "pre" },
        query: route.query,
    });
};

const selectPostMobility = () => {
    router.push({
        name: "logging-mobility",
        params: { slot: "post" },
        query: route.query,
    });
};

const handleRemoveExercise = (index: number) => {
    const exerciseGroup = log.value[index];
    if (!exerciseGroup) return;

    const exerciseId =
        exerciseGroup.logged?.exercise_id || exerciseGroup.planned?.ID;
    if (!exerciseId) return;
    // A skip mark would outlive the row and greet the exercise as skipped if it's added back.
    const step = steps.value.find((s) => s.exerciseIndex === index);
    if (step?.skipped) setStepsSkipped([step.key], false);
    removeExerciseFromLog(exerciseId);
};
</script>

<template>
    <div class="mx-auto flex w-full max-w-md flex-col gap-4 py-2 lg:py-0">
        <ErrorState
            v-if="error"
            :error="error"
            title="Couldn't load today's workout"
            @retry="refetch()"
        />
        <SkeletonList v-else-if="pending && showSkeleton" :rows="5" :leading="false" />
        <ExerciseListView
            v-else-if="!pending"
            :workout-name="workoutName"
            :date-label="dateLabel"
            :steps="steps"
            :exercises="log"
            :completed-at="completedAt"
            @select-step="selectStep"
            @add-exercise="handleAddExercise"
            @remove-exercise="handleRemoveExercise"
            @skip-step="skipStep"
            @reopen="reopen"
            @finish="finish"
        />
    </div>
</template>
