<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(
    defineProps<{ value: number; max: number; label: string; tone?: "accent" | "success" }>(),
    { tone: "accent" },
);

const filled = computed(() => (props.max > 0 ? Math.min(100, (props.value / props.max) * 100) : 0));
</script>

<template>
    <span
        role="progressbar"
        :aria-label="label"
        :aria-valuenow="value"
        aria-valuemin="0"
        :aria-valuemax="max"
        class="relative inline-flex size-10 shrink-0 items-center justify-center"
    >
        <svg viewBox="0 0 36 36" aria-hidden="true" class="absolute inset-0 size-full -rotate-90">
            <circle cx="18" cy="18" r="15.5" stroke-width="3" class="fill-none stroke-line" />
            <circle
                cx="18"
                cy="18"
                r="15.5"
                stroke-width="3"
                stroke-linecap="round"
                pathLength="100"
                stroke-dasharray="100"
                :stroke-dashoffset="100 - filled"
                class="fill-none transition-[stroke-dashoffset,stroke] duration-250 ease-out"
                :class="tone === 'success' ? 'stroke-success' : 'stroke-accent'"
                :opacity="filled > 0 ? 1 : 0"
            />
        </svg>
        <span class="relative flex items-center text-2xs font-semibold text-fg tabular-nums">
            <slot>{{ value }}/{{ max }}</slot>
        </span>
    </span>
</template>
