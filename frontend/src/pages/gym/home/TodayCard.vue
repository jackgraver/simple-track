<script setup lang="ts">
import { useShareAccess } from "~/composables/sharing/owners";
import { offsetToDate } from "~/api/workout/dates";
import { withDietDayOffsetQuery } from "~/utils/dateUtil";
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { ArrowLeftRight, Check, ChevronDown, Moon, Plus } from "lucide-vue-next";
import { isPlanSetUp, logPlans, planNames } from "~/pages/gym/plans/domain/week";
import { useWorkoutTiming } from "~/api/workout/queries";
import { useSwitchWorkoutPlan } from "~/api/workout/mutations/day";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import SwitchWorkoutPlanDialog from "~/pages/gym/components/SwitchWorkoutPlanDialog.vue";
import StepMarker from "~/pages/gym/components/StepMarker.vue";
import { BLOCK_KINDS } from "~/pages/gym/blocks/kinds";
import StepProgress from "~/pages/gym/components/StepProgress.vue";
import SessionSummary from "~/pages/gym/components/SessionSummary.vue";
import BlockBreakdown from "./BlockBreakdown.vue";
import { buildSessionSummary, lastTimeSets, minutesSoFar, workoutMinutes } from "~/pages/gym/logging/domain/sessionSummary";
import { useWorkoutStore } from "~/pages/gym/logging/store/useWorkoutStore";
import { blockStarted, buildBlockSteps, nextBlockIndex, type BlockStep } from "~/pages/gym/logging/domain/blocks";
import { Button, Card, ErrorState, ListRow, Menu, Skeleton, useDelayedFlag, type MenuItem } from "~/shared/ui";
import { weekdayLong, type useGymWeek } from "./useGymWeek";

const props = defineProps<{ offset: number; week: ReturnType<typeof useGymWeek> }>();

// The same query and store the logging page uses, so opening it after this is instant.
const store = useWorkoutStore(() => props.offset);
const switchPlan = useSwitchWorkoutPlan();
const showSkeleton = useDelayedFlag(() => store.pending.value);

const plans = computed(() => logPlans(store.data.value?.day));
const plan = computed(() => plans.value[0] ?? null);
const title = computed(() => planNames(plans.value));
const steps = computed(() => buildBlockSteps(store.blocks.value));
const next = computed(() => nextBlockIndex(steps.value));
const doneCount = computed(() => steps.value.filter((s) => s.done).length);
const skippedCount = computed(() => steps.value.filter((s) => s.skipped).length);
const markerState = (s: { done: boolean; skipped: boolean }, i: number) =>
    s.done ? "done" : s.skipped ? "skipped" : i === next.value ? "next" : "todo";

type Phase = "unset" | "rest" | "fresh" | "progress" | "complete";
const phase = computed<Phase>(() => {
    if (plans.value.length && !plans.value.some(isPlanSetUp) && !steps.value.length) return "unset";
    if (!steps.value.length) return "rest";
    if (next.value === -1) return "complete";
    return store.blocks.value.some(blockStarted) ? "progress" : "fresh";
});

const date = computed(() => offsetToDate(props.offset));
const lifts = computed(() => store.blocks.value.flatMap((b) => b.exercises ?? []));
const summary = computed(() => buildSessionSummary(lifts.value));
const lastSets = computed(() => lastTimeSets(lifts.value));

const now = ref(new Date());
let tick: ReturnType<typeof setInterval> | undefined;
onMounted(() => (tick = setInterval(() => (now.value = new Date()), 30_000)));
onBeforeUnmount(() => clearInterval(tick));
const minutes = computed(() =>
    phase.value === "progress" && props.offset === 0
        ? minutesSoFar(store.blocks.value, now.value, date.value)
        : workoutMinutes(store.blocks.value, date.value),
);

