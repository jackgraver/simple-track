<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(defineProps<{ value: number; max: number; label: string; tone?: "accent" | "success" | "warn" }>(), {
    tone: "accent",
});

const filled = computed(() => (props.max > 0 ? Math.max(0, Math.min(100, (props.value / props.max) * 100)) : 0));
const fill = { accent: "bg-accent", success: "bg-success", warn: "bg-warn" } as const;
</script>

<template>
    <div
        role="progressbar"
        :aria-label="label"
        :aria-valuenow="Math.round(value)"
        aria-valuemin="0"
        :aria-valuemax="Math.round(max)"
        class="h-1.5 w-full overflow-hidden rounded-full bg-surface-3"
    >
        <div class="h-full rounded-full" :class="fill[tone]" :style="{ width: `${filled}%` }"></div>
    </div>
</template>
