<script setup lang="ts">
import { ref, watch } from "vue";
import { Field, NumberField } from "~/shared/ui";
import PlatePicker from "~/shared/plates/PlatePicker.vue";
import { loadFromPlates, platesForWeight, type PlateConfig, type PlateCounts } from "~/shared/plates/plates";

// A plate-loaded goal is set by its plates, as on the logging screen, so it is always a weight the
// plates can make; the goal itself is still the total. Key it by exercise: the config is read once.
const props = defineProps<{ config: PlateConfig | null; label: string; error?: string }>();
const weight = defineModel<number | null>({ required: true });

const plates = ref<PlateCounts>(props.config && weight.value != null ? platesForWeight(weight.value, props.config).plates : {});
watch(
    plates,
    (p) => {
        if (props.config) weight.value = loadFromPlates(props.config, p);
    },
    { immediate: true },
);
</script>

<template>
    <div v-if="config" class="flex flex-col gap-1.5">
        <span class="text-xs font-medium text-fg-muted">Weight</span>
        <PlatePicker v-model:plates="plates" :config="config" />
        <p v-if="error" role="alert" class="m-0 text-xs text-danger">{{ error }}</p>
    </div>
    <Field v-else label="Weight" :error="error">
        <NumberField v-model="weight" :label="label" :step="5" :min="0" :max="2000" :decimals="2" unit="lb" />
    </Field>
</template>
