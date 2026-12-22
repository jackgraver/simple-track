<script setup lang="ts">
import { computed } from "vue";
import type { FatPart } from "~/utils/fatBreakdown";
import { fatShades } from "./fatShades";

const props = withDefaults(defineProps<{ split: FatPart[]; fill?: string }>(), { fill: "bg-macro-fat" });
const visible = computed(() => props.split.filter((p) => p.grams > 0));
</script>

<template>
    <div class="flex h-full w-full gap-px bg-surface-3">
        <div v-for="p in visible" :key="p.key" class="h-full" :class="[fill, fatShades[p.key]]" :style="{ flex: `${p.percent} 1 0%` }"></div>
    </div>
</template>
