<script setup lang="ts">
import { useShareAccess, useSwitcherShown } from "~/composables/sharing/owners";
import ModuleOwnerSwitcher from "~/shared/sharing/ModuleOwnerSwitcher.vue";
import Chart from "~/shared/chart/Chart.vue";
import { computed, ref, watch } from "vue";
import { useWeightHistory } from "~/api/tracking/weightHistory";
import { useDeleteWeight, useSaveWeight } from "~/api/tracking/mutations";
import { dateToOffset, offsetToDate } from "~/utils/today";
import { formatDateLong } from "~/utils/dateUtil";
import type { Span } from "~/api/tracking/cache/weight";
import { formatYmd, toYmd, type Ymd } from "~/utils/day";
import { useDayOffset } from "~/composables/useDayOffset";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import {
    buildTrackingLineChart,
    trackingChartLabel,
    seriesThroughSelectedDay,
} from "~/pages/gym/trackingLogChart";
import { CalendarRange, ClipboardList } from "lucide-vue-next";
import { openImportWeightDialog } from "./dialog/useImportDialog";
import { onlyWeight } from "./onlyWeight";
import { weightRangeOptions, weightRangeSpan, type WeightRange } from "./range";
import { Button, Card, ErrorState, Field, Input, Page, Popover, RangeCalendar, Section, SegmentedControl, Skeleton, useDelayedFlag, useSavedFlash } from "~/shared/ui";
import NumberSlider from "~/pages/gym/logging/exercise/components/NumberSlider.vue";

const WEIGHT_SLIDER_PADDING = 25;

const offset = useDayOffset();
const dateStr = computed({
    get: () => offsetToDate(offset.value),
    set: (picked: string) => {
        const day = toYmd(picked);
        if (day) offset.value = dateToOffset(day);
    },
});
const weightLbs = ref(0);
const range = ref<WeightRange | "custom">("3m");
/** Stays put when the date above changes, unlike the other ranges, which end on it. */
const customSpan = ref<Span | null>(null);
const span = computed(() =>
    range.value === "custom" && customSpan.value
        ? customSpan.value
        : weightRangeSpan(range.value === "custom" ? "3m" : range.value, dateStr.value),
);
const { logs, first, latest, loaded, isError, error, refetch, hasDay, logOn } = useWeightHistory(span, dateStr);
const pickerOpen = ref(false);
const pickedSpan = computed({
    get: () => span.value,
    set: (picked: Span | null) => {
        if (!picked) return;
        customSpan.value = picked;
        range.value = "custom";
        pickerOpen.value = false;
    },
});
const customLabel = computed(() => {
    if (range.value !== "custom") return null;
    const fmt = (day: Ymd) => formatYmd(day, { month: "short", day: "numeric", year: "numeric" }, "en-US");
    const { from, to } = span.value;
    return from === to ? fmt(from) : `${fmt(from)} to ${fmt(to)}`;
});
const showSkeleton = useDelayedFlag(() => !loaded.value);
const saveMutation = useSaveWeight();
const deleteMutation = useDeleteWeight();
const saved = useSavedFlash();
const existingLogForDate = computed(() => logOn(dateStr.value));
const defaultWeightLbs = computed(() => {
    const existing = existingLogForDate.value;
    if (existing) return existing.weight_lbs;
    return latest.value?.weight_lbs ?? 0;
});
watch(
    defaultWeightLbs,
    (value) => {
        if (value > 0) weightLbs.value = value;
    },
    { immediate: true },
);
const sliderAnchor = computed(() => {
    const d = defaultWeightLbs.value;
    return d > 0 ? d : 150;
});
const sliderMin = computed(() =>
    Math.max(50, Math.round((sliderAnchor.value - WEIGHT_SLIDER_PADDING) * 10) / 10),
);
const sliderMax = computed(() =>
    Math.min(500, Math.round((sliderAnchor.value + WEIGHT_SLIDER_PADDING) * 10) / 10),
);
const weightSeries = computed(() =>
    seriesThroughSelectedDay(
        logs.value.map((r) => ({ date: r.date, value: r.weight_lbs })),
        span.value.to,
    ),
);
const emptyText = computed(() =>
    range.value === "all" ? "No history through this day yet." : "No weight logged in this time range.",
);
const hasChartData = computed(() => weightSeries.value.values.length > 0);
const weightChart = computed(() => {
    const s = weightSeries.value;
    return buildTrackingLineChart(
        s.labels,
        s.values,
        "Weight (lbs)",
    );
});
const weightChartLabel = computed(() => trackingChartLabel("Body weight in lbs", weightSeries.value));
const access = useShareAccess();
const canWrite = computed(() => access.can("tracking"));
const switcherShown = useSwitcherShown();
const handleSave = async () => {
    const w = weightLbs.value;
    if (w <= 0) {
        toast.push("Enter a valid weight (lbs)", "error");
        return;
    }
    // The day on screen now: it can roll over while the overwrite prompt is open.
    const date = dateStr.value;
    const existing = existingLogForDate.value;
    if (existing) {
        const dateLabel = formatDateLong(date);
        const confirmed = await dialogManager.confirm({
            title: "Overwrite weight?",
            message: `You already logged ${existing.weight_lbs} lbs for ${dateLabel}. Are you sure you want to overwrite?`,
            confirmText: "Overwrite",
        });
        if (!confirmed) return;
    }
    // Optimistic: the chart and list update now; a failure rolls back with a Retry toast.
    dismissUndo();
    saveMutation.mutate({ date, weightLbs: w });
    saved.flash("Weight saved");
};

