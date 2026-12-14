<script setup lang="ts">
import { computed, ref } from "vue";
import { activePhase, usePhases, useProgressWeek } from "~/api/progress/queries";
import { useEndPhase, useStartPhase } from "~/api/progress/mutations";
import type { Phase, PhaseInput } from "~/api/progress/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import {
    Button,
    Card,
    ErrorState,
    List,
    ListRow,
    Section,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";
import PhaseForm from "./PhaseForm.vue";
import PhaseStats from "./PhaseStats.vue";
import {
    browserTimezone,
    daysBetween,
    defaultStrengthFor,
    kindLabel,
    phaseSpan,
    phaseStats,
    planLabel,
    rateLabel,
    strengthLabel,
    todayIn,
} from "./domain/setup";

const emit = defineEmits<{ started: [Phase] }>();

const phases = usePhases();
const showSkeleton = useDelayedFlag(phases.isPending);
const start = useStartPhase();
const end = useEndPhase();

const active = computed(() => activePhase(phases.data.value));
const past = computed(() => (phases.data.value ?? []).filter((p) => p.ended_on != null));
const formOpen = ref(false);

const nameOf = (p: Phase) => planLabel(p) ?? kindLabel(p.kind);
const strengthOf = (p: Phase) => strengthLabel(p.strength_goal ?? defaultStrengthFor(p.kind));
const week = useProgressWeek("current");
const today = computed(() => todayIn(browserTimezone() ?? "UTC"));
const activeName = computed(() => (active.value ? nameOf(active.value).toLowerCase() : ""));
const article = computed(() => (/^[aeiou]/.test(activeName.value) ? "an" : "a"));
const activeSince = computed(() => {
    const p = active.value;
    if (!p) return "";
    const n = Math.floor(daysBetween(p.started_on, today.value) / 7) + 1;
    return `${phaseSpan(p)} · week ${n}`;
});
const activeStats = computed(() => {
    const p = active.value;
    if (!p) return [];
    const w = week.data.value?.summary.weight;
    return phaseStats({
        kind: p.kind,
        rate: p.target_rate_lbs,
        strength: p.strength_goal ?? defaultStrengthFor(p.kind),
        trend: w?.trend_lbs != null ? Math.round(w.trend_lbs * 10) / 10 : null,
        target: p.target_weight_lbs,
        today: today.value,
        finishOn: w?.finish_estimate,
    });
});

function pastTitle(p: Phase): string {
    const weight = p.target_weight_lbs != null ? ` · target ${p.target_weight_lbs} lb` : "";
    return `${nameOf(p)} · ${rateLabel(p.target_rate_lbs)}${weight}`;
}

function submit(body: PhaseInput) {
    start.mutate(body, {
        onSuccess: (p) => {
            formOpen.value = false;
            toast.push(`${kindLabel(p.kind)} phase started`, "success");
            emit("started", p);
        },
    });
}

async function endActive() {
    const p = active.value;
    if (!p) return;
    const ok = await dialogManager.confirm({
        title: `End this ${kindLabel(p.kind).toLowerCase()}?`,
        message: "It ends today. Your history keeps it.",
        confirmText: "End phase",
        cancelText: "Cancel",
        tone: "danger",
    });
    if (!ok) return;
    end.mutate({ id: p.ID }, { onSuccess: () => toast.push("Phase ended", "success") });
}
</script>

<template>
    <Section title="Phase">
        <ErrorState v-if="phases.isError.value" title="Couldn't load phases" :error="phases.error.value" @retry="phases.refetch()" />
        <template v-else-if="phases.isPending.value">
            <SkeletonList v-if="showSkeleton" :rows="2" />
        </template>
        <template v-else>
            <Card v-if="active">
                <div class="flex flex-col gap-4">
                    <div class="flex items-start justify-between gap-3">
                        <div class="flex min-w-0 flex-col gap-1">
                            <p class="m-0 text-lg font-semibold text-fg">
                                Currently on {{ article }}
                                <span class="rounded-control bg-accent-soft px-2 py-0.5 text-accent">{{ activeName }}</span>
                            </p>
                            <span class="text-sm text-fg-muted">{{ activeSince }}</span>
                        </div>
                        <div v-if="!formOpen" class="hidden shrink-0 gap-2 lg:flex">
                            <Button variant="ghost" :loading="end.isPending.value" @click="endActive">End phase</Button>
                            <Button variant="secondary" @click="formOpen = true">Start new phase</Button>
                        </div>
                    </div>
                    <Transition
                        mode="out-in"
                        enter-active-class="transition duration-150 ease-out motion-reduce:transition-none"
                        enter-from-class="-translate-y-1 opacity-0"
                        leave-active-class="transition-opacity duration-100 ease-out motion-reduce:transition-none"
                        leave-to-class="opacity-0"
                    >
                        <PhaseForm v-if="formOpen" :pending="start.isPending.value" cancellable @submit="submit" @cancel="formOpen = false" />
                        <PhaseStats v-else :stats="activeStats" />
                    </Transition>
                    <div v-if="!formOpen" class="grid grid-cols-2 gap-2 lg:hidden">
                        <Button variant="ghost" :loading="end.isPending.value" @click="endActive">End phase</Button>
                        <Button variant="secondary" @click="formOpen = true">Start new phase</Button>
                    </div>
                </div>
            </Card>
            <Card v-else>
                <PhaseForm :pending="start.isPending.value" @submit="submit" />
            </Card>
            <template v-if="past.length">
                <h3 class="m-0 mt-2 text-xs font-semibold tracking-wide text-fg-muted uppercase">Past phases</h3>
                <Card padding="none">
                    <List>
                        <ListRow v-for="p in past" :key="p.ID">
                            {{ pastTitle(p) }}
                            <template #subtitle>{{ phaseSpan(p) }} · {{ strengthOf(p) }}</template>
                        </ListRow>
                    </List>
                </Card>
            </template>
        </template>
    </Section>
</template>
