<script lang="ts">
export const TICK_WIDTH_PX = 32;

export type RulerTick = { text: string; class: string | string[] };
</script>

<script setup lang="ts">
// Never depends on the slider's value, so scrolling the strip doesn't re-render it.
defineProps<{ ticks: RulerTick[] }>();
</script>

<template>
    <div
        class="flex h-full w-max transition-none"
        :style="{ paddingInline: `calc(50% - ${TICK_WIDTH_PX / 2}px)` }"
    >
        <span
            v-for="(tick, index) in ticks"
            :key="index"
            class="relative flex shrink-0 snap-center items-end justify-center text-2xs leading-3.5 tabular-nums before:absolute before:left-1/2 before:-translate-x-1/2 before:rounded-full"
            :class="tick.class"
            :style="{ width: `${TICK_WIDTH_PX}px` }"
            >{{ tick.text }}</span
        >
    </div>
</template>
