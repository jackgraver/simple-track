<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useSaveWeekNote, useWeekNote } from "~/api/progress/queries";
import type { ProgressWeek } from "~/api/progress/types";
import { toast } from "~/composables/toast/useToast";
import { Card, Spinner } from "~/shared/ui";
import { canRate, dietText, percentOf, ratioText, stepsText } from "./domain/home";

const props = defineProps<{ week: ProgressWeek }>();

const w = computed(() => props.week.summary.week);
const note = useWeekNote(() => props.week.start);
const save = useSaveWeekNote();
const rating = ref<number | null>(props.week.summary.week.diet.rating);
watch(() => [props.week.start, props.week.summary.week.diet.rating] as const, ([, r]) => (rating.value = r));

const editable = computed(() => canRate(props.week) && !note.isPending.value && !note.isError.value);
const stars = [1, 2, 3, 4, 5];

function rate(value: number) {
    if (!editable.value || save.isPending.value) return;
    const next = value === rating.value ? null : value;
    const before = rating.value;
    rating.value = next;
    save.mutate(
        { start: props.week.start, body: { diet_rating: next, note: note.data.value?.note ?? "" } },
        {
            onError: () => {
                rating.value = before;
                toast.push("Couldn't save your rating", "error");
            },
        },
    );
}

const rows = computed(() => [
    { label: "Sessions", text: ratioText(w.value.sessions, w.value.sessions_target), pct: percentOf(w.value.sessions, w.value.sessions_target), target: w.value.sessions_target },
    { label: "Steps", text: stepsText(w.value), pct: percentOf(w.value.steps_avg ?? 0, w.value.steps_target), target: w.value.steps_target },
    { label: "Cardio", text: ratioText(w.value.cardio_minutes, w.value.cardio_target, "min"), pct: percentOf(w.value.cardio_minutes, w.value.cardio_target), target: w.value.cardio_target },
]);
const diet = computed(() => dietText(w.value.diet));
</script>

<template>
    <Card>
        <div class="flex flex-col gap-4">
            <div v-for="r in rows" :key="r.label" class="flex flex-col gap-1.5">
                <div class="flex items-baseline justify-between gap-3">
                    <h3 class="m-0 text-sm font-medium text-fg">{{ r.label }}</h3>
                    <span class="text-sm text-fg-muted tabular-nums">{{ r.text }}</span>
                </div>
                <div v-if="r.target != null" class="h-1.5 w-full overflow-hidden rounded-full bg-surface-3" aria-hidden="true">
                    <div class="h-full rounded-full bg-accent" :style="{ width: `${r.pct}%` }"></div>
                </div>
            </div>
            <div class="flex flex-col gap-1">
                <h3 class="m-0 text-sm font-medium text-fg">Diet</h3>
                <p v-for="line in diet" :key="line" class="m-0 text-sm text-fg-muted tabular-nums">{{ line }}</p>
            </div>
            <fieldset class="m-0 flex min-w-0 flex-col gap-2 border-0 p-0" :disabled="!editable">
                <legend class="mb-1 flex items-center gap-2 p-0 text-sm font-medium text-fg">
                    Diet rating
                    <Spinner v-if="save.isPending.value" />
                    <span v-if="week.status === 'closed'" class="font-normal text-fg-muted">(week closed)</span>
                </legend>
                <div class="flex gap-2">
                    <label
                        v-for="s in stars"
                        :key="s"
                        class="flex size-touch flex-1 items-center justify-center rounded-control border text-base font-semibold tabular-nums has-focus-visible:outline-2 has-focus-visible:outline-accent lg:size-row lg:flex-none lg:px-4"
                        :class="[
                            rating === s ? 'border-accent bg-accent-soft text-accent' : 'border-line text-fg',
                            editable ? 'cursor-pointer hover:bg-surface-3' : 'cursor-not-allowed opacity-50',
                        ]"
                    >
                        <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio per rating (radio-card pattern, PRIMITIVES.md) -->
                        <input type="radio" name="diet-rating" class="sr-only" :value="s" :checked="rating === s" :disabled="!editable" @click="rate(s)" />
                        {{ s }}
                    </label>
                </div>
                <p class="m-0 text-xs text-fg-muted">1 = off plan, 5 = nailed it. Tap again to clear.</p>
            </fieldset>
        </div>
    </Card>
</template>
