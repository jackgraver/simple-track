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
import { defaultStrengthFor, kindLabel, phaseSpan, rateLabel, strengthLabel } from "./domain/setup";

const emit = defineEmits<{ started: [Phase] }>();

const phases = usePhases();
const showSkeleton = useDelayedFlag(phases.isPending);
const start = useStartPhase();
const end = useEndPhase();

const active = computed(() => activePhase(phases.data.value));
const past = computed(() => (phases.data.value ?? []).filter((p) => p.ended_on != null));
const formOpen = ref(false);
const showForm = computed(() => !active.value || formOpen.value);

function detail(p: Phase): string {
    const weight = p.target_weight_lbs != null ? ` · target ${p.target_weight_lbs} lb` : "";
    return `${rateLabel(p.target_rate_lbs)}${weight} · strength: ${strengthLabel(p.strength_goal ?? defaultStrengthFor(p.kind)).toLowerCase()}`;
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
            <Card v-if="active" class="flex flex-col gap-3">
                <div class="flex flex-wrap items-center gap-2">
                    <Badge tone="accent">{{ kindLabel(active.kind) }}</Badge>
                    <span class="text-sm text-fg-muted">{{ phaseSpan(active) }}</span>
                </div>
                <p class="m-0 text-lg font-semibold text-fg">{{ detail(active) }}</p>
                <div class="flex flex-wrap gap-2">
                    <Button v-if="!formOpen" variant="secondary" @click="formOpen = true">Start new phase</Button>
                    <Button v-else variant="ghost" @click="formOpen = false">Cancel</Button>
                    <Button variant="danger" :loading="end.isPending.value" @click="endActive">End phase</Button>
                </div>
            </Card>
            <Card v-else-if="!showForm">
                <EmptyState title="No active phase" />
            </Card>
            <Card v-if="showForm">
                <div class="flex flex-col gap-4">
                    <p v-if="active" class="m-0 text-sm text-fg-muted">
                        Starting a phase today ends the current {{ kindLabel(active.kind).toLowerCase() }}.
                    </p>
                    <p v-else class="m-0 text-sm text-fg-muted">
                        What are you doing right now? Start from where you want your weight to be.
                    </p>
                    <PhaseForm :pending="start.isPending.value" @submit="submit" />
                </div>
            </Card>
            <template v-if="past.length">
                <h3 class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Past phases</h3>
                <Card padding="none">
                    <List>
                        <ListRow v-for="p in past" :key="p.ID">
                            {{ kindLabel(p.kind) }} · {{ detail(p) }}
                            <template #subtitle>{{ phaseSpan(p) }}</template>
                        </ListRow>
                    </List>
                </Card>
            </template>
        </template>
    </Section>
</template>
