<script setup lang="ts">
import type { ChartData, ChartOptions } from "chart.js";
import { computed } from "vue";
import type { PhaseInfo, ProgressChange, WeightSummary } from "~/api/progress/types";
import Chart from "~/shared/chart/Chart.vue";
import { markerFooter } from "~/shared/chart/markers";
import { chartTheme } from "~/shared/chart/theme";
import { Badge, Card, EmptyState } from "~/shared/ui";
import ChangeList from "./ChangeList.vue";
import { changeMarkers, finishText, LOW_CONFIDENCE_TEXT, markerLabel, paceText, shortDay, toGoText, trendText, weighInsText, weightRateText } from "./domain/home";

const props = defineProps<{ weight: WeightSummary; phase: PhaseInfo | null; composition?: string | null; changes?: ProgressChange[] }>();

const series = computed(() => props.weight.series ?? []);
const pace = computed(() => paceText(props.weight));
const finish = computed(() => finishText(props.weight) ?? (props.weight.low_confidence ? "–" : "Not at this rate"));
const toGo = computed(() => toGoText(props.weight, props.phase));
const hasData = computed(() => props.weight.trend_lbs != null || series.value.some((p) => p.weight != null));

const markers = computed(() => changeMarkers(props.changes ?? [], series.value.map((p) => p.date)));

const chart = computed<{ data: ChartData<"line">; options: ChartOptions<"line"> }>(() => {
    const t = chartTheme();
    return {
        data: {
            labels: series.value.map((p) => shortDay(p.date)),
            datasets: [
                { label: "Weigh-in", data: series.value.map((p) => p.weight), showLine: false, borderColor: t.muted, backgroundColor: t.muted, pointRadius: 2, pointHoverRadius: 4, order: 2 },
                { label: "Trend", data: series.value.map((p) => p.trend), borderColor: t.series[0], backgroundColor: t.series[0], pointRadius: 0, pointHoverRadius: 4, borderWidth: 2, tension: 0.3, spanGaps: true, order: 1 },
            ],
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: { mode: "index", intersect: false },
            plugins: {
                legend: { display: false },
                eventMarkers: { indices: markers.value.map((m) => m.index), color: t.muted },
                tooltip: {
                    callbacks: {
                        label: (item) => (item.raw == null ? "" : `${item.dataset.label}: ${item.formattedValue} lb`),
                        footer: markerFooter(markers.value.map((m) => ({ index: m.index, lines: m.items.map((i) => (i.reason ? `${i.text} (${i.reason})` : i.text)) }))),
                    },
                },
            },
            scales: {
                x: { ticks: { color: t.muted, maxTicksLimit: 5, maxRotation: 0 }, grid: { display: false } },
                y: { ticks: { color: t.muted, maxTicksLimit: 4 }, grid: { color: t.grid } },
            },
        },
    };
});
const chartLabel = computed(() => {
    const base = `Body weight trend, ${series.value.length} days. Now ${trendText(props.weight)} lb.`;
    return markers.value.length ? `${base} Changes: ${markers.value.map(markerLabel).join(". ")}` : base;
});
</script>

<template>
    <Card>
        <EmptyState v-if="!hasData" title="No weigh-ins yet" description="Log your weight and the trend shows up here." />
        <div v-else class="flex flex-col gap-4">
            <div class="flex flex-wrap items-end justify-between gap-x-4 gap-y-2">
                <div class="flex flex-col">
                    <span class="text-xs font-medium text-fg-muted">Trend</span>
                    <p class="m-0 text-3xl leading-none font-semibold text-fg tabular-nums">{{ trendText(weight) }}<span class="ml-1 text-base font-normal text-fg-muted">lb</span></p>
                </div>
                <div class="flex flex-col items-start gap-1 sm:items-end">
                    <div class="flex items-center gap-2">
                        <span class="text-sm font-medium text-fg tabular-nums">{{ weightRateText(weight) }}</span>
                        <Badge :tone="pace.tone">{{ pace.text }}</Badge>
                    </div>
                    <span v-if="toGo" class="text-sm text-fg-muted tabular-nums">{{ toGo }}</span>
                </div>
            </div>
            <div v-if="series.length > 1" class="h-32 w-full min-w-0">
                <Chart type="line" :data="chart.data" :options="chart.options" :label="chartLabel" class="h-full w-full" />
            </div>
            <dl class="m-0 grid grid-cols-2 gap-3 border-t border-line pt-3 text-sm">
                <div class="flex flex-col gap-0.5">
                    <dt class="text-xs text-fg-muted">Weigh-ins</dt>
                    <dd class="m-0 text-fg tabular-nums">{{ weighInsText(weight) }}</dd>
                </div>
                <div v-if="phase?.target_weight_lbs != null" class="flex flex-col gap-0.5">
                    <dt class="text-xs text-fg-muted">Estimated finish</dt>
                    <dd class="m-0 text-fg tabular-nums">{{ finish }}</dd>
                </div>
            </dl>
            <p v-if="composition" class="m-0 text-sm text-fg">{{ composition }}</p>
            <p v-if="weight.low_confidence" class="m-0 text-sm text-fg-muted">{{ LOW_CONFIDENCE_TEXT }}</p>
            <ChangeList :markers="markers" />
        </div>
    </Card>
</template>
