<script setup lang="ts">
import { Field, Textarea } from "~/shared/ui";

defineProps<{ disabled?: boolean }>();
const cues = defineModel<string>({ required: true });
</script>

<template>
    <Field label="Cues">
        <Textarea v-model="cues" :rows="4" placeholder="Optional cues (e.g. bullet points)" :disabled="disabled" />
    </Field>
</template>
