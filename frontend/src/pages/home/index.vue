<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useProgressChanges, useProgressWeek } from "~/api/progress/queries";
import SetupFlow from "~/pages/progress/setup/SetupFlow.vue";
import { useSetupNeeded } from "~/pages/progress/setup/useSetupNeeded";
import type { SignalAction } from "~/api/progress/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { ErrorState, Page, Section, Skeleton, useDelayedFlag } from "~/shared/ui";
import ActionDialog from "./ActionDialog.vue";
import Attention from "./Attention.vue";
import DietCard from "./DietCard.vue";
import GoalLifts from "./GoalLifts.vue";
import Scorecard from "./Scorecard.vue";
import WeekHeader from "./WeekHeader.vue";
import WeightCard from "./WeightCard.vue";
import { canAct, compositionText, dateSpan, parseWeekParam, scorecard, stepWeek } from "./domain/home";

const setup = useSetupNeeded();
const showSetupSkeleton = useDelayedFlag(setup.isPending);
// The flow creates the data that made it show, so latch it open until the user finishes it.
const inFlow = ref(false);
const decided = ref(false);
watch(
    () => [setup.isPending.value, setup.isError.value],
    () => {
        if (decided.value || setup.isPending.value || setup.isError.value) return;
        decided.value = true;
        inFlow.value = setup.needed.value;
    },
    { immediate: true },
);

const current = useProgressWeek("current");
const currentStart = computed(() => current.data.value?.start ?? null);
const route = useRoute();
const router = useRouter();
// The shown week lives in ?week=; no parameter means the current week.
const viewStart = computed(() => parseWeekParam(route.query.week, currentStart.value));
const shown = useProgressWeek(() => viewStart.value ?? "current");
const week = computed(() => shown.data.value ?? null);
const showSkeleton = useDelayedFlag(() => shown.isPending.value);
const canGoNext = computed(() => viewStart.value != null);

function go(dir: 1 | -1) {
    if (!week.value || !currentStart.value) return;
    if (dir === 1 && !canGoNext.value) return;
    const next = stepWeek(week.value.start, dir, currentStart.value);
    const { week: _drop, ...rest } = route.query;
    void router.push({ query: next ? { ...rest, week: next } : rest });
}

const summary = computed(() => week.value?.summary ?? null);
const score = computed(() => (week.value ? scorecard(week.value.summary, week.value.status) : []));
const signals = computed(() => summary.value?.signals ?? []);
const lifts = computed(() => summary.value?.lifts ?? []);

const span = computed(() =>
    dateSpan(
        (summary.value?.weight.series ?? []).map((p) => p.date),
        (summary.value?.lifts ?? []).flatMap((l) => (l.series ?? []).map((p) => p.date)),
    ),
);
const changes = useProgressChanges(() => span.value?.from ?? null, () => span.value?.to ?? null);
const actionsEnabled = computed(() => (week.value ? canAct(week.value) : false));

function act(action: SignalAction) {
    if (!week.value) return;
    void dialogManager.custom({
        title: action.label,
        component: ActionDialog,
        componentProps: { action, summary: week.value.summary.week, weekStart: week.value.start },
    });
}
</script>

<template>
    <Page
        title="Home"
        :links="[
            { name: 'History', to: '/progress/history' },
            { name: 'Setup', to: '/progress/setup' },
        ]"
        class="pb-above-tabbar lg:min-h-0 lg:flex-1 lg:pb-6"
    >
        <ErrorState v-if="setup.isError.value" title="Couldn't load your progress" :error="setup.error.value" @retry="setup.refetch()" />
        <template v-else-if="!decided">
            <Skeleton v-if="showSetupSkeleton" shape="block" height="20rem" />
        </template>
        <div v-else-if="inFlow" class="max-w-3xl lg:min-h-0 lg:overflow-y-auto"><SetupFlow @done="inFlow = false" /></div>
        <ErrorState v-else-if="shown.isError.value && !week" title="Couldn't load this week" :error="shown.error.value" @retry="shown.refetch()" />
        <template v-else-if="!week">
            <Skeleton v-if="showSkeleton" shape="block" height="24rem" />
        </template>
        <div v-else class="flex flex-col gap-6 lg:min-h-0 lg:flex-1" :class="{ 'opacity-70': shown.isPlaceholderData.value }" :aria-busy="shown.isPlaceholderData.value">
            <WeekHeader :week="week" :can-go-next="canGoNext" @prev="go(-1)" @next="go(1)" />
            <ErrorState v-if="shown.isError.value" compact title="Couldn't load that week" @retry="shown.refetch()" />

            <div class="flex flex-col gap-6 lg:grid lg:min-h-0 lg:flex-1 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)] lg:gap-8">
                <div class="flex flex-col gap-6 max-lg:contents lg:relative lg:-m-1 lg:min-h-0 lg:overflow-y-auto lg:p-1">
                    <Section title="Goal lifts" class="order-3 min-w-0">
                        <GoalLifts :lifts="lifts" :week-start="week.start" :strength-goal="summary?.phase?.strength_goal ?? null" :changes="changes.data.value" />
                    </Section>
                    <Section title="Diet" class="order-5 min-w-0">
                        <DietCard :week="week" />
                    </Section>
                </div>
                <div class="flex flex-col gap-6 max-lg:contents lg:relative lg:-m-1 lg:min-h-0 lg:overflow-y-auto lg:p-1">
                    <Section title="This week" class="order-1 min-w-0">
                        <Scorecard :rows="score" />
                    </Section>
                    <Section title="Needs attention" class="order-2 min-w-0">
                        <Attention :signals="signals" :actions-enabled="actionsEnabled" @act="act" />
                    </Section>
                    <Section title="Body weight" class="order-4 min-w-0">
                        <WeightCard :weight="summary!.weight" :phase="summary!.phase" :composition="compositionText(summary!)" :changes="changes.data.value" />
                    </Section>
                </div>
            </div>
        </div>
    </Page>
</template>
