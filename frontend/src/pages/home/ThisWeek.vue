<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useSaveWeekNote, useWeekNote } from "~/api/progress/queries";
import type { ProgressWeek } from "~/api/progress/types";
import { toast } from "~/composables/toast/useToast";
import { Card, ProgressBar, Spinner } from "~/shared/ui";
import { canRate, dietCoverage, dietRows, dietShortfallText, habitRows } from "./domain/home";

const props = defineProps<{ week: ProgressWeek }>();

const w = computed(() => props.week.summary.week);
const note = useWeekNote(() => props.week.start);
const save = useSaveWeekNote();
const rating = ref<number | null>(props.week.summary.week.diet.rating);
watch(() => [props.week.start, props.week.summary.week.diet.rating] as const, ([, r]) => (rating.value = r));

const editable = computed(() => canRate(props.week) && !note.isPending.value && !note.isError.value);
const scale = [1, 2, 3, 4, 5];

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

const habits = computed(() => habitRows(w.value));
const diet = computed(() => dietRows(w.value.diet));
const shortfall = computed(() => dietShortfallText(w.value.diet));
const coverage = computed(() => dietCoverage(w.value.diet));
</script>

<template>
    <Card>
        <div class="flex flex-col gap-5">
            <div class="flex flex-col gap-4">
                <div v-for="r in habits" :key="r.label" class="flex flex-col gap-1.5">
                    <div class="flex items-baseline justify-between gap-3">
                        <h3 class="m-0 text-sm font-medium text-fg">{{ r.label }}</h3>
                        <span class="text-sm tabular-nums" :class="r.met ? 'text-success' : 'text-fg-muted'">{{ r.text }}</span>
                    </div>
                    <ProgressBar v-if="r.target != null" :value="r.value" :max="r.target" :tone="r.met ? 'success' : 'accent'" :label="`${r.label}: ${r.text}`" />
                </div>
            </div>

            <div class="flex flex-col gap-3 border-t border-line pt-4">
                <div class="flex items-baseline justify-between gap-3">
                    <h3 class="m-0 text-sm font-medium text-fg">Diet</h3>
                    <span class="text-sm text-fg-muted tabular-nums">{{ coverage }}</span>
                </div>
                <div v-for="r in diet" :key="r.label" class="flex flex-col gap-1.5">
                    <div class="flex items-baseline justify-between gap-3">
                        <span class="text-sm text-fg-muted">{{ r.label }}</span>
                        <span class="text-sm tabular-nums" :class="r.met ? 'text-success' : 'text-fg'">{{ r.text }}</span>
                    </div>
                    <ProgressBar v-if="r.target != null" :value="r.value" :max="r.target" :tone="r.met ? 'success' : 'accent'" :label="`${r.label}: ${r.text}`" />
                </div>
                <p v-if="shortfall" class="m-0 text-sm text-fg-muted">{{ shortfall }}</p>
            </div>

            <fieldset class="m-0 flex min-w-0 flex-col gap-2 border-0 border-t border-line p-0 pt-4" :disabled="!editable">
                <legend class="float-left mb-2 flex w-full items-center gap-2 p-0 text-sm font-medium text-fg">
                    How was the diet this week?
                    <Spinner v-if="save.isPending.value" />
                    <span v-if="week.status === 'closed'" class="font-normal text-fg-muted">(week closed)</span>
                </legend>
                <div class="flex gap-2">
                    <label
                        v-for="s in scale"
                        :key="s"
                        class="flex size-touch flex-1 items-center justify-center rounded-control border text-base font-semibold tabular-nums transition-colors duration-100 has-focus-visible:outline-2 has-focus-visible:outline-accent lg:h-row lg:w-auto"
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
                <div class="flex justify-between text-xs text-fg-muted">
                    <span>Off plan</span>
                    <span v-if="rating != null && editable">Tap again to clear</span>
                    <span>Nailed it</span>
                </div>
            </fieldset>
        </div>
    </Card>
</template>
