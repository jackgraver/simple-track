<script setup lang="ts">
import { computed } from "vue";

// One segment per block, so the bar shows the shape of the session, not just a percentage.
// Done = success, skipped = dashed outline (not the grey of "still to do"), next = accent.
const props = defineProps<{ steps: { key: string; done: boolean; skipped?: boolean }[]; next: number }>();
const emit = defineEmits<{ hover: [index: number | null]; select: [index: number] }>();
const done = computed(() => props.steps.filter((s) => s.done).length);
const skipped = computed(() => props.steps.filter((s) => s.skipped).length);
const label = computed(() => `${done.value} of ${props.steps.length} done${skipped.value ? `, ${skipped.value} skipped` : ""}`);
const segmentClass = (s: { done: boolean; skipped?: boolean }, i: number) =>
    s.done ? "bg-success" : s.skipped ? "border border-dashed border-fg-muted" : i === props.next ? "bg-accent" : "bg-surface-3";
</script>

<template>
    <div
        role="progressbar"
        :aria-valuenow="done"
        aria-valuemin="0"
        :aria-valuemax="steps.length"
        :aria-label="label"
        class="-my-1.5 flex w-full gap-1"
        @mouseleave="emit('hover', null)"
    >
        <span
            v-for="(s, i) in steps"
            :key="s.key"
            class="flex min-w-1 flex-1 cursor-pointer py-1.5"
            @mouseenter="emit('hover', i)"
            @click="emit('select', i)"
        >
            <span class="h-1.5 w-full rounded-full transition-colors duration-150" :class="segmentClass(s, i)" />
        </span>
    </div>
</template>
