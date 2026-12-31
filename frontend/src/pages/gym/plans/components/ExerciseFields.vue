<script setup lang="ts">
import type { ExerciseLoadType } from "~/api/workout/types";
import { Field, Input, Select, Toggle } from "~/shared/ui";

// What the exercise is, the same for everyone. Slot: fields that depend on the weight type.
defineProps<{ disabled?: boolean; nameError?: string }>();

const name = defineModel<string>("name", { required: true });
const loadType = defineModel<ExerciseLoadType>("loadType", { required: true });
const unilateral = defineModel<boolean>("unilateral", { required: true });

const loadTypeOptions: { label: string; value: ExerciseLoadType }[] = [
    { label: "Barbell", value: "plate_loaded_with_bar" },
    { label: "Plates per side, bar not counted", value: "plate_loaded_without_bar" },
    { label: "Plate-loaded machine, total plates", value: "plate_loaded_total" },
    { label: "Weight stack", value: "weight_stack" },
    { label: "Free weights", value: "free_weights" },
];
</script>

<template>
    <div class="flex flex-col gap-4">
        <Field label="Name" :error="nameError">
            <Input v-model="name" autocomplete="off" :disabled="disabled" />
        </Field>
        <Field label="Weight type">
            <Select v-model="loadType" :options="loadTypeOptions" :disabled="disabled" />
        </Field>
        <slot />
        <Toggle v-model="unilateral" label="Unilateral" :disabled="disabled" />
    </div>
</template>
