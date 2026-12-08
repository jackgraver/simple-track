<script setup lang="ts">
import type { ChartData, ChartOptions } from "chart.js";
import { computed } from "vue";
import type { LiftSummary, ProgressChange } from "~/api/progress/types";
import Chart from "~/shared/chart/Chart.vue";
import { markerFooter } from "~/shared/chart/markers";
import { chartTheme } from "~/shared/chart/theme";
import { Badge, Button, Card, Disclosure, EmptyState, ProgressBar } from "~/shared/ui";
import ChangeList from "./ChangeList.vue";
import { bestText, changeMarkers, markerLabel, E1RM_EXPLAINER, goalText, liftChartData, liftMarkers, percentText, shortDay } from "./domain/home";

const props = defineProps<{ lifts: LiftSummary[]; changes?: ProgressChange[] }>();

const chartable = computed(() => props.lifts.some((l) => (l.series?.length ?? 0) > 1));

const liftData = computed(() => liftChartData(props.lifts));
const markers = computed(() => changeMarkers(props.changes ?? [], liftData.value.labels));

const chart = computed<{ data: ChartData<"line">; options: ChartOptions<"line"> }>(() => {
    const t = chartTheme();
    const d = liftData.value;
    return {
        data: {
            labels: d.labels.map(shortDay),
            datasets: [
                ...d.series.map((s, i) => {
                    const c = t.series[i % t.series.length]!;
                    return { label: s.name, data: s.values, borderColor: c, backgroundColor: c, pointRadius: 2, borderWidth: 2, tension: 0.2, spanGaps: true };
                }),
                { label: "Goal", data: d.labels.map(() => 100), borderColor: t.success, borderDash: [6, 4], pointRadius: 0, pointHoverRadius: 0, borderWidth: 1 },
            ],
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: { mode: "index", intersect: false },
            plugins: {
                legend: { position: "bottom", labels: { color: t.muted, usePointStyle: true, pointStyleWidth: 8, boxHeight: 6 } },
                eventMarkers: { indices: markers.value.map((m) => m.index), color: t.muted },
                tooltip: { callbacks: { label: (item) => (item.raw == null || item.dataset.label === "Goal" ? "" : `${item.dataset.label}: ${item.formattedValue}%`), footer: markerFooter(markers.value.map((m) => ({ index: m.index, lines: m.items.map((i) => (i.reason ? `${i.text} (${i.reason})` : i.text)) }))) } },
            },
            scales: {
                x: { ticks: { color: t.muted, maxTicksLimit: 6, maxRotation: 0 }, grid: { display: false } },
                y: { ticks: { color: t.muted, callback: (v) => `${v}%` }, grid: { color: t.grid } },
            },
        },
    };
});
const chartLabel = computed(() => {
    const base = `Percent of goal e1RM over time for ${props.lifts.map((l) => l.exercise_name).join(", ")}`;
    return markers.value.length ? `${base}. Changes: ${markers.value.map(markerLabel).join(". ")}` : base;
});
</script>

<template>
    <Card>
        <EmptyState v-if="!lifts.length" title="No goal lifts yet" description="Pick the lifts you are working toward.">
            <template #action><Button variant="secondary" to="/progress/setup">Add goal lifts</Button></template>
        </EmptyState>
        <div v-else class="flex flex-col gap-4">
            <ul class="m-0 flex list-none flex-col gap-5 p-0">
                <li v-for="l in lifts" :key="l.goal_id" class="flex flex-col gap-2">
                    <div class="flex items-baseline justify-between gap-3">
                        <h3 class="m-0 min-w-0 truncate text-base font-semibold text-fg">{{ l.exercise_name }}</h3>
                        <span class="text-lg leading-none font-semibold text-fg tabular-nums">{{ percentText(l) }}</span>
                    </div>
                    <ProgressBar :value="l.percent_of_goal ?? 0" :max="100" :tone="l.achieved ? 'success' : 'accent'" :label="`${l.exercise_name}: ${percentText(l)} of goal`" />
                    <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-sm tabular-nums">
                        <span class="text-fg">{{ bestText(l) }}</span>
                        <span class="text-fg-muted">{{ goalText(l) }}</span>
                    </div>
                    <div v-if="liftMarkers(l).length" class="flex flex-wrap gap-1.5">
                        <Badge v-for="m in liftMarkers(l)" :key="m.label" :tone="m.tone">{{ m.label }}</Badge>
                    </div>
                </li>
            </ul>
            <div v-if="chartable" class="h-52 w-full min-w-0 border-t border-line pt-4 lg:h-60">
                <Chart type="line" :data="chart.data" :options="chart.options" :label="chartLabel" class="h-full w-full" />
            </div>
            <ChangeList :markers="markers" />
            <Disclosure summary="What is e1RM?">
                <p class="m-0">{{ E1RM_EXPLAINER }}</p>
            </Disclosure>
        </div>
    </Card>
</template>
