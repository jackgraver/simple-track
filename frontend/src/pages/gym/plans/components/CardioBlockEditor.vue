<script setup lang="ts">
import { ref, watch } from "vue";
import type { PlanBlock } from "~/types/workout";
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
const onFocusOut = (e: FocusEvent) => {
    if (box.value?.contains(e.relatedTarget as Node | null)) return;
    save();
};
</script>

<template>
    <form ref="box" class="flex gap-2" @submit.prevent="save" @focusout="onFocusOut">
        <div class="min-w-0 flex-1">
            <Input v-model="type" aria-label="Cardio type" placeholder="e.g. Bike, Run" autocomplete="off" />
        </div>
        <div class="w-36">
            <NumberField v-model="minutes" label="cardio minutes" unit="min" :min="0" :step="5" :decimals="0" />
        </div>
    </form>
</template>
