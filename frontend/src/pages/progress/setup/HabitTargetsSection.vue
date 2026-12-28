<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useHabitTargets } from "~/api/progress/queries";
import { useDeleteHabitTarget, useSaveHabitTargets } from "~/api/progress/mutations";
import type { HabitTarget } from "~/api/progress/types";
import { toast } from "~/composables/toast/useToast";
import {
    Badge,
    Button,
    Card,
    EmptyState,
    ErrorState,
    Field,
    IconButton,
    Input,
    List,
    ListRow,
    NumberField,
    Section,
    SkeletonList,
    useDelayedFlag,
    useSavedFlash,
} from "~/shared/ui";
import { Trash2 } from "lucide-vue-next";
import { todayYmd } from "~/utils/today";
import { currentHabitTarget, formatDay, habitDraftEqual, habitDraftOf, habitSummary, validateHabits } from "./domain/setup";

const targets = useHabitTargets();
const showSkeleton = useDelayedFlag(targets.isPending);
const save = useSaveHabitTargets();
const remove = useDeleteHabitTarget();
const restore = useSaveHabitTargets();

const today = computed(() => todayYmd());
const current = computed(() => currentHabitTarget(targets.data.value ?? [], today.value));
const savedDraft = computed(() => habitDraftOf(current.value));
const saved = useSavedFlash();

const steps = ref<number | null>(null);
const cardio = ref<number | null>(null);
const sessions = ref<number | null>(null);
const reason = ref("");
const tried = ref(false);

watch(
    savedDraft,
    (d) => {
        steps.value = d.steps;
        cardio.value = d.cardio;
        sessions.value = d.sessions;
    },
    { immediate: true },
);

const draft = computed(() => ({ steps: steps.value, cardio: cardio.value, sessions: sessions.value }));
const errors = computed(() => validateHabits(draft.value));
const dirty = computed(() => !habitDraftEqual(draft.value, savedDraft.value));
const invalid = computed(() => Object.keys(errors.value).length > 0);

function submit() {
    tried.value = true;
    if (invalid.value || !dirty.value) return;
    save.mutate(
        {
            steps_per_day: steps.value,
            cardio_minutes_per_week: cardio.value,
            sessions_per_week: sessions.value,
            reason: reason.value.trim(),
        },
        {
            onSuccess: () => {
                reason.value = "";
                tried.value = false;
                saved.flash("Targets saved");
                // Saving replaces the version of the same day, so a late Undo would overwrite this one.
                if (undoToast !== null) toast.dismiss(undoToast);
            },
        },
    );
}

let undoToast: number | null = null;
function del(target: HabitTarget) {
    remove.mutate(target.ID, {
        onSuccess: () => {
            const { effective_from, steps_per_day, cardio_minutes_per_week, sessions_per_week, reason } = target;
            undoToast = toast.push({
                message: `Deleted the targets from ${formatDay(effective_from)}`,
                action: {
                    label: "Undo",
                    onClick: () => restore.mutate({ effective_from, steps_per_day, cardio_minutes_per_week, sessions_per_week, reason }),
                },
            });
        },
    });
}
</script>

<template>
    <Section title="Habit targets">
        <ErrorState v-if="targets.isError.value" title="Couldn't load targets" :error="targets.error.value" @retry="targets.refetch()" />
        <template v-else-if="targets.isPending.value">
            <SkeletonList v-if="showSkeleton" :rows="2" />
        </template>
        <template v-else>
            <Card>
                <form class="flex flex-col gap-4" novalidate @submit.prevent="submit">
                    <p class="m-0 text-sm text-fg-muted">
                        Leave a target empty to skip it. Saving applies from today; past weeks keep the targets they had.
                    </p>
                    <div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
                        <Field label="Steps per day" :error="tried ? errors.steps : undefined">
                            <NumberField v-model="steps" label="steps per day" :step="500" :min="0" :max="100000" :decimals="0" />
                        </Field>
                        <Field label="Cardio minutes per week" :error="tried ? errors.cardio : undefined">
                            <NumberField v-model="cardio" label="cardio minutes" :step="10" :min="0" :max="100000" :decimals="0" unit="min" />
                        </Field>
                        <Field label="Sessions per week" :error="tried ? errors.sessions : undefined">
                            <NumberField v-model="sessions" label="sessions" :step="1" :min="0" :max="14" :decimals="0" />
                        </Field>
                    </div>
                    <p v-if="tried && errors.any" role="alert" class="m-0 text-sm text-danger">{{ errors.any }}</p>
                    <Field label="Why the change (optional)">
                        <Input v-model="reason" placeholder="e.g. new job, more walking" />
                    </Field>
                    <div class="flex lg:justify-end">
                        <Button type="submit" variant="primary" size="lg" class="max-lg:w-full" :loading="save.isPending.value" :done="saved.isSaved()" :disabled="!dirty && !saved.isSaved()">
                            {{ saved.isSaved() ? "Targets saved" : "Save targets" }}
                        </Button>
                    </div>
                </form>
            </Card>

            <h3 class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">History</h3>
            <Card v-if="!(targets.data.value ?? []).length">
                <EmptyState title="No targets saved yet" />
            </Card>
            <Card v-else padding="none">
                <List>
                    <ListRow v-for="t in targets.data.value" :key="t.ID" :pending="remove.isPending.value && remove.variables.value === t.ID">
                        {{ habitSummary(t) }}
                        <template #subtitle>
                            From {{ formatDay(t.effective_from) }}<template v-if="t.reason"> · {{ t.reason }}</template>
                        </template>
                        <template #end>
                            <Badge v-if="current?.ID === t.ID" tone="accent">Current</Badge>
                            <IconButton
                                variant="danger"
                                :label="`Delete the version from ${formatDay(t.effective_from)}`"
                                @click="del(t)"
                            >
                                <Trash2 />
                            </IconButton>
                        </template>
                    </ListRow>
                </List>
            </Card>
        </template>
    </Section>
</template>
