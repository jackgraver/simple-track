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
import { blockStarted, buildBlockSteps } from "./domain/blocks";
import { isPlanSetUp } from "~/pages/gym/plans/domain/week";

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
    setBlockMobility,
    setBlockMobilityItems,
    addBlock,
    addingBlock,
    removeBlock,
    refetch,
} = useWorkoutStore(offset);

const showSkeleton = useDelayedFlag(() => pending.value);

const workoutName = computed(() => data.value?.day?.workout_plan?.name || "");

const setupRoute = computed(() => {
    const plan = data.value?.day?.workout_plan;
    if (!plan || isPlanSetUp(plan)) return null;
    if (!plan.workout_program_id) return { name: "gym-plans" };
    return { name: "gym-program-day-detail", params: { programId: String(plan.workout_program_id), id: String(plan.ID) } };
});

const confirmRemoveBlock = async (blockId: number) => {
    const block = blocks.value.find((b) => b.id === blockId);
    if (!block) return;
    const hasWork = blockStarted(block) || (block.exercises?.length ?? 0) > 0;
    if (hasWork) {
        const ok = await dialogManager.confirm({
            title: "Remove this block?",
            message: "What you logged in it is deleted too.",
            confirmText: "Remove",
            tone: "danger",
        });
        if (!ok) return;
    }
    removeBlock(blockId);
};

const dateLabel = computed(() => {
    if (offset.value === 0) return "Today";
    if (offset.value === 1) return "Yesterday";
    const d = new Date();
    d.setDate(d.getDate() - offset.value);
    return d.toLocaleDateString(undefined, { weekday: "long", month: "short", day: "numeric" });
});

// Leaving with blocks not done asks first, listing them. Nothing done at all is just "Back to Gym".
const finish = async () => {
    const steps = buildBlockSteps(blocks.value);
    const skipped = steps.filter((s) => !s.done);
    if (skipped.length > 0 && steps.some((s) => s.done)) {
        const ok = await dialogManager.custom<boolean>({
            title: "Finish workout?",
            component: FinishWorkoutDialog,
            componentProps: { skipped },
        });
        if (!ok) return;
    }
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
            :setup-route="setupRoute"
            :adding-block="addingBlock"
            @open-exercise="openExercise"
            @open-cardio="openCardio"
            @add-exercise="addExercise"
            @remove-exercise="removeExerciseFromBlock"
            @set-done="setBlockDone"
            @set-mobility="setBlockMobility"
            @set-mobility-items="setBlockMobilityItems"
            @add-block="addBlock"
            @remove-block="confirmRemoveBlock"
            @finish="finish"
        />
    </div>
</template>
