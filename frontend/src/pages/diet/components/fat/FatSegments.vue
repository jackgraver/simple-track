<script setup lang="ts">
import { computed } from "vue";
import type { FatPart } from "~/utils/fatBreakdown";
import { fatColours } from "./fatColours";

const props = defineProps<{ split: FatPart[] }>();
const visible = computed(() => props.split.filter((p) => p.grams > 0));
</script>

<template>
    <div data-testid="fat-segments" class="flex h-full w-full gap-px bg-surface-3">
        <div v-for="p in visible" :key="p.key" class="h-full" :class="fatColours[p.key]" :style="{ flex: `${p.percent} 1 0%` }"></div>
    </div>
</template>