const timing = useWorkoutTiming(
    () => ({ days: 90, planIds: plans.value.map((p) => p.ID), before: date.value }),
    () => plans.value.length > 0 && steps.value.length > 0,
);
const usualMinutes = computed(() => {
    const w = timing.data.value?.workout;
    return w?.count ? Math.round(w.median_seconds / 60) : null;
});

type ActivePhase = "fresh" | "progress" | "complete";
const summaryPhase = computed<ActivePhase | null>(() => {
    const p = phase.value;
    if (p === "progress" || p === "complete") return p;
    return p === "fresh" && (usualMinutes.value != null || lastSets.value > 0) ? p : null;
});
const summaryHeading = computed(() =>
    summaryPhase.value === "complete" ? "Summary" : summaryPhase.value === "progress" ? "So far" : "What to expect",
);
const blocksStatus = computed(() => {
    const n = steps.value.length;
    const skipped = skippedCount.value ? ` · ${skippedCount.value} skipped` : "";
    if (phase.value === "fresh") return { text: `${n} ${n === 1 ? "block" : "blocks"}`, done: false };
    if (phase.value === "complete") {
        return { text: skippedCount.value ? `${doneCount.value} done${skipped}` : "All done", done: true };
    }
    return { text: `${doneCount.value} of ${n} done${skipped}`, done: false };
});

const selected = computed(() => props.week.selected.value);
const dayName = computed(() => {
    if (props.offset === 0) return "Today";
    if (props.offset === 1) return "Yesterday";
    if (props.offset === -1) return "Tomorrow";
    return weekdayLong(selected.value);
});
const dateLine = computed(() =>
    selected.value.toLocaleDateString(undefined, {
        weekday: props.offset === 0 || Math.abs(props.offset) === 1 ? "long" : undefined,
        month: "short",
        day: "numeric",
    }),
);

const scheduled = computed(() => props.week.scheduledFor(selected.value));
const isOn = (id: number) => plans.value.some((p) => p.ID === id);
const hovered = ref<number | null>(null);
const rowHighlight = (i: number) => (hovered.value == null ? "" : hovered.value === i ? "bg-surface-2" : "opacity-40");
const blockById = computed(() => new Map(store.blocks.value.map((b) => [b.id, b])));
const expandable = (s: BlockStep) => {
    const b = blockById.value.get(s.id);
    return !!b && ((b.type === "lifts" && !!b.exercises?.length) || (b.type === "mobility" && !!b.mobility_items?.length));
};
const chosen = ref<number | null | undefined>(undefined);
watch(() => props.offset, () => (chosen.value = undefined));
const defaultOpen = computed(() => {
    if (phase.value === "fresh") return null;
    const upNext = steps.value[next.value];
    if (upNext && expandable(upNext)) return upNext.id;
    return steps.value.find((s) => s.type === "lifts" && expandable(s))?.id ?? null;
});
const openId = computed(() => (chosen.value === undefined ? defaultOpen.value : chosen.value));
const toggle = (s: BlockStep) => {
    if (expandable(s)) chosen.value = openId.value === s.id ? null : s.id;
};
const stepType = (s: BlockStep) => {
    const { label } = BLOCK_KINDS[s.type];
    return s.name === label ? null : label;
};

const isFuture = computed(() => props.offset < 0);
const primaryLabel = computed(() => {
    if (phase.value === "progress") return "Continue workout";
    if (phase.value === "complete") return "Review workout";
    if (isFuture.value) return "View plan";
    return props.offset === 0 ? "Start workout" : "Log this workout";
});

const setupRoute = computed(() => {
    const p = plan.value;
    if (!p?.workout_program_id) return { name: "gym-plans" };
    return { name: "gym-program-day-detail", params: { programId: String(p.workout_program_id), id: String(p.ID) } };
});

const loggingRoute = computed(() => ({
    name: "logging",
    query: withDietDayOffsetQuery(props.offset, {}),
}));
const access = useShareAccess();
const canLog = computed(() => access.can("gym"));
const primaryRoute = computed(() => (phase.value === "fresh" && isFuture.value ? setupRoute.value : loggingRoute.value));

