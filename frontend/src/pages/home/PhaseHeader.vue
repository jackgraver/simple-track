<script setup lang="ts">
import { ChevronLeft, ChevronRight, Settings } from "lucide-vue-next";
import { computed } from "vue";
import type { ProgressWeek } from "~/api/progress/types";
import { Badge, Card, IconButton, WeekCarousel } from "~/shared/ui";
import { addDays, closingText, phaseHeadline, phaseSubline, statusLabel, statusTone, weekRange, weekTiles } from "./domain/home";

const props = defineProps<{ week: ProgressWeek; today: string | null; canGoNext: boolean }>();
const emit = defineEmits<{ prev: []; next: [] }>();

const start = computed(() => props.week.start);
const tiles = computed(() => weekTiles(start.value, props.today));
const prevTiles = computed(() => weekTiles(addDays(start.value, -7), props.today));
const nextTiles = computed(() => (props.canGoNext ? weekTiles(addDays(start.value, 7), props.today) : undefined));
const closing = computed(() => (props.week.status === "closing" ? closingText(props.week) : null));
const phase = computed(() => props.week.summary.phase);
</script>

<template>
    <Card padding="sm">
        <div class="flex flex-col gap-3">
            <div class="flex items-center gap-2">
                <div class="flex min-w-0 flex-1 flex-col">
                    <h2 class="m-0 text-lg font-semibold text-fg">{{ phaseHeadline(phase) }}</h2>
                    <p v-if="phase" class="m-0 text-sm text-fg-muted tabular-nums">{{ phaseSubline(phase) }}</p>
                    <p v-else class="m-0 text-sm text-fg-muted">
                        <router-link to="/progress/setup" class="text-fg underline decoration-line-strong">Start a phase</router-link>
                        to measure each week against a target.
                    </p>
                </div>
                <IconButton label="Progress setup" size="sm" @click="$router.push('/progress/setup')"><Settings /></IconButton>
            </div>
            <div class="flex items-center gap-2">
                <IconButton label="Previous week" size="sm" @click="emit('prev')"><ChevronLeft /></IconButton>
                <div class="flex min-w-0 flex-1 flex-wrap items-center justify-center gap-x-2 gap-y-1 text-center">
                    <span class="text-sm font-medium text-fg tabular-nums">{{ weekRange(week.start, week.end) }}</span>
                    <Badge :tone="statusTone(week.status)">{{ statusLabel(week.status) }}</Badge>
                </div>
                <IconButton label="Next week" size="sm" :disabled="!canGoNext" @click="emit('next')"><ChevronRight /></IconButton>
            </div>
            <p v-if="closing" class="m-0 text-center text-sm text-fg-muted tabular-nums">{{ closing }}</p>
            <WeekCarousel :days="tiles" :prev-days="prevTiles" :next-days="nextTiles" label="Days this week" @prev="emit('prev')" @next="emit('next')">
                <template #day="{ day }">
                    <div class="flex min-h-touch flex-col items-center gap-1 rounded-control border border-transparent px-0.5 py-2">
                        <span class="text-2xs font-medium uppercase tracking-wide" :class="day.isToday ? 'text-accent' : 'text-fg-muted'">
                            {{ day.isToday ? "Today" : day.weekday }}
                        </span>
                        <span class="text-base font-semibold tabular-nums text-fg">{{ day.date }}</span>
                    </div>
                </template>
            </WeekCarousel>
        </div>
    </Card>
</template>
