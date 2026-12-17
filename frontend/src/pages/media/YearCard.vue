<script setup lang="ts">
import { computed } from "vue";
import type { MediaStats } from "~/api/media/types";
import { Card } from "~/shared/ui";
import { monthBars, typeBreakdown } from "./domain/dashboard";

const props = defineProps<{ stats: MediaStats }>();

const now = new Date();
const bars = computed(() => monthBars(props.stats.completed_by_month, now));
const breakdown = computed(() => typeBreakdown(props.stats.completed_by_type));
const summary = computed(() =>
    [`${props.stats.completed_this_year} finished`, props.stats.average_rating != null && `avg ★ ${props.stats.average_rating.toFixed(1)}`]
        .filter(Boolean)
        .join(" · "),
);
</script>

<template>
    <Card as="section" aria-labelledby="media-year" class="flex flex-col gap-3">
        <div class="flex items-baseline justify-between gap-2">
            <h2 id="media-year" class="m-0 text-base font-semibold text-fg">{{ now.getFullYear() }}</h2>
            <span class="text-xs text-fg-muted">{{ summary }}</span>
        </div>
        <ol class="m-0 flex h-20 list-none items-end gap-1.5 p-0" aria-label="Finished per month">
            <li v-for="bar in bars" :key="bar.name" class="flex h-full flex-1 flex-col items-center justify-end gap-1">
                <span class="sr-only">{{ bar.name }}: {{ bar.count }}</span>
                <span
                    aria-hidden="true"
                    class="w-full rounded-sm"
                    :class="bar.future ? 'bg-surface-2' : bar.current ? 'bg-accent' : 'bg-surface-3'"
                    :style="{ height: `max(${bar.percent}%, 3px)` }"
                    :title="`${bar.name}: ${bar.count}`"
                />
                <span aria-hidden="true" class="text-2xs text-fg-subtle" :class="{ 'text-fg': bar.current }">{{ bar.label }}</span>
            </li>
        </ol>
        <p v-if="breakdown" class="m-0 text-xs text-fg-muted">{{ breakdown }}</p>
        <p v-else class="m-0 text-xs text-fg-muted">Nothing finished yet this year.</p>
    </Card>
</template>