const isScheduled = (id: number) => scheduled.value.some((s) => s.ID === id);
const menuItems = computed<MenuItem[]>(() => {
    const items: MenuItem[] = (props.week.activeProgram.value?.plans ?? []).map((p) => ({
        key: `plan:${p.ID}`,
        label: isScheduled(p.ID) && !isOn(p.ID) ? `${p.name} (scheduled)` : p.name,
        icon: isOn(p.ID) ? Check : undefined,
    }));
    if (plans.value.length) items.push({ key: "none", label: "Make it a rest day", icon: Moon });
    items.push({ key: "more", label: "Other plans…", icon: Plus });
    return items;
});

const onMenu = async (key: string) => {
    if (key === "more") {
        void dialogManager.custom<boolean>({
            title: "Switch workout plan",
            component: SwitchWorkoutPlanDialog,
            componentProps: { dayOffset: props.offset, currentPlanId: plan.value?.ID ?? null },
        });
        return;
    }
    const id = key === "none" ? null : Number(key.slice("plan:".length));
    const current = plans.value.map((p) => p.ID);
    const planIds = id === null ? [] : isOn(id) ? current.filter((x) => x !== id) : [...current, id];
    const name = props.week.activeProgram.value?.plans.find((p) => p.ID === id)?.name ?? "Routine";
    const message = id === null || !planIds.length ? "Marked as a rest day" : isOn(id) ? `${name} removed` : `${name} added`;
    try {
        await switchPlan.mutateAsync({ date: offsetToDate(props.offset), planIds });
        toast.push(message, "success");
    } catch {
        // The mutation already showed the error toast.
    }
};
</script>

