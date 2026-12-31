<script setup lang="ts">
import { AlertCircle } from "lucide-vue-next";
import { computed, useId } from "vue";
import { provideField } from "./fieldContext";

const props = defineProps<{
    label: string;
    hint?: string;
    error?: string;
    required?: boolean;
    /** Label on the left, a compact control (a number, a short text) on the right. */
    inline?: boolean;
}>();

const id = useId();
const hintId = `${id}-hint`;
const errorId = `${id}-error`;
const describedBy = computed(() => [props.error ? errorId : "", props.hint ? hintId : ""].filter(Boolean).join(" ") || undefined);

provideField({ id, describedBy: () => describedBy.value, invalid: () => !!props.error });
</script>

<template>
    <div class="flex flex-col gap-1.5">
        <div :class="inline ? 'flex items-center gap-3' : 'contents'">
            <label :for="id" :class="inline ? 'min-w-0 flex-1 text-base text-fg lg:text-sm' : 'text-xs font-medium text-fg-muted'">
                {{ label }}<span v-if="required" aria-hidden="true" class="text-danger"> *</span>
            </label>
            <div :class="inline ? 'w-44 shrink-0' : 'contents'"><slot /></div>
        </div>
        <p v-if="hint && !error" :id="hintId" class="m-0 text-xs text-fg-subtle">{{ hint }}</p>
        <p v-if="error" :id="errorId" class="m-0 flex items-start gap-1.5 text-xs text-danger">
            <AlertCircle aria-hidden="true" class="mt-px size-3.5 shrink-0" />
            <span>{{ error }}</span>
        </p>
    </div>
</template>
