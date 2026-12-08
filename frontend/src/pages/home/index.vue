<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useProgressChanges, useProgressSettings, useProgressWeek } from "~/api/progress/queries";
import SetupFlow from "~/pages/progress/setup/SetupFlow.vue";
import { useSetupNeeded } from "~/pages/progress/setup/useSetupNeeded";
import { todayIn } from "~/pages/progress/setup/domain/setup";
import type { SignalAction } from "~/api/progress/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { Button, Card, ErrorState, Page, Section, Skeleton, useDelayedFlag } from "~/shared/ui";
import ActionDialog from "./ActionDialog.vue";
import GoalLifts from "./GoalLifts.vue";
import PhaseHeader from "./PhaseHeader.vue";
import SignalCard from "./SignalCard.vue";
import ThisWeek from "./ThisWeek.vue";
import WeightCard from "./WeightCard.vue";
import { canAct, dateSpan, parseWeekParam, stepWeek } from "./domain/home";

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

const settings = useProgressSettings();
const current = useProgressWeek("current");
const currentStart = computed(() => current.data.value?.start ?? null);
const route = useRoute();
const router = useRouter();
// The shown week lives in ?week=; no parameter means the current week.
const viewStart = computed(() => parseWeekParam(route.query.week, currentStart.value));
const shown = useProgressWeek(() => viewStart.value ?? "current");
const week = computed(() => shown.data.value ?? null);
const showSkeleton = useDelayedFlag(() => shown.isPending.value);
const today = computed(() => (settings.data.value ? todayIn(settings.data.value.timezone) : null));
const canGoNext = computed(() => viewStart.value != null);

function go(dir: 1 | -1) {
    if (!week.value || !currentStart.value) return;
    if (dir === 1 && !canGoNext.value) return;
    const next = stepWeek(week.value.start, dir, currentStart.value);
    const { week: _drop, ...rest } = route.query;
    void router.push({ query: next ? { ...rest, week: next } : rest });
}

const summary = computed(() => week.value?.summary ?? null);
const highlights = computed(() => summary.value?.highlights ?? []);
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
    <Page title="Home" :links="[{ name: 'History', to: '/progress/history' }]" class="max-w-5xl pb-above-tabbar lg:pb-10">
        <ErrorState v-if="setup.isError.value" title="Couldn't load your progress" :error="setup.error.value" @retry="setup.refetch()" />
        <template v-else-if="!decided">
            <Skeleton v-if="showSetupSkeleton" shape="block" height="20rem" />
        </template>
        <div v-else-if="inFlow" class="max-w-3xl"><SetupFlow @done="inFlow = false" /></div>
        <ErrorState v-else-if="shown.isError.value && !week" title="Couldn't load this week" :error="shown.error.value" @retry="shown.refetch()" />
        <template v-else-if="!week">
            <Skeleton v-if="showSkeleton" shape="block" height="24rem" />
        </template>
        <div v-else class="flex flex-col gap-6" :class="{ 'opacity-70': shown.isPlaceholderData.value }" :aria-busy="shown.isPlaceholderData.value">
            <PhaseHeader :week="week" :today="today" :can-go-next="canGoNext" @prev="go(-1)" @next="go(1)" />
            <ErrorState v-if="shown.isError.value" compact title="Couldn't load that week" @retry="shown.refetch()" />

            <Section title="Overview">
                <Card>
                    <ul v-if="highlights.length" class="m-0 flex list-disc flex-col gap-1 pl-5 text-sm text-fg">
                        <li v-for="h in highlights" :key="h.text">{{ h.text }}</li>
                    </ul>
                    <p v-else class="m-0 text-sm text-fg-muted">Nothing to highlight yet this week.</p>
                </Card>
            </Section>

            <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] lg:items-start">
                <div class="flex min-w-0 flex-col gap-6">
                    <Section title="Signals">
                        <div v-if="signals.length" class="flex flex-col gap-3">
                            <SignalCard v-for="s in signals" :key="s.kind + s.title" :signal="s" :actions-enabled="actionsEnabled" @act="act" />
                        </div>
                        <Card v-else><p class="m-0 text-sm font-medium text-fg">On track</p></Card>
                    </Section>

                    <Section title="Body weight">
                        <WeightCard :weight="summary!.weight" :changes="changes.data.value" />
                    </Section>

                    <Section title="Goal lifts">
                        <GoalLifts :lifts="lifts" :changes="changes.data.value" />
                    </Section>
                </div>
                <Section title="This week" class="min-w-0">
                    <ThisWeek :week="week" />
                    <div v-if="!week.summary.phase" class="flex">
                        <Button variant="secondary" to="/progress/setup">Set up progress</Button>
                    </div>
                </Section>
            </div>
        </div>
    </Page>
</template>
