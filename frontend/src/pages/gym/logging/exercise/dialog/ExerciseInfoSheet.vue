<script setup lang="ts">
import { ChevronDown, ChevronUp } from "lucide-vue-next";
import { computed, defineAsyncComponent, h, ref } from "vue";
import { useExerciseProgression } from "~/api/workout/queries";
import { useCurrentLiftSummary } from "~/api/progress/queries";
import { hasFeature } from "~/composables/auth/features";
import { changeText, goalText, percentText, weekChange } from "~/pages/home/domain/home";
import { Badge, Button, Collapse, ErrorState, ProgressBar, Skeleton, useDelayedFlag } from "~/shared/ui";
import { recentSessions } from "../domain/recentSessions";

const loadChartPanel = () => import("~/pages/gym/progression/ExerciseProgressionChartPanel.vue");
// Fetched with the sheet so the chart has its height when it opens, and the open eases to it.
void loadChartPanel();
const ExerciseProgressionChartPanel = defineAsyncComponent({
    loader: loadChartPanel,
    loadingComponent: () => h(Skeleton, { shape: "block", height: "16rem" }),
    delay: 150,
});

const props = defineProps<{
    exerciseId: number;
    /** The logging day (YYYY-MM-DD): sessions before it count as earlier ones. */
    day: string;
    lastTimeSets?: { weight: number; reps: number }[];
}>();

const { data, isPending, error, refetch } = useExerciseProgression(() => props.exerciseId);
const showSkeleton = useDelayedFlag(() => isPending.value);
const sessions = computed(() => recentSessions(data.value?.progression ?? [], props.day, 3));
const last = computed(() => sessions.value[0] ?? null);
const earlier = computed(() => sessions.value.slice(1));

const goal = useCurrentLiftSummary(() => props.exerciseId, hasFeature("progress"));
const lift = computed(() => goal.data.value?.lift ?? null);
const liftChange = computed(() => {
    const l = lift.value;
    const start = goal.data.value?.weekStart;
    return l && start ? weekChange(l, start) : null;
});

const showChart = ref(false);
function dayLabel(dayKey: string): string {
    const [y, m, d] = dayKey.split("-").map(Number);
    return new Date(y!, m! - 1, d!).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" });
}
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-6">
        <ErrorState v-if="error" :error="error" title="Couldn't load history" @retry="refetch()" />
        <div v-else-if="isPending" class="flex flex-col gap-2">
            <template v-if="showSkeleton">
                <Skeleton width="8rem" />
                <Skeleton shape="block" height="8rem" />
            </template>
        </div>
        <p v-else-if="!last" class="m-0 text-sm text-fg-muted">No sessions before this one.</p>
        <template v-else>
            <section class="flex flex-col gap-2" aria-labelledby="info-last-time">
                <div class="flex items-baseline justify-between gap-3">
                    <h3 id="info-last-time" class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Last time</h3>
                    <span class="text-sm text-fg-muted">{{ dayLabel(last.dayKey) }}</span>
                </div>
                <ol class="m-0 flex list-none flex-col divide-y divide-line rounded-card border border-line bg-surface p-0">
                    <li v-for="(set, i) in last.sets" :key="i" class="flex min-h-touch items-center gap-3 px-3 text-base">
                        <span class="w-12 shrink-0 text-sm text-fg-muted tabular-nums">Set {{ i + 1 }}</span>
                        <span class="font-medium text-fg tabular-nums">{{ set }}</span>
                    </li>
                </ol>
            </section>

            <section v-if="earlier.length" class="flex flex-col gap-2" aria-labelledby="info-before">
                <h3 id="info-before" class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Before that</h3>
                <ul class="m-0 flex list-none flex-col gap-1.5 p-0 text-sm">
                    <li v-for="s in earlier" :key="s.dayKey" class="flex flex-col">
                        <span class="text-fg-muted">{{ dayLabel(s.dayKey) }}</span>
                        <span class="text-fg tabular-nums">{{ s.sets.join(", ") }}</span>
                    </li>
                </ul>
            </section>
        </template>

        <section v-if="lift" class="flex flex-col gap-2" aria-labelledby="info-goal">
            <div class="flex items-center justify-between gap-3">
                <h3 id="info-goal" class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Goal</h3>
                <Badge v-if="lift.stalled" tone="warn">Stalled</Badge>
            </div>
            <div class="flex items-baseline justify-between gap-3">
                <span class="text-sm text-fg tabular-nums">{{ goalText(lift) }}</span>
                <span class="text-base font-semibold text-fg tabular-nums">{{ percentText(lift) }}</span>
            </div>
            <ProgressBar
                :value="lift.percent_of_goal ?? 0"
                :max="100"
                :tone="lift.achieved ? 'success' : 'accent'"
                :label="`${percentText(lift)} of goal`"
            />
            <p v-if="liftChange != null" class="m-0 text-sm text-fg-muted tabular-nums">
                e1RM {{ changeText(liftChange) }} vs last week
            </p>
        </section>

        <section class="flex flex-col gap-3">
            <Button variant="secondary" block :aria-expanded="showChart" @click="showChart = !showChart">
                <template #icon-right>
                    <component :is="showChart ? ChevronUp : ChevronDown" aria-hidden="true" class="size-4" />
                </template>
                {{ showChart ? "Hide progression" : "Show progression" }}
            </Button>
            <Collapse :open="showChart" follow>
                <ExerciseProgressionChartPanel :exercise-id="exerciseId" :last-time-sets="lastTimeSets" initial-range="6m" instant />
            </Collapse>
        </section>
    </div>
</template>
