<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { CopyMode } from "~/api/diet/types";
import { formatYmd } from "~/utils/day";
import { offsetToDate } from "~/utils/today";
import { Button, ErrorState, Overlay, SegmentedControl, Skeleton } from "~/shared/ui";
import CopyCalendar from "./CopyCalendar.vue";
import { setDays, type CalendarPick } from "./domain/calendarPick";
import { classify, MAX_COPY_DAYS, nextWeeksDays, sourceDays, sourceSundays, weeksFrom, weekTargets, type CopySource } from "./domain/copyWeeks";
import { copySummary, useCopySubmit, usePlannedDays } from "./useCopyPlan";

const open = defineModel<boolean>("open", { required: true });
/** The shown week's Sunday (diet day offset). */
const props = defineProps<{ sunday: number }>();

const source = ref<CopySource>("this");
const mode = ref<CopyMode>("skip");
const sourceOptions: { label: string; value: CopySource }[] = [
    { label: "This week", value: "this" },
    { label: "Last week", value: "last" },
    { label: "Rotation", value: "rotation" },
];
const modeOptions: { label: string; value: CopyMode }[] = [
    { label: "Keep them", value: "skip" },
    { label: "Replace them", value: "replace" },
];

const MAX_WEEKS = 26;
const weeksAhead = ref(8);
const sourceWeeks = computed(() => sourceSundays(source.value, props.sunday));
const sources = computed(() => new Set(sourceDays(source.value, props.sunday)));
const sundays = computed(() => weeksFrom(Math.max(...sourceWeeks.value), sourceWeeks.value.length + weeksAhead.value));
const offsets = computed(() => sundays.value.flatMap((s) => Array.from({ length: 7 }, (_, d) => s - d)));
const selectable = (o: number) => o <= 0 && !sources.value.has(o);

// "Last week" starts copying at the shown week; the others at the week after it.
const firstTarget = computed(() => (source.value === "last" ? props.sunday + 7 : props.sunday));
const pick = ref<CalendarPick>(setDays([], selectable));
const pickWeeks = (n: number) => (pick.value = setDays(nextWeeksDays(firstTarget.value, n), selectable));
watch([open, source], ([o]) => {
    if (o) pickWeeks(4);
});

const { planned, hasMeals, loading, failed, showSkeleton, retry } = usePlannedDays(offsets, open);
const result = computed(() =>
    classify(weekTargets(source.value, props.sunday, pick.value.days), sources.value, { hasMeals: hasMeals.value, planned: planned.value }, mode.value),
);
const changed = computed(() => result.value.pairs.length);
const tooMany = computed(() => changed.value > MAX_COPY_DAYS);
const summary = computed(() => (loading.value ? "" : copySummary(result.value, pick.value.days.size)));

const short = (o: number) => formatYmd(offsetToDate(o), { month: "short", day: "numeric" });
const sourceText = computed(() => {
    const [a, b] = sourceWeeks.value;
    const range = (s: number) => `${short(s)} – ${short(s - 6)}`;
    return source.value === "rotation" ? `A: ${range(a!)} · B: ${range(b!)}` : range(a!);
});

const { submit, pending } = useCopySubmit();
async function onCopy() {
    if (await submit(result.value.pairs, mode.value, "Couldn't copy those weeks")) open.value = false;
}
</script>

<template>
    <Overlay v-model:open="open" title="Copy weeks forward" size="lg">
        <div class="flex flex-col gap-5 lg:flex-row">
            <div class="flex flex-col gap-5 lg:w-72 lg:shrink-0">
                <div class="flex flex-col gap-2">
                    <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Copy</span>
                    <SegmentedControl v-model="source" :options="sourceOptions" label="Copy from" />
                    <p class="m-0 text-xs text-fg-muted tabular-nums">{{ sourceText }}</p>
                </div>
                <div class="flex flex-col gap-2">
                    <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Days that already have meals</span>
                    <SegmentedControl v-model="mode" :options="modeOptions" label="Days that already have meals" />
                </div>
                <div class="flex flex-wrap gap-2">
                    <Button size="sm" @click="pickWeeks(4)">Next 4 weeks</Button>
                    <Button size="sm" @click="pickWeeks(12)">Next 12 weeks</Button>
                    <Button size="sm" variant="ghost" :disabled="!pick.days.size" @click="pick = setDays([], selectable)">Clear</Button>
                </div>
            </div>

            <div class="flex min-w-0 flex-1 flex-col gap-2">
                <ErrorState v-if="failed" compact title="Couldn't load the planned days" :error="failed.error" @retry="retry" />
                <template v-else-if="loading">
                    <Skeleton v-if="showSkeleton" shape="block" height="16rem" />
                </template>
                <div v-else class="max-h-[55vh] overflow-y-auto">
                    <CopyCalendar
                        v-model:pick="pick"
                        :sundays="sundays"
                        :kinds="result.kinds"
                        :planned="hasMeals"
                        :selectable="selectable"
                        :can-show-more="weeksAhead < MAX_WEEKS"
                        @more="weeksAhead = Math.min(MAX_WEEKS, weeksAhead + 4)"
                    />
                </div>
                <ul class="m-0 flex list-none flex-wrap gap-x-4 gap-y-1 p-0 text-xs text-fg-muted">
                    <li class="flex items-center gap-1.5"><span class="size-3 rounded-sm border-2 border-accent"></span>Copied from</li>
                    <li class="flex items-center gap-1.5"><span class="size-3 rounded-sm bg-accent-soft"></span>Filled</li>
                    <li v-if="mode === 'replace'" class="flex items-center gap-1.5"><span class="size-3 rounded-sm bg-warn-soft"></span>Replaced</li>
                    <li v-else class="flex items-center gap-1.5"><span class="size-3 rounded-sm bg-surface-3"></span>Kept</li>
                    <li class="flex items-center gap-1.5"><span class="size-1.5 rounded-full bg-macro-calories"></span>Has meals</li>
                </ul>
                <p class="m-0 text-sm text-fg" role="status">{{ tooMany ? `That's ${changed} days: copy at most ${MAX_COPY_DAYS} at once.` : summary }}</p>
            </div>
        </div>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" :disabled="!changed || loading || tooMany" :loading="pending" @click="onCopy">
                {{ changed ? `Copy to ${changed} ${changed === 1 ? "day" : "days"}` : "Copy" }}
            </Button>
        </template>
    </Overlay>
</template>
