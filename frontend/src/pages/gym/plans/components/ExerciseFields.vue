<script setup lang="ts">
import type { ExerciseLoadType } from "~/api/workout/types";
import { Field, Input, NumberField, Select, Textarea, Toggle } from "~/shared/ui";

// Only the catalog part everyone shares; per-user settings stay in EditExerciseDialog.
defineProps<{ disabled?: boolean; nameError?: string }>();

const name = defineModel<string>("name", { required: true });
const repRollover = defineModel<number | null>("repRollover", { required: true });
const loadType = defineModel<ExerciseLoadType>("loadType", { required: true });
const unilateral = defineModel<boolean>("unilateral", { required: true });
const cues = defineModel<string>("cues", { required: true });

const loadTypeOptions: { label: string; value: ExerciseLoadType }[] = [
    { label: "Plate loaded — count 45 lb bar", value: "plate_loaded_with_bar" },
    { label: "Plate loaded — do not count bar", value: "plate_loaded_without_bar" },
    { label: "Plate-loaded machine — total plates", value: "plate_loaded_total" },
    { label: "Weight stack machine", value: "weight_stack" },
    { label: "Free weights", value: "free_weights" },
];
</script>

<template>
    <div class="flex flex-col gap-4">
        <Field label="Name" :error="nameError">
            <Input v-model="name" autocomplete="off" :disabled="disabled" />
        </Field>
        <Field label="Rep rollover">
            <NumberField v-model="repRollover" label="rep rollover" :min="1" :step="1" :decimals="0" :disabled="disabled" />
        </Field>
        <Field label="Weight type">
            <Select v-model="loadType" :options="loadTypeOptions" :disabled="disabled" />
        </Field>
        <div class="flex flex-col gap-1">
            <Toggle v-model="unilateral" label="Unilateral" :disabled="disabled" />
            <p class="m-0 text-sm text-fg-muted">Log left and right separately, with a short switch timer between sides.</p>
        </div>
        <Field label="Cues">
            <Textarea v-model="cues" :rows="4" placeholder="Optional cues (e.g. bullet points)" :disabled="disabled" />
        </Field>
    </div>
</template>
