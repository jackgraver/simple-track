<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { CopyMode } from "~/api/diet/types";
import { formatInt } from "~/pages/diet/home/domain/dietDay";
import { Button, ErrorState, Overlay, SegmentedControl, Skeleton } from "~/shared/ui";
import CopyCalendar from "./CopyCalendar.vue";
import { setDays, type CalendarPick } from "./domain/calendarPick";
import { classify, dayTargets, MAX_COPY_DAYS, sundayOf, weeksFrom } from "./domain/copyWeeks";
import { shortDayLabel, type PlanDay } from "./domain/planWeek";
import { copySummary, useCopySubmit, usePlannedDays } from "./useCopyPlan";

const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ source: PlanDay | null; sunday: number }>();

const mode = ref<CopyMode>("skip");
const modeOptions: { label: string; value: CopyMode }[] = [
    { label: "Keep them", value: "skip" },
    { label: "Replace them", value: "replace" },
];

const MAX_WEEKS = 26;
const weeksAhead = ref(6);
const from = computed(() => props.source?.offset ?? 0);
const sundays = computed(() => weeksFrom(sundayOf(from.value, props.sunday), weeksAhead.value));
const offsets = computed(() => sundays.value.flatMap((s) => Array.from({ length: 7 }, (_, d) => s - d)));
const selectable = (o: number) => o <= 0 && o !== from.value;

const pick = ref<CalendarPick>(setDays([], selectable));
watch(open, (o) => {
    if (o) pick.value = setDays([], selectable);
});

const { planned, hasMeals, mealCount, loading, failed, showSkeleton, retry } = usePlannedDays(offsets);
const sourceMeals = computed(() => Math.max(mealCount(from.value), props.source?.meals.length ?? 0));
const withSource = computed(() => new Set([...hasMeals.value, ...(sourceMeals.value ? [from.value] : [])]));
const result = computed(() =>
    classify(dayTargets(from.value, pick.value.days), [from.value], { hasMeals: withSource.value, planned: planned.value }, mode.value),
);
const changed = computed(() => result.value.pairs.length);
const summary = computed(() => (loading.value ? "" : copySummary(result.value, pick.value.days.size)));

const title = computed(() => (props.source ? `Copy ${shortDayLabel(props.source.date)}` : "Copy day"));
const description = computed(() => {
    const s = props.source;
    if (!s) return undefined;
    const n = sourceMeals.value;
    const meals = `${n} ${n === 1 ? "meal" : "meals"}`;
    // The day's kcal also counts meals logged without a plan, which a copy leaves out.
    return n === s.meals.length + s.logged.length ? `${meals} · ${formatInt(s.planned.calories)} kcal` : meals;
});

const { submit, pending } = useCopySubmit();
async function onCopy() {
    if (await submit(result.value.pairs, mode.value, "Couldn't copy that day")) open.value = false;
}
</script>

<template>
    <Overlay v-model:open="open" :title="title" :description="description" size="lg">
        <div class="flex flex-col gap-3">
            <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
                <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Days that already have meals</span>
                <SegmentedControl v-model="mode" class="w-auto" :options="modeOptions" label="Days that already have meals" />
            </div>
            <ErrorState v-if="failed" compact title="Couldn't load the planned days" :error="failed.error" @retry="retry" />
            <template v-else-if="loading">
                <Skeleton v-if="showSkeleton" shape="block" height="16rem" />
            </template>
            <div v-else class="max-h-[55vh] overflow-y-auto">
                <CopyCalendar
                    v-model:pick="pick"
                    :sundays="sundays"
                    :kinds="result.kinds"
                    :planned="withSource"
                    :selectable="selectable"
                    :can-show-more="weeksAhead < MAX_WEEKS"
                    @more="weeksAhead = Math.min(MAX_WEEKS, weeksAhead + 4)"
                />
            </div>
            <p class="m-0 text-sm text-fg" role="status">
                {{ changed > MAX_COPY_DAYS ? `That's ${changed} days: copy at most ${MAX_COPY_DAYS} at once.` : summary }}
            </p>
        </div>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" :disabled="!changed || loading || changed > MAX_COPY_DAYS" :loading="pending" @click="onCopy">
                {{ changed ? `Copy to ${changed} ${changed === 1 ? "day" : "days"}` : "Copy" }}
            </Button>
        </template>
    </Overlay>
</template>
