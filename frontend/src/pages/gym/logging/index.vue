<script setup lang="ts">
import { useWorkoutStore } from "./store/useWorkoutStore";
import BlockSessionView from "./components/BlockSessionView.vue";
import { useRoute, useRouter } from "vue-router";
import { computed } from "vue";
import type { Exercise } from "~/types/workout";
import { ErrorState, SkeletonList, useDelayedFlag } from "~/shared/ui";
import { useLoggingRouteContext } from "./composables/useLoggingRouteContext";
import { dialogManager } from "~/composables/dialog/useDialog";
import FinishWorkoutDialog from "./dialog/FinishWorkoutDialog.vue";
import { blockRoutines, finishPlan } from "./domain/blocks";
import { isPlanSetUp, logPlans, planNames } from "~/pages/gym/plans/domain/week";

const router = useRouter();
const route = useRoute();
const { offset, loggingListQuery } = useLoggingRouteContext();
const {
    blocks,
    pending,
    error,
    data,
    addExerciseToBlock,
    removeExerciseFromBlock,
    setBlockDone,
    setBlockSkipped,
    setExerciseSkipped,
    settleBlocks,
    setBlockMobility,
    setBlockMobilityItems,
    addBlock,
    addingBlock,
    refetch,
} = useWorkoutStore(offset);

const showSkeleton = useDelayedFlag(() => pending.value);

const workoutName = computed(() => planNames(logPlans(data.value?.day)));
const routineOf = computed(() => blockRoutines(logPlans(data.value?.day), blocks.value));

const setupRoute = computed(() => {
    const plans = logPlans(data.value?.day);
    const plan = plans[0];
    if (!plan || plans.some(isPlanSetUp)) return null;
    if (!plan.workout_program_id) return { name: "gym-plans" };
    return { name: "gym-program-day-detail", params: { programId: String(plan.workout_program_id), id: String(plan.ID) } };
});

const dateLabel = computed(() => {
    if (offset.value === 0) return "Today";
    if (offset.value === 1) return "Yesterday";
    const d = new Date();
    d.setDate(d.getDate() - offset.value);
    return d.toLocaleDateString(undefined, { weekday: "long", month: "short", day: "numeric" });
});

// Finishing settles every open block (done, or skipped with what's left listed first). Nothing
// started at all is just "Back to Gym".
const finish = async () => {
    const { confirm, settle } = finishPlan(blocks.value);
    if (confirm) {
        const ok = await dialogManager.custom<boolean>({
            title: "Finish workout?",
            component: FinishWorkoutDialog,
            componentProps: { summary: confirm },
        });
        if (!ok) return;
    }
    settleBlocks(settle);
    router.push({ name: "gym", query: route.query });
};

const openExercise = (blockId: number, exerciseId: number) => {
    router.push({
        name: "logging-exercise",
        params: { id: String(exerciseId) },
        query: { ...loggingListQuery.value, block: String(blockId) },
    });
};

const openCardio = (blockId: number) => {
    router.push({ name: "logging-cardio", params: { block: String(blockId) }, query: loggingListQuery.value });
};

// With the exercise known its row is in the cache at once (optimistic), so open its logger.
const addExercise = (blockId: number, exerciseId: number, exercise?: Exercise) => {
    addExerciseToBlock(blockId, exerciseId, exercise);
    if (exercise) openExercise(blockId, exerciseId);
};
</script>

<template>
    <div class="mx-auto flex w-full max-w-md flex-col gap-4 py-2 lg:py-0">
        <ErrorState v-if="error" :error="error" title="Couldn't load today's workout" @retry="refetch()" />
        <SkeletonList v-else-if="pending && showSkeleton" :rows="5" :leading="false" />
        <BlockSessionView
            v-else-if="!pending"
            :workout-name="workoutName"
            :date-label="dateLabel"
            :blocks="blocks"
            :routine-of="routineOf"
            :setup-route="setupRoute"
            :adding-block="addingBlock"
            @open-exercise="openExercise"
            @open-cardio="openCardio"
            @add-exercise="addExercise"
            @remove-exercise="removeExerciseFromBlock"
            @set-done="setBlockDone"
            @set-skipped="setBlockSkipped"
            @set-exercise-skipped="setExerciseSkipped"
            @set-mobility="setBlockMobility"
            @set-mobility-items="setBlockMobilityItems"
            @add-block="addBlock"
            @finish="finish"
        />
    </div>
</template>
