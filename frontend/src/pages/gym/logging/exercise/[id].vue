<script setup lang="ts">
import { useWorkoutStore } from "../store/useWorkoutStore";
import { computed, watch } from "vue";
import { useRoute } from "vue-router";
import ExerciseLoggingFlow from "./components/ExerciseLoggingFlow.vue";
import CardioLoggingView from "./components/CardioLoggingView.vue";
import LoggingPageShell from "./components/LoggingPageShell.vue";
import { useLoggingRouteContext } from "../composables/useLoggingRouteContext";
import { findBlockExercise, parseBlockRef, parseExerciseIdParam } from "./domain/exerciseRouteGroup";

const route = useRoute();
const { goBackToLogging, offset, router } = useLoggingRouteContext();

const { blocks, pending, error, refetch } = useWorkoutStore(offset);

const isCardio = computed(() => route.name === "logging-cardio");
const blockId = computed(() => parseBlockRef(route));

const cardioBlock = computed(() => {
    if (!isCardio.value || pending.value) return null;
    return blocks.value.find((b) => b.id === blockId.value && b.type === "cardio") ?? null;
});

const exerciseFound = computed(() => {
    if (isCardio.value || pending.value) return null;
    const id = parseExerciseIdParam(route);
    return id == null ? null : findBlockExercise(blocks.value, id, blockId.value);
});

const notInDay = computed(
    () => !pending.value && !error.value && (isCardio.value ? !cardioBlock.value : !exerciseFound.value),
);

watch(
    notInDay,
    (missing) => {
        if (missing) router.replace({ name: "gym" });
    },
    { immediate: true },
);
</script>

<template>
    <template v-if="notInDay" />
    <LoggingPageShell v-else :pending="pending" :error="error" @back="goBackToLogging" @retry="refetch()">
        <ExerciseLoggingFlow v-if="!isCardio" />
        <div v-else-if="cardioBlock" class="flex w-full flex-col gap-4 self-stretch">
            <CardioLoggingView :block="cardioBlock" />
        </div>
    </LoggingPageShell>
</template>
