<script setup lang="ts">
import type { ChartData, ChartOptions } from "chart.js";
import { computed } from "vue";
import type { ProgressChange, WeightSummary } from "~/api/progress/types";
import Chart from "~/shared/chart/Chart.vue";
import { markerFooter } from "~/shared/chart/markers";
import { chartTheme } from "~/shared/chart/theme";
import { Badge, Card, EmptyState } from "~/shared/ui";
import ChangeList from "./ChangeList.vue";
import { changeMarkers, finishText, markerLabel, paceText, trendText, weighInsText, weightRateText } from "./domain/home";

const props = defineProps<{ weight: WeightSummary; changes?: ProgressChange[] }>();

const series = computed(() => props.weight.series ?? []);
const pace = computed(() => paceText(props.weight));
const finish = computed(() => finishText(props.weight));
const hasData = computed(() => props.weight.trend_lbs != null || series.value.some((p) => p.weight != null));

const markers = computed(() => changeMarkers(props.changes ?? [], series.value.map((p) => p.date)));

const chart = computed<{ data: ChartData<"line">; options: ChartOptions<"line"> }>(() => {
    const t = chartTheme();
    return {
        data: {
            labels: series.value.map((p) => p.date.slice(5)),
            datasets: [
                { label: "Weigh-ins", data: series.value.map((p) => p.weight), showLine: false, borderColor: t.muted, backgroundColor: t.muted, pointRadius: 2, order: 2 },
                { label: "Trend", data: series.value.map((p) => p.trend), borderColor: t.series[0], backgroundColor: t.series[0], pointRadius: 0, borderWidth: 2, tension: 0.3, spanGaps: true, order: 1 },
            ],
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: { mode: "index", intersect: false },
            plugins: {
                legend: { display: false },
                eventMarkers: { indices: markers.value.map((m) => m.index), color: t.muted },
                tooltip: { callbacks: { footer: markerFooter(markers.value.map((m) => ({ index: m.index, lines: m.items.map((i) => (i.reason ? `${i.text} (${i.reason})` : i.text)) }))) } },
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
        <div v-else class="flex flex-col gap-3">
            <div class="flex flex-wrap items-end gap-x-4 gap-y-1">
                <p class="m-0 text-4xl font-semibold text-fg tabular-nums">{{ trendText(weight) }}<span class="ml-1 text-base font-normal text-fg-muted">lb</span></p>
                <div class="flex flex-wrap items-center gap-2 pb-1">
                    <span class="text-sm text-fg tabular-nums">{{ weightRateText(weight) }}</span>
                    <Badge :tone="pace.tone">{{ pace.text }}</Badge>
                </div>
            </div>
            <div v-if="series.length > 1" class="h-32 w-full min-w-0">
                <Chart type="line" :data="chart.data" :options="chart.options" :label="chartLabel" class="h-full w-full" />
            </div>
            <ChangeList :markers="markers" />
            <p class="m-0 text-sm text-fg-muted">{{ weighInsText(weight) }}</p>
            <p v-if="finish" class="m-0 text-sm text-fg-muted">{{ finish }}</p>
        </div>
    </Card>
</template>
