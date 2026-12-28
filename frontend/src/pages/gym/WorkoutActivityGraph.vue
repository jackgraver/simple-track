<script setup lang="ts">
import { computed, ref, watch, nextTick } from "vue";
import { useRouter } from "vue-router";
import { ROLLING_YEAR_ACTIVITY, useWorkoutActivity } from "~/api/workout/queries";
import type { WorkoutActivityOpts } from "~/api/workout/types";
import { ErrorState, SegmentedControl, Skeleton, useDelayedFlag } from "~/shared/ui";
import { formatDateLong, withDietDayOffsetQuery } from "~/utils/dateUtil";
import { dateToOffset } from "~/api/workout/dates";
import { addDays, startOfWeek, type Ymd } from "~/utils/day";
import { todayYmd } from "~/utils/today";

const router = useRouter();

type ViewMode = "year" | "weeks52";

const viewMode = ref<ViewMode>("weeks52");
const scrollContainer = ref<HTMLElement | null>(null);

const activityOpts = computed<WorkoutActivityOpts>(() => {
    if (viewMode.value === "year") {
        return { mode: "year", weeks: null, days: null };
    }
    return ROLLING_YEAR_ACTIVITY;
});

const { data, isPending, isError, error, refetch } = useWorkoutActivity(activityOpts);
const showSkeleton = useDelayedFlag(() => isPending.value);
const viewOptions: { label: string; value: ViewMode }[] = [
    { label: "This year", value: "year" },
    { label: "52 weeks", value: "weeks52" },
];

const activeSet = computed(() => new Set(data.value?.active_dates ?? []));

const todayKey = computed(() => todayYmd());

const gridCells = computed(() => {
    const res = data.value;
    if (!res?.range?.start || !res?.range?.end) return [];
    const gridEnd = addDays(startOfWeek(res.range.end), 6);
    const cells: {
        key: Ymd;
        isFuture: boolean;
        isPast: boolean;
        active: boolean;
    }[] = [];
    for (let k = startOfWeek(res.range.start); k <= gridEnd; k = addDays(k, 1)) {
        const isFuture = k > todayKey.value;
        const isPast = k < todayKey.value;
        const active = activeSet.value.has(k);
        cells.push({ key: k, isFuture, isPast, active });
    }
    return cells;
});

const todayWeekIndex = computed(() => {
    const tk = todayKey.value;
    const idx = gridCells.value.findIndex((c) => c.key === tk);
    if (idx < 0) return -1;
    return Math.floor(idx / 7);
});

function scrollToToday() {
    nextTick(() => {
        const el = scrollContainer.value;
        if (!el) return;
        const weekIdx = todayWeekIndex.value;
        if (weekIdx < 0) {
            el.scrollLeft = el.scrollWidth;
            return;
        }
        const cellSize = 10;
        const gap = 3;
        const targetX = weekIdx * (cellSize + gap);
        const maxScroll = el.scrollWidth - el.clientWidth;
        el.scrollLeft = Math.min(targetX, maxScroll);
    });
}

function cellClass(c: {
    isFuture: boolean;
    isPast: boolean;
    active: boolean;
}): string {
    if (c.active) {
        return "bg-success";
    }
    if (c.isFuture) {
        return "bg-surface-2";
    }
    return "bg-surface-3";
}

function goToGymDay(day: Ymd) {
    router.push({
        name: "gym",
        query: withDietDayOffsetQuery(dateToOffset(day), {}),
    });
}

watch(gridCells, () => scrollToToday());
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-2">
        <div class="flex items-center justify-between gap-3">
            <p class="m-0 text-sm text-fg-muted">Activity</p>
            <div class="w-52">
                <SegmentedControl v-model="viewMode" label="Activity range" :options="viewOptions" />
            </div>
        </div>
        <ErrorState v-if="isError" compact :error="error" title="Couldn't load activity" @retry="refetch()" />
        <template v-else-if="isPending">
            <Skeleton v-if="showSkeleton" shape="block" height="6rem" />
        </template>
        <div v-else ref="scrollContainer" class="w-full min-w-0 overflow-x-auto">
            <div class="grid w-max grid-flow-col grid-rows-7 gap-[3px]" role="grid" aria-label="Workout activity">
                <!-- eslint-disable-next-line vue/no-restricted-html-elements -- heatmap cell (10px square), not a button style -->
                <button
                    v-for="(c, i) in gridCells"
                    :key="c.key + '-' + i"
                    type="button"
                    role="gridcell"
                    class="size-[10px] min-h-0 cursor-pointer rounded-sm border-0 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent"
                    :class="cellClass(c)"
                    :title="formatDateLong(c.key)"
                    :aria-label="formatDateLong(c.key)"
                    @click="goToGymDay(c.key)"
                />
            </div>
        </div>
    </div>
</template>
