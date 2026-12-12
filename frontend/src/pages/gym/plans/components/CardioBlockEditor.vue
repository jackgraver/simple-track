<script setup lang="ts">
import { nextTick, ref, watch } from "vue";
import type { PlanBlock } from "~/api/workout/types";
import { Input, NumberField } from "~/shared/ui";
import { cardioChanged, normaliseCardio } from "../domain/routine";

const props = defineProps<{ block: PlanBlock }>();
const emit = defineEmits<{ save: [cardio: { type: string; minutes: number }] }>();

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
    if (cardioChanged(props.block, next)) emit("save", next);
};
// The number input commits its typed value on Enter without submitting the form, so save after it.
const onEnter = () => void nextTick(save);
const onFocusOut = (e: FocusEvent) => {
    if (box.value?.contains(e.relatedTarget as Node | null)) return;
    save();
};
</script>

<template>
    <form ref="box" class="flex flex-col gap-2 lg:flex-row" @submit.prevent @keydown.enter="onEnter" @focusout="onFocusOut">
        <div class="min-w-0 flex-1">
            <Input v-model="type" aria-label="Cardio type" placeholder="e.g. Bike, Run" autocomplete="off" />
        </div>
        <div class="lg:w-52">
            <NumberField v-model="minutes" label="cardio minutes" unit="min" :min="0" :step="5" :decimals="0" />
        </div>
    </form>
</template>
