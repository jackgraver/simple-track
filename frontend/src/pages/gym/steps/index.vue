<script setup lang="ts">
import { useShareAccess, useSwitcherShown } from "~/composables/sharing/owners";
import ModuleOwnerSwitcher from "~/shared/sharing/ModuleOwnerSwitcher.vue";
import Chart from "~/shared/chart/Chart.vue";
import { computed, ref, watch } from "vue";
import { useStepLogs } from "~/api/tracking/queries";
import { useSaveSteps } from "~/api/tracking/mutations";
import {
    dayOffsetFromYmd,
    formatDateLong,
    ymdForDayOffset,
} from "~/utils/dateUtil";
import { useDayOffset } from "~/composables/useDayOffset";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import {
    buildTrackingBarChart,
    trackingChartLabel,
    seriesLastDaysThroughSelectedDay,
} from "~/pages/gym/trackingLogChart";
import { Button, Card, ErrorState, Field, Input, Page, Section, Skeleton, useDelayedFlag } from "~/shared/ui";

const offset = useDayOffset();
const dateStr = computed({
    get: () => ymdForDayOffset(offset.value),
    set: (ymd: string) => {
        const next = dayOffsetFromYmd(ymd);
        if (next !== null) offset.value = next;
    },
});
const { data: logs, isPending, isError, error, refetch } = useStepLogs();
const showSkeleton = useDelayedFlag(() => isPending.value);
const saveMutation = useSaveSteps();
const rows = computed(() => logs.value ?? []);
const existingLogForDate = computed(() =>
    rows.value.find((r) => r.date === dateStr.value),
);
const savedSteps = computed(() => existingLogForDate.value?.steps.toString() ?? "");
const stepsInput = ref(savedSteps.value);
// Picking another day loads its count. When the logs change under the same day (a late load, a
// refetch, midnight), a count the user has typed stays.
watch([offset, savedSteps], ([day, saved], [previousDay, previousSaved]) => {
    if (day !== previousDay || stepsInput.value === previousSaved) stepsInput.value = saved;
});
const stepSeries = computed(() =>
    seriesLastDaysThroughSelectedDay(
        rows.value.map((r) => ({ date: r.date, value: r.steps })),
        dateStr.value,
    ),
);
const stepChart = computed(() => {
    const s = stepSeries.value;
    return buildTrackingBarChart(s.labels, s.values, "Steps");
});
const stepChartLabel = computed(() => trackingChartLabel("Steps per day", stepSeries.value));
const access = useShareAccess();
const canWrite = computed(() => access.can("tracking"));
const switcherShown = useSwitcherShown();
const handleSave = async () => {
    const n = Number.parseInt(stepsInput.value.replace(/\s/g, ""), 10);
    if (Number.isNaN(n) || n < 0) {
        toast.push("Enter a valid step count", "error");
        return;
    }
    // The day on screen now: it can roll over while the overwrite prompt is open.
    const date = dateStr.value;
    const existing = existingLogForDate.value;
    if (existing) {
        const dateLabel = formatDateLong(`${date}T12:00:00`);
        const confirmed = await dialogManager.confirm({
            title: "Overwrite steps?",
            message: `You already logged ${existing.steps.toLocaleString()} steps for ${dateLabel}. Are you sure you want to overwrite?`,
            confirmText: "Overwrite",
        });
        if (!confirmed) return;
    }
    // Optimistic: the chart and list update now; a failure rolls back with a Retry toast.
    saveMutation.mutate({ date, steps: n });
    toast.push("Saved", "success");
    stepsInput.value = n.toString();
};
</script>
<template>
    <Page title="Steps">
        <template v-if="switcherShown" #actions><ModuleOwnerSwitcher /></template>
        <Card v-if="canWrite">
            <form class="flex flex-col gap-3" @submit.prevent="handleSave">
                <Field label="Date">
                    <Input v-model="dateStr" type="date" />
                </Field>
                <Field label="Steps">
                    <Input v-model="stepsInput" inputmode="numeric" autocomplete="off" placeholder="e.g. 8420" />
                </Field>
                <Button type="submit" variant="primary" :disabled="isPending">Save</Button>
            </form>
        </Card>
        <ErrorState v-if="isError" :error="error" title="Couldn't load your step history" @retry="refetch()" />
        <template v-else-if="isPending">
            <Skeleton v-if="showSkeleton" shape="block" height="18rem" />
        </template>
        <Section v-else title="Previous">
            <div class="h-72 min-h-72 w-full min-w-0 lg:h-80 lg:min-h-80">
                <Chart type="bar" :data="stepChart.data" :options="stepChart.options" :label="stepChartLabel" class="h-full w-full" />
            </div>
        </Section>
    </Page>
</template>
