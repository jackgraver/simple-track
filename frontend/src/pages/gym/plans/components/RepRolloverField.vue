<script setup lang="ts">
import { Field, NumberField } from "~/shared/ui";

defineProps<{ disabled?: boolean }>();
const reps = defineModel<number | null>({ required: true });
</script>

<template>
    <Field inline label="Rep rollover">
        <NumberField v-model="reps" label="rep rollover" :min="1" :step="1" :decimals="0" :disabled="disabled" />
    </Field>
</template>