<template>
    <Card>
        <ErrorState
            v-if="store.error.value"
            :error="store.error.value"
            title="Couldn't load this day's workout"
            @retry="store.refetch()"
        />
        <div v-else-if="store.pending.value" class="flex flex-col gap-3" aria-busy="true">
            <template v-if="showSkeleton">
                <Skeleton width="8rem" height="0.75rem" />
                <Skeleton width="10rem" height="2.25rem" />
                <Skeleton shape="block" height="7rem" />
            </template>
        </div>
        <div
            v-else
            class="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_auto] lg:gap-x-8"
        >
            <!-- Heading: what day, what workout -->
            <header class="flex flex-col gap-1">
                <p class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">
                    {{ dayName }}<template v-if="dayName !== dateLine"> · {{ dateLine }}</template>
                </p>
                <h2 class="m-0 text-display font-semibold tracking-tight text-fg">
                    {{ phase === "rest" && !plan ? "Rest day" : (title || "Workout") }}
                </h2>
            </header>

            <!-- Actions: under the heading on mobile, right of it on desktop -->
            <div v-if="canLog" class="flex flex-wrap gap-2 lg:col-start-2 lg:row-start-1 lg:flex-nowrap lg:self-start">
                <template v-if="phase === 'unset'">
                    <Button variant="primary" size="lg" class="basis-full lg:basis-auto" :to="setupRoute">Set up plan</Button>
                    <Button v-if="!isFuture" variant="secondary" size="lg" class="flex-1 lg:flex-none" :to="loggingRoute">
                        Add first block
                    </Button>
                    <Menu :items="menuItems" align="end" @select="onMenu">
                        <Button variant="ghost" size="lg" :loading="switchPlan.isPending.value" aria-label="Change workout">
                            <ArrowLeftRight aria-hidden="true" class="size-4" />
                        </Button>
                    </Menu>
                </template>
                <template v-else-if="phase === 'rest'">
                    <Menu :items="menuItems" align="start" @select="onMenu">
                        <Button variant="secondary" size="lg" class="flex-1 lg:flex-none" :loading="switchPlan.isPending.value">
                            <ArrowLeftRight aria-hidden="true" class="size-4" />
                            Train anyway
                        </Button>
                    </Menu>
                    <Button variant="ghost" size="lg" :to="loggingRoute">Log freestyle</Button>
                </template>
                <template v-else>
                    <Button
                        :variant="phase === 'complete' ? 'secondary' : 'primary'"
                        size="lg"
                        class="flex-1"
                        :to="primaryRoute"
                    >
                        {{ primaryLabel }}
                    </Button>
                    <Menu v-if="phase !== 'complete'" :items="menuItems" align="end" @select="onMenu">
                        <Button variant="secondary" size="lg" :loading="switchPlan.isPending.value" aria-label="Change workout">
                            <ArrowLeftRight aria-hidden="true" class="size-4" />
                            <span class="hidden sm:inline">Change</span>
                        </Button>
                    </Menu>
                </template>
            </div>

            <div
                v-if="steps.length"
                class="mt-3 flex flex-col gap-5 lg:col-span-2"
            >
                <section v-if="summaryPhase" aria-labelledby="today-summary" class="flex flex-col gap-2">
                    <h3 id="today-summary" class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">
                        {{ summaryHeading }}
                    </h3>
                    <SessionSummary
                        :summary="summary"
                        :phase="summaryPhase"
                        :minutes="minutes"
                        :usual-minutes="usualMinutes"
                        :last-sets="lastSets"
                    />
                </section>
                <section aria-labelledby="today-blocks" class="flex flex-col gap-2">
                    <div class="flex items-baseline justify-between gap-2">
                        <h3 id="today-blocks" class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Blocks</h3>
                        <span
                            class="text-xs tabular-nums"
                            :class="blocksStatus.done ? 'font-medium text-success' : 'text-fg-muted'"
                        >
                            {{ blocksStatus.text }}
                        </span>
                    </div>
                    <StepProgress
                        v-if="phase !== 'fresh'"
                        :steps="steps"
                        :next="next"
                        class="mb-1"
                        @hover="hovered = $event"
                        @select="(i) => steps[i] && toggle(steps[i])"
                    />
                    <ol id="today-steps" class="-mx-2 m-0 flex list-none flex-col p-0">
                        <template v-for="(s, i) in steps" :key="s.key">
                        <ListRow
                            flush
                            class="rounded-control transition-[opacity,background-color] duration-100"
                            :class="rowHighlight(i)"
                            :aria-expanded="expandable(s) ? openId === s.id : undefined"
                            :aria-controls="expandable(s) ? `today-block-${s.id}` : undefined"
                            v-on="expandable(s) ? { click: () => toggle(s) } : {}"
                        >
                            <template #leading><StepMarker :n="i + 1" :state="markerState(s, i)" size="sm" /></template>
                            <span class="text-sm" :class="s.done || s.skipped ? 'text-fg-muted' : 'text-fg'">
                                {{ s.name }}<span v-if="stepType(s)" class="text-fg-muted"> · {{ stepType(s) }}</span>
                                <span class="sr-only">{{ s.done ? "(done)" : s.skipped ? "(skipped)" : i === next ? "(up next)" : "" }}</span>
                            </span>
                            <template #trailing>
                                <span class="text-xs">{{ s.skipped ? "Skipped" : s.detail }}</span>
                                <ChevronDown
                                    v-if="expandable(s)"
                                    aria-hidden="true"
                                    class="size-4 transition-transform duration-100"
                                    :class="openId === s.id ? 'rotate-180' : ''"
                                />
                            </template>
                        </ListRow>
                        <li
                            v-if="openId === s.id && blockById.get(s.id)"
                            :id="`today-block-${s.id}`"
                            class="px-2 pt-1 pb-3 transition-opacity duration-100"
                            :class="hovered != null && hovered !== i ? 'opacity-40' : ''"
                        >
                            <BlockBreakdown :block="blockById.get(s.id)!" />
                        </li>
                        </template>
                    </ol>
                </section>
            </div>
        </div>
    </Card>
</template>
