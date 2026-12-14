<script setup lang="ts">
import { ArrowDown, ArrowUp, Dumbbell, Equal, Flag } from "lucide-vue-next";
import type { PhaseStat, StatTone } from "./domain/setup";

defineProps<{ stats: PhaseStat[] }>();

const icons = { down: ArrowDown, up: ArrowUp, flat: Equal, target: Flag, strength: Dumbbell };
const chip: Record<StatTone, string> = {
    accent: "bg-accent-soft text-accent",
    success: "bg-success-soft text-success",
    info: "bg-info-soft text-info",
    warn: "bg-warn-soft text-warn",
    neutral: "bg-surface-3 text-fg-muted",
};
</script>

<template>
    <ul class="m-0 grid list-none grid-cols-1 gap-2 p-0 lg:grid-cols-3">
        <li v-for="s in stats" :key="s.id" class="flex min-w-0 items-center gap-3 rounded-control bg-surface-2 px-3 py-2.5">
            <span aria-hidden="true" class="flex size-9 shrink-0 items-center justify-center rounded-full" :class="chip[s.tone]">
                <component :is="icons[s.icon]" class="size-4.5" :stroke-width="2.5" />
            </span>
            <span class="flex min-w-0 flex-col">
                <span class="truncate text-lg/tight font-semibold text-fg tabular-nums">
                    {{ s.value }}<span v-if="s.unit" class="ml-1 text-sm font-normal text-fg-muted">{{ s.unit }}</span>
                </span>
                <span class="text-xs text-fg-muted">{{ s.label }}</span>
            </span>
        </li>
    </ul>
</template>
