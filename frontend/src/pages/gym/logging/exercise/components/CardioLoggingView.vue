<script setup lang="ts">
import type { LogBlock } from "~/api/workout/types";
import LoggingHeader from "./LoggingHeader.vue";
import { ref, watch, computed } from "vue";
import { useWorkoutStore } from "../../store/useWorkoutStore";
import { useLoggingRouteContext } from "../../composables/useLoggingRouteContext";
import { Badge, Button, Field, Textarea } from "~/shared/ui";
import NumberSlider from "./NumberSlider.vue";
import { blockName } from "../../domain/blocks";

const props = defineProps<{ block: LogBlock }>();
const { offset, goBackToLogging } = useLoggingRouteContext();
const { saveBlockCardio, setBlockDone } = useWorkoutStore(offset);

const plannedCardio = computed(() => props.block.planned_cardio ?? null);
const loggedCardio = computed(() => props.block.cardio ?? null);
const cardioName = computed(() => blockName(props.block));

const isLogged = computed(() => (loggedCardio.value?.minutes ?? 0) > 0);
const sliderMax = computed(() => Math.max(100, plannedCardio.value?.minutes ?? 0, loggedCardio.value?.minutes ?? 0));

const currentMinutes = ref(25);
const notes = ref("");

const error = ref("");

watch(
    () => [loggedCardio.value, plannedCardio.value] as const,
    ([loggedCardio, plannedCardio]) => {
        currentMinutes.value = loggedCardio?.minutes ?? plannedCardio?.minutes ?? 0;
        notes.value = loggedCardio?.notes ?? "";
    },
    { immediate: true },
);

const onMinutesUpdate = (v: number) => {
    currentMinutes.value = v;
    error.value = "";
};

const finish = () => {
    if (currentMinutes.value <= 0) {
        error.value = "Enter minutes before saving.";
        return;
    }
    // Shows as logged at once; a failed save rolls back with a Retry toast.
    saveBlockCardio(props.block.id, currentMinutes.value, notes.value);
    if (!props.block.done_at) setBlockDone(props.block.id, true);
    goBackToLogging();
};
</script>

<template>
    <div class="flex w-full flex-col gap-6">
        <LoggingHeader :title="cardioName" @back="goBackToLogging">
            <template #right>
                <Badge v-if="isLogged" tone="success">Logged</Badge>
            </template>
        </LoggingHeader>
        <NumberSlider
            label="Time (minutes)"
            :model-value="currentMinutes"
            :min="0"
            :max="sliderMax"
            :step="1"
            integer-only
            :error="error"
            @update:model-value="onMinutesUpdate"
        />
        <Field label="Notes">
            <Textarea v-model="notes" placeholder="What did you watch? Any thoughts..." :rows="3" />
        </Field>
        <Button variant="primary" size="lg" block @click="finish">Finish cardio</Button>
    </div>
</template>
