<script setup lang="ts">
import { nextTick, ref, watch } from "vue";
import type { PlanEditorEmits, PlanEditorProps } from "~/pages/gym/plans/domain/planEditor";
import { cardioChanged, normaliseCardio } from "~/pages/gym/plans/domain/routine";
import { Input, NumberField } from "~/shared/ui";

// Read-only renders nothing: the heading's summary (type, minutes) is all there is to a cardio block.
const props = defineProps<PlanEditorProps>();
const emit = defineEmits<PlanEditorEmits>();

const type = ref("");
const minutes = ref<number | null>(null);
watch(
    () => [props.block.id, props.block.cardio_type, props.block.cardio_minutes] as const,
    ([, t, m]) => {
        type.value = t?.trim() ?? "";
        minutes.value = m || null;
    },
    { immediate: true },
);

const box = ref<HTMLElement | null>(null);
const save = () => {
    const next = normaliseCardio(type.value, minutes.value);
    if (cardioChanged(props.block, next)) emit("save", { cardio_type: next.type, cardio_minutes: next.minutes });
};
// The number input commits its typed value on Enter without submitting the form, so save after it.
const onEnter = () => void nextTick(save);
const onFocusOut = (e: FocusEvent) => {
    if (box.value?.contains(e.relatedTarget as Node | null)) return;
    save();
};
</script>

<template>
    <form
        v-if="!readonly"
        ref="box"
        class="flex flex-col gap-2 lg:flex-row"
        @submit.prevent
        @keydown.enter="onEnter"
        @focusout="onFocusOut"
    >
        <div class="min-w-0 flex-1">
            <Input v-model="type" aria-label="Cardio type" placeholder="e.g. Bike, Run" autocomplete="off" />
        </div>
        <div class="lg:w-52">
            <NumberField v-model="minutes" label="cardio minutes" unit="min" :min="0" :step="5" :starting-value="5" :decimals="0" />
        </div>
    </form>
</template>
