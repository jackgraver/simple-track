<script setup lang="ts">
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import { computed } from "vue";
import type { ProgressWeek } from "~/api/progress/types";
import { Badge, IconButton } from "~/shared/ui";
import { closingText, phaseHeadline, phaseSubline, statusLabel, statusTone, weekRange } from "./domain/home";

const props = defineProps<{ week: ProgressWeek; canGoNext: boolean }>();
const emit = defineEmits<{ prev: []; next: [] }>();

const phase = computed(() => props.week.summary.phase);
const closing = computed(() => (props.week.status === "closing" ? closingText(props.week) : null));
</script>

<template>
    <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between lg:gap-6">
        <div class="flex min-w-0 flex-col">
            <h2 class="m-0 text-lg font-semibold text-fg">{{ phaseHeadline(phase) }}</h2>
            <p v-if="phase" class="m-0 text-sm text-fg-muted tabular-nums">{{ phaseSubline(phase) }}</p>
            <p v-else class="m-0 text-sm text-fg-muted">
                <router-link to="/progress/setup" class="text-fg underline decoration-line-strong">Start a phase</router-link>
                to measure each week against a target.
            </p>
        </div>
        <div class="flex flex-col gap-1 lg:items-end">
            <div class="flex items-center gap-2">
                <IconButton label="Previous week" size="sm" @click="emit('prev')"><ChevronLeft /></IconButton>
                <div class="flex min-w-0 flex-1 items-center justify-center gap-2 lg:min-w-44">
                    <span class="text-sm font-medium text-fg tabular-nums">{{ weekRange(week.start, week.end) }}</span>
                    <Badge :tone="statusTone(week.status)">{{ statusLabel(week.status) }}</Badge>
                </div>
                <IconButton label="Next week" size="sm" :disabled="!canGoNext" @click="emit('next')"><ChevronRight /></IconButton>
            </div>
            <p v-if="closing" class="m-0 text-center text-xs text-fg-muted tabular-nums lg:text-right">{{ closing }}</p>
        </div>
    </div>
</template>
