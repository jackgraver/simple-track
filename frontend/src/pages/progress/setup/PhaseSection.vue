<script setup lang="ts">
import { computed, ref } from "vue";
import { activePhase, usePhases } from "~/api/progress/queries";
import { useEndPhase, useStartPhase } from "~/api/progress/mutations";
import type { Phase, PhaseInput } from "~/api/progress/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import {
    Badge,
    Button,
    Card,
    EmptyState,
    ErrorState,
    List,
    ListRow,
    Section,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";
import PhaseForm from "./PhaseForm.vue";
import {
    defaultStrengthFor,
    kindLabel,
    phaseSpan,
    rateLabel,
    strengthLabel,
} from "./domain/setup";

const emit = defineEmits<{ started: [Phase] }>();

const phases = usePhases();
const showSkeleton = useDelayedFlag(phases.isPending);
const start = useStartPhase();
const end = useEndPhase();

const active = computed(() => activePhase(phases.data.value));
const past = computed(() =>
    (phases.data.value ?? []).filter((p) => p.ended_on != null),
);
const formOpen = ref(false);
const showForm = computed(() => !active.value || formOpen.value);

const strengthOf = (p: Phase) =>
    strengthLabel(p.strength_goal ?? defaultStrengthFor(p.kind));
const facts = computed(() => {
    const p = active.value;
    if (!p) return [];
    return [
        { label: "Pace", value: rateLabel(p.target_rate_lbs) },
        {
            label: "Target",
            value:
                p.target_weight_lbs != null
                    ? `${p.target_weight_lbs} lb`
                    : "None",
        },
        { label: "Strength", value: strengthOf(p) },
    ];
});

function pastTitle(p: Phase): string {
    const weight =
        p.target_weight_lbs != null
            ? ` · target ${p.target_weight_lbs} lb`
            : "";
    return `${kindLabel(p.kind)} · ${rateLabel(p.target_rate_lbs)}${weight}`;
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
    end.mutate(
        { id: p.ID },
        { onSuccess: () => toast.push("Phase ended", "success") },
    );
}
</script>

<template>
    <Section title="Phase">
        <ErrorState
            v-if="phases.isError.value"
            title="Couldn't load phases"
            :error="phases.error.value"
            @retry="phases.refetch()"
        />
        <template v-else-if="phases.isPending.value">
            <SkeletonList v-if="showSkeleton" :rows="2" />
        </template>
        <template v-else>
            <Card v-if="active">
                <div class="flex flex-col gap-4">
                    <div class="flex items-center justify-between gap-3">
                        <div class="flex min-w-0 flex-wrap items-center gap-2">
                            <Badge tone="accent">{{
                                kindLabel(active.kind)
                            }}</Badge>
                            <span class="text-sm text-fg-muted">{{
                                phaseSpan(active)
                            }}</span>
                        </div>
                        <div
                            v-if="!formOpen"
                            class="hidden shrink-0 gap-2 lg:flex"
                        >
                            <Button
                                variant="ghost"
                                :loading="end.isPending.value"
                                @click="endActive"
                                >End phase</Button
                            >
                            <Button variant="secondary" @click="formOpen = true"
                                >Start new phase</Button
                            >
                        </div>
                    </div>
                    <dl
                        class="m-0 grid grid-cols-[auto_auto_minmax(0,1fr)] gap-x-6 gap-y-3 lg:grid-cols-3"
                    >
                        <div
                            v-for="f in facts"
                            :key="f.label"
                            class="flex min-w-0 flex-col gap-0.5"
                        >
                            <dt class="text-xs text-fg-muted">{{ f.label }}</dt>
                            <dd
                                class="m-0 text-base font-semibold text-fg tabular-nums"
                            >
                                {{ f.value }}
                            </dd>
                        </div>
                    </dl>
                    <div
                        v-if="!formOpen"
                        class="grid grid-cols-2 gap-2 lg:hidden"
                    >
                        <Button
                            variant="ghost"
                            :loading="end.isPending.value"
                            @click="endActive"
                            >End phase</Button
                        >
                        <Button variant="secondary" @click="formOpen = true"
                            >Start new phase</Button
                        >
                    </div>
                </div>
            </Card>
            <Card v-else-if="!showForm">
                <EmptyState title="No active phase" />
            </Card>
            <Card v-if="showForm">
                <div class="flex flex-col gap-4">
                    <div class="flex flex-col gap-1">
                        <h3 class="m-0 text-base font-semibold text-fg">
                            {{ active ? "New phase" : "Start a phase" }}
                        </h3>
                        <p class="m-0 text-sm text-fg-muted">
                            {{
                                active
                                    ? `Starting one today ends the current ${kindLabel(active.kind).toLowerCase()}.`
                                    : "Start from where you want your weight to be."
                            }}
                        </p>
                    </div>
                    <PhaseForm
                        :pending="start.isPending.value"
                        :cancellable="!!active"
                        @submit="submit"
                        @cancel="formOpen = false"
                    />
                </div>
            </Card>
            <template v-if="past.length">
                <h3
                    class="m-0 mt-2 text-xs font-semibold tracking-wide text-fg-muted uppercase"
                >
                    Past phases
                </h3>
                <Card padding="none">
                    <List>
                        <ListRow v-for="p in past" :key="p.ID">
                            {{ pastTitle(p) }}
                            <template #subtitle
                                >{{ phaseSpan(p) }} ·
                                {{ strengthOf(p) }}</template
                            >
                        </ListRow>
                    </List>
                </Card>
            </template>
        </template>
    </Section>
</template>
