<script setup lang="ts">
import type { ChartData, ChartOptions } from "chart.js";
import { computed, ref } from "vue";
import type { Day, LiftSummary, ProgressChange } from "~/api/progress/types";
import Chart from "~/shared/chart/Chart.vue";
import { markerFooter } from "~/shared/chart/markers";
import { chartTheme } from "~/shared/chart/theme";
import { Badge, Button, Card, Disclosure, EmptyState, ProgressBar, SegmentedControl } from "~/shared/ui";
import ChangeList from "./ChangeList.vue";
import { changeMarkers, changeText, E1RM_EXPLAINER, goalText, liftChartData, liftMarkers, markerLabel, percentText, setText, shortDay, weekChange } from "./domain/home";

const props = defineProps<{ lifts: LiftSummary[]; weekStart: Day; changes?: ProgressChange[] }>();

const rows = computed(() =>
    props.lifts.map((l) => {
        const change = weekChange(l, props.weekStart);
        return {
            lift: l,
            best: l.best ? setText(l.best.weight, l.best.reps) : "–",
            e1rm: l.best ? String(Math.round(l.best.e1rm)) : "–",
            change: changeText(change),
            changeTone: change == null || change === 0 ? "text-fg-muted" : change > 0 ? "text-success" : "text-warn",
            markers: liftMarkers(l),
        };
    }),
);

const picked = ref<number | null>(null);
const selected = computed(() => props.lifts.find((l) => l.goal_id === picked.value) ?? props.lifts[0] ?? null);
const view = ref<"one" | "all">("one");
const viewOptions = [
    { label: "This lift", value: "one" as const },
    { label: "All lifts", value: "all" as const },
];
const series = computed(() => selected.value?.series ?? []);
const overlay = computed(() => liftChartData(props.lifts));
const dates = computed(() => (view.value === "all" ? overlay.value.labels : series.value.map((p) => p.date)));
const markers = computed(() => changeMarkers(props.changes ?? [], dates.value));
const chartable = computed(() => (view.value === "all" ? props.lifts.some((l) => (l.series?.length ?? 0) > 1) : series.value.length > 1));

function oneLift(t: ReturnType<typeof chartTheme>): ChartData<"line"> {
    const goal = selected.value?.goal_e1rm ?? null;
    return {
        labels: series.value.map((p) => shortDay(p.date)),
        datasets: [
            { label: "e1RM", data: series.value.map((p) => Math.round(p.e1rm * 10) / 10), borderColor: t.series[0], backgroundColor: t.series[0], pointRadius: 2.5, pointHoverRadius: 5, borderWidth: 2, tension: 0.2 },
            { label: "Goal", data: series.value.map(() => goal), borderColor: t.success, borderDash: [6, 4], pointRadius: 0, pointHoverRadius: 0, borderWidth: 1.5 },
        ],
    };
}

function allLifts(t: ReturnType<typeof chartTheme>): ChartData<"line"> {
    const d = overlay.value;
    const picked = selected.value?.goal_id;
    return {
        labels: d.labels.map(shortDay),
        datasets: [
            ...d.series.map((s, i) => {
                const c = t.series[i % t.series.length]!;
                const on = s.id === picked;
                return { label: s.name, data: s.values, borderColor: c, backgroundColor: c, pointRadius: on ? 2.5 : 1.5, borderWidth: on ? 3 : 1.5, borderDash: i >= t.series.length ? [4, 3] : undefined, tension: 0.2, spanGaps: true, order: on ? 0 : 1 };
            }),
            { label: "Goal", data: d.labels.map(() => 100), borderColor: t.success, borderDash: [6, 4], pointRadius: 0, pointHoverRadius: 0, borderWidth: 1.5, order: 2 },
        ],
    };
}

const chart = computed<{ data: ChartData<"line">; options: ChartOptions<"line"> }>(() => {
    const t = chartTheme();
    const all = view.value === "all";
    const unit = (v: unknown) => (all ? `${Math.round(Number(v))}%` : `${Math.round(Number(v))} lb`);
    return {
        data: all ? allLifts(t) : oneLift(t),
        options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: { mode: "index", intersect: false },
            plugins: {
                legend: all ? { position: "bottom", labels: { color: t.muted, usePointStyle: true, pointStyleWidth: 8, boxHeight: 6, filter: (item) => item.text !== "Goal" } } : { display: false },
                eventMarkers: { indices: markers.value.map((m) => m.index), color: t.muted },
                tooltip: {
                    callbacks: {
                        label: (item) => (item.raw == null || (all && item.dataset.label === "Goal") ? "" : `${item.dataset.label}: ${unit(item.raw)}`),
                        footer: markerFooter(markers.value.map((m) => ({ index: m.index, lines: m.items.map((i) => (i.reason ? `${i.text} (${i.reason})` : i.text)) }))),
                    },
                },
            },
            scales: {
                x: { ticks: { color: t.muted, maxTicksLimit: 7, maxRotation: 0 }, grid: { display: false } },
                y: { ticks: { color: t.muted, maxTicksLimit: 5, callback: (v) => (all ? `${v}%` : `${v}`) }, grid: { color: t.grid } },
            },
        },
    };
});
const chartLabel = computed(() => {
    const l = selected.value;
    if (!l) return "";
    const base =
        view.value === "all"
            ? `Percent of goal e1RM over time for ${props.lifts.map((x) => x.exercise_name).join(", ")}.`
            : `${l.exercise_name} e1RM per session over ${series.value.length} sessions, goal ${Math.round(l.goal_e1rm)} lb.`;
    return markers.value.length ? `${base} Changes: ${markers.value.map(markerLabel).join(". ")}` : base;
});
</script>

