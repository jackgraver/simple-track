<script setup lang="ts">
import type { ChartData, ChartOptions } from "chart.js";
import { computed, ref } from "vue";
import type { LiftSummary, ProgressChange, StrengthGoal } from "~/api/progress/types";
import Chart from "~/shared/chart/Chart.vue";
import { markerFooter } from "~/shared/chart/markers";
import { chartTheme, withAlpha } from "~/shared/chart/theme";
import { Badge, Button, Card, Disclosure, EmptyState, ProgressBar } from "~/shared/ui";
import ChangeList from "./ChangeList.vue";
import { changeMarkers, changeText, E1RM_EXPLAINER, goalText, liftChartData, liftMarkers, markerLabel, percentText, setText, shortDay, trajectoryText, weekChange } from "./domain/home";
import type { Ymd } from "~/utils/day";

const props = defineProps<{ lifts: LiftSummary[]; weekStart: Ymd; strengthGoal?: StrengthGoal | null; changes?: ProgressChange[] }>();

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
            trajectory: trajectoryText(l, props.strengthGoal ?? null),
        };
    }),
);

// Tapping a row pins it (tap again to unpin); hovering one previews it. The chart draws that lift bold.
const picked = ref<number | null>(null);
const hovered = ref<number | null>(null);
const focus = computed(() => props.lifts.find((l) => l.goal_id === (hovered.value ?? picked.value)) ?? null);
const pin = (id: number) => (picked.value = picked.value === id ? null : id);
// A tap also fires pointerenter, and nothing would clear it: only a mouse previews.
const hover = (e: PointerEvent, id: number) => {
    if (e.pointerType === "mouse") hovered.value = id;
};

const overlay = computed(() => liftChartData(props.lifts));
const markers = computed(() => changeMarkers(props.changes ?? [], overlay.value.labels));
const chartable = computed(() => props.lifts.some((l) => (l.series?.length ?? 0) > 1));
const e1rmAt = computed(() => new Map(props.lifts.map((l) => [l.exercise_name, new Map((l.series ?? []).map((p) => [shortDay(p.date), p.e1rm]))])));

const chart = computed<{ data: ChartData<"line">; options: ChartOptions<"line"> }>(() => {
    const t = chartTheme();
    const d = overlay.value;
    const on = focus.value?.goal_id ?? null;
    return {
        data: {
            labels: d.labels.map(shortDay),
            datasets: [
                ...d.series.map((s, i) => {
                    const base = t.series[i % t.series.length]!;
                    const lit = on == null || s.id === on;
                    const c = lit ? base : withAlpha(base, 0.2);
                    return {
                        label: s.name,
                        data: s.values,
                        borderColor: c,
                        backgroundColor: c,
                        pointRadius: s.id === on ? 3 : 1.5,
                        pointHoverRadius: 4,
                        borderWidth: s.id === on ? 3 : 1.5,
                        borderDash: i >= t.series.length ? [4, 3] : undefined,
                        tension: 0.2,
                        spanGaps: true,
                        order: s.id === on ? 0 : 1,
                    };
                }),
            ],
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            animation: false,
            interaction: { mode: "index", intersect: false },
            plugins: {
                legend: { display: false },
                eventMarkers: { indices: markers.value.map((m) => m.index), color: t.muted },
                tooltip: {
                    filter: (item) => item.raw != null,
                    callbacks: {
                        label: (item) => {
                            const name = item.dataset.label ?? "";
                            const e1rm = e1rmAt.value.get(name)?.get(String(item.label));
                            return `${name}: ${Math.round(Number(item.raw))}%${e1rm != null ? ` (e1RM ${Math.round(e1rm)} lb)` : ""}`;
                        },
                        footer: markerFooter(markers.value.map((m) => ({ index: m.index, lines: m.items.map((i) => (i.reason ? `${i.text} (${i.reason})` : i.text)) }))),
                    },
                },
            },
            scales: {
                x: { ticks: { color: t.muted, maxTicksLimit: 7, maxRotation: 0 }, grid: { display: false } },
                y: { ticks: { color: t.muted, maxTicksLimit: 5, callback: (v) => `${v}%` }, grid: { color: t.grid } },
            },
        },
    };
});
const chartLabel = computed(() => {
    const base = `Percent of goal e1RM over time for ${props.lifts.map((l) => l.exercise_name).join(", ")}.`;
    return markers.value.length ? `${base} Changes: ${markers.value.map(markerLabel).join(". ")}` : base;
});
const colourOf = computed(() => {
    const t = chartTheme();
    return new Map(props.lifts.map((l, i) => [l.goal_id, t.series[i % t.series.length]!]));
});
</script>

<template>
    <Card>
        <EmptyState v-if="!lifts.length" title="No goal lifts yet" description="Pick the lifts you are working toward.">
            <template #action><Button variant="secondary" to="/progress/setup">Add goal lifts</Button></template>
        </EmptyState>
        <div v-else class="flex flex-col gap-4">
            <fieldset class="m-0 flex min-w-0 flex-col gap-1 border-0 p-0">
                <legend class="sr-only">Lift to pick out on the chart</legend>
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
                    @pointerenter="hover($event, r.lift.goal_id)"
                    @pointerleave="hovered = null"
                    class="grid cursor-pointer grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1.5 rounded-control border border-transparent px-3 py-2.5 transition-colors duration-100 hover:bg-surface-3 has-checked:border-accent has-checked:bg-accent-soft has-focus-visible:outline-2 has-focus-visible:outline-accent lg:grid-cols-[minmax(0,1fr)_5rem_3.5rem_4.5rem_11rem] lg:gap-y-0 lg:py-2"
                >
                    <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio per lift (radio-card pattern, PRIMITIVES.md) -->
                    <input type="radio" name="chart-lift" class="sr-only" :value="r.lift.goal_id" :checked="picked === r.lift.goal_id" @click="pin(r.lift.goal_id)" />
                    <span class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                        <span class="flex min-w-0 items-center gap-2">
                            <span aria-hidden="true" class="h-0.5 w-3 shrink-0 rounded-full" :style="{ backgroundColor: colourOf.get(r.lift.goal_id) }" />
                            <span class="min-w-0 truncate text-base font-semibold text-fg lg:text-sm">{{ r.lift.exercise_name }}</span>
                        </span>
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
                    <span v-if="r.trajectory" class="col-span-full text-sm text-fg-muted tabular-nums lg:pt-1 lg:text-xs">{{ r.trajectory }}</span>
                </label>
            </fieldset>

            <div class="flex flex-col gap-3 border-t border-line pt-4">
                <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                    <h3 class="m-0 text-base font-semibold text-fg">
                        {{ focus ? focus.exercise_name : "All goal lifts" }} <span class="font-normal text-fg-muted">· % of goal e1RM</span>
                    </h3>
                    <span class="text-sm text-fg-muted tabular-nums">{{ focus ? goalText(focus) : "Tap a lift to pick it out" }}</span>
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