const metricsForDay = computed(() => {
    const l = existingLogForDate.value;
    if (!l) return [];
    const fmt = (v: number | undefined, suffix = "") =>
        v == null ? null : `${v}${suffix}`;
    return [
        { label: "Body fat", value: fmt(l.body_fat_pct, "%") },
        { label: "Muscle", value: fmt(l.muscle_pct, "%") },
        { label: "Body water", value: fmt(l.body_water_pct, "%") },
        { label: "BMI", value: fmt(l.bmi) },
        { label: "Visceral fat", value: fmt(l.visceral_fat) },
        { label: "BMR", value: fmt(l.bmr_kcal, " kcal") },
    ].filter((m): m is { label: string; value: string } => m.value != null);
});

let undoToast: number | null = null;
/** Undo saves the deleted weight, so after a newer save or an import it would overwrite that. */
function dismissUndo() {
    if (undoToast !== null) toast.dismiss(undoToast);
    undoToast = null;
}

function openImport() {
    dismissUndo();
    openImportWeightDialog();
}

function deleteLog(date: Ymd) {
    // With no log left there is no default to replace the deleted weight on the slider.
    if (latest.value?.date === date && logs.value.every((r) => r.date === date)) weightLbs.value = 0;
    deleteMutation.mutate({ date });
}

const handleDelete = async () => {
    const existing = existingLogForDate.value;
    if (!existing) return;
    // Someone else's log would come back as logged by you.
    if (access.isOwn && onlyWeight(existing)) {
        const { date, weight_lbs } = existing;
        deleteLog(date);
        undoToast = toast.push({
            message: `Deleted ${weight_lbs} lbs`,
            action: { label: "Undo", onClick: () => saveMutation.mutate({ date, weightLbs: weight_lbs }) },
        });
        return;
    }
    const dateLabel = formatDateLong(existing.date);
    const metricsToo = metricsForDay.value.length ? " and the body metrics imported with it" : "";
    const confirmed = await dialogManager.confirm({
        title: "Delete weight?",
        message: `This deletes ${existing.weight_lbs} lbs for ${dateLabel}${metricsToo}.`,
        confirmText: "Delete",
        tone: "danger",
    });
    if (!confirmed) return;
    deleteLog(existing.date);
    toast.push("Deleted", "success");
};
</script>
<template>
    <Page title="Body weight">
        <template v-if="canWrite || switcherShown" #actions>
            <ModuleOwnerSwitcher />
            <Button v-if="canWrite" variant="secondary" @click="openImport">
                <ClipboardList class="size-4" aria-hidden="true" />
                Import
            </Button>
        </template>
        <Card v-if="canWrite">
            <form class="flex flex-col gap-3" @submit.prevent="handleSave">
                <Field label="Date">
                    <Input v-model="dateStr" type="date" />
                </Field>
                <NumberSlider v-model="weightLbs" label="Weight (lbs)" :step="0.1" :min="sliderMin" :max="sliderMax" />
                <div class="flex gap-2">
                    <Button v-if="existingLogForDate" variant="danger" @click="handleDelete">Delete</Button>
                    <Button type="submit" variant="primary" class="flex-1" :disabled="!hasDay(dateStr)" :done="saved.isSaved()" done-label="Saved">Save</Button>
                </div>
            </form>
        </Card>
        <Card v-if="metricsForDay.length">
            <div class="grid grid-cols-3 gap-3">
                <div v-for="m in metricsForDay" :key="m.label" class="flex flex-col">
                    <span class="text-xs text-fg-muted">{{ m.label }}</span>
                    <span class="text-sm font-semibold text-fg">{{ m.value }}</span>
                </div>
            </div>
        </Card>
        <Section title="Previous">
            <template v-if="first && latest" #actions>
                <Popover v-model:open="pickerOpen" trigger-label="Custom time range" align="end">
                    <template #trigger>
                        <span
                            class="inline-flex size-touch items-center justify-center rounded-control transition-colors duration-100 hover:bg-surface-3 hover:text-fg lg:size-row"
                            :class="range === 'custom' ? 'bg-surface-3 text-fg' : 'text-fg-muted'"
                        >
                            <CalendarRange class="size-5" aria-hidden="true" />
                        </span>
                    </template>
                    <RangeCalendar
                        v-model="pickedSpan"
                        label="Time range"
                        :min="first"
                        :max="latest.date"
                        min-reason="Before your first log"
                        max-reason="After your latest log"
                    />
                </Popover>
            </template>
            <div class="flex flex-col gap-2">
                <SegmentedControl v-model="range" :options="weightRangeOptions" label="Time range" />
                <p v-if="customLabel" class="m-0 text-sm text-fg-muted">{{ customLabel }}</p>
            </div>
            <ErrorState v-if="isError" :error="error" title="Couldn't load your weight history" @retry="refetch()" />
            <Skeleton v-else-if="showSkeleton" shape="block" height="18rem" />
            <div v-else-if="hasChartData" class="h-72 min-h-72 w-full min-w-0 lg:h-80 lg:min-h-80">
                <Chart type="line" :data="weightChart.data" :options="weightChart.options" :label="weightChartLabel" class="h-full w-full" />
            </div>
            <p v-else-if="loaded" class="m-0 text-sm text-fg-muted">{{ emptyText }}</p>
        </Section>
    </Page>
</template>