<template>
    <Card>
        <EmptyState v-if="!lifts.length" title="No goal lifts yet" description="Pick the lifts you are working toward.">
            <template #action><Button variant="secondary" to="/progress/setup">Add goal lifts</Button></template>
        </EmptyState>
        <div v-else class="flex flex-col gap-4">
            <fieldset class="m-0 flex min-w-0 flex-col gap-1 border-0 p-0">
                <legend class="sr-only">Lift to chart</legend>
                <div aria-hidden="true" class="hidden grid-cols-[minmax(0,1fr)_5rem_3.5rem_4.5rem_11rem] gap-3 px-3 pb-1 text-xs font-medium text-fg-muted lg:grid">
                    <span>Lift</span>
                    <span class="text-right">Best set</span>
                    <span class="text-right">e1RM</span>
                    <span class="text-right">vs last wk</span>
                    <span>Goal</span>
                </div>
                <label
                    v-for="r in rows"
                    :key="r.lift.goal_id"
                    class="grid cursor-pointer grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1.5 rounded-control border border-transparent px-3 py-2.5 transition-colors duration-100 hover:bg-surface-3 has-checked:border-accent has-checked:bg-accent-soft has-focus-visible:outline-2 has-focus-visible:outline-accent lg:grid-cols-[minmax(0,1fr)_5rem_3.5rem_4.5rem_11rem] lg:gap-y-0 lg:py-2"
                >
                    <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio per lift (radio-card pattern, PRIMITIVES.md) -->
                    <input type="radio" name="chart-lift" class="sr-only" :value="r.lift.goal_id" :checked="selected?.goal_id === r.lift.goal_id" @change="picked = r.lift.goal_id" />
                    <span class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                        <span class="min-w-0 truncate text-base font-semibold text-fg lg:text-sm">{{ r.lift.exercise_name }}</span>
                        <Badge v-for="m in r.markers" :key="m.label" :tone="m.tone">{{ m.label }}</Badge>
                    </span>
                    <span class="text-right text-base font-semibold text-fg tabular-nums lg:hidden">{{ percentText(r.lift) }}</span>
                    <span class="text-sm text-fg-muted tabular-nums lg:hidden">
                        {{ r.best }} · e1RM {{ r.e1rm }} · <span :class="r.changeTone">{{ r.change }}</span> vs last wk
                    </span>
                    <span class="hidden text-right text-sm text-fg tabular-nums lg:block">{{ r.best }}</span>
                    <span class="hidden text-right text-sm font-semibold text-fg tabular-nums lg:block">{{ r.e1rm }}</span>
                    <span class="hidden text-right text-sm font-medium tabular-nums lg:block" :class="r.changeTone">{{ r.change }}</span>
                    <span class="col-span-2 flex items-center gap-2 lg:col-span-1">
                        <ProgressBar class="flex-1" :value="r.lift.percent_of_goal ?? 0" :max="100" :tone="r.lift.achieved ? 'success' : 'accent'" :label="`${r.lift.exercise_name}: ${percentText(r.lift)} of goal`" />
                        <span class="hidden w-10 text-right text-sm text-fg tabular-nums lg:block">{{ percentText(r.lift) }}</span>
                    </span>
                </label>
            </fieldset>

            <div v-if="selected" class="flex flex-col gap-3 border-t border-line pt-4">
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <div class="flex min-w-0 flex-col">
                        <h3 v-if="view === 'one'" class="m-0 text-base font-semibold text-fg">{{ selected.exercise_name }} <span class="font-normal text-fg-muted">· e1RM, lb</span></h3>
                        <h3 v-else class="m-0 text-base font-semibold text-fg">All goal lifts <span class="font-normal text-fg-muted">· % of goal e1RM</span></h3>
                        <span v-if="view === 'one'" class="text-sm text-fg-muted tabular-nums">{{ goalText(selected) }}</span>
                    </div>
                    <div class="w-full sm:w-56">
                        <SegmentedControl v-model="view" :options="viewOptions" label="Chart" size="sm" />
                    </div>
                </div>
                <div v-if="chartable" class="h-64 w-full min-w-0 lg:h-80">
                    <Chart type="line" :data="chart.data" :options="chart.options" :label="chartLabel" class="h-full w-full" />
                </div>
                <p v-else class="m-0 text-sm text-fg-muted">Not enough sessions to chart yet.</p>
                <ChangeList :markers="markers" />
            </div>
            <Disclosure summary="What is e1RM?">
                <p class="m-0">{{ E1RM_EXPLAINER }}</p>
            </Disclosure>
        </div>
    </Card>
</template>
