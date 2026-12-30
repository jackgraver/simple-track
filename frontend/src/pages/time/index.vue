<script setup lang="ts">
import { computed, ref } from "vue";
import { useTimeBlocks, useTimeCategories } from "~/api/time/queries";
import { useDayOffset } from "~/composables/useDayOffset";
import { Button, ErrorState, Page, Skeleton, useDelayedFlag } from "~/shared/ui";
import { useIsDesktop } from "~/shared/ui/useIsDesktop";
import { formatYmd } from "~/utils/day";
import { nowWallTime, offsetToDate, todayYmd } from "~/utils/today";
import BlockDialog from "./BlockDialog.vue";
import CategoriesDialog from "./CategoriesDialog.vue";
import DayList from "./DayList.vue";
import DayTotals from "./DayTotals.vue";
import NowCard from "./NowCard.vue";
import TimeNav from "./TimeNav.vue";
import TimeSetup from "./TimeSetup.vue";
import Timeline from "./Timeline.vue";
import { nowOn, spansOf, toLog, type Lane } from "./domain/timeDay";
import { useBlockEditor } from "./useBlockEditor";

const offset = useDayOffset();
const isDesktop = useIsDesktop();
const day = computed(() => offsetToDate(offset.value));
const isToday = computed(() => day.value === todayYmd());
const now = computed(() => nowOn(day.value, todayYmd(), nowWallTime()));

const categoriesQuery = useTimeCategories();
const dayQuery = useTimeBlocks(day, day);
const categories = computed(() => categoriesQuery.data.value ?? []);
const byId = computed(() => new Map(categories.value.map((c) => [c.id, c])));
const blocks = computed(() => dayQuery.data.value ?? []);
const planned = computed(() => spansOf(blocks.value, "planned", day.value));
const actual = computed(() => spansOf(blocks.value, "actual", day.value));

const isPending = computed(() => categoriesQuery.isPending.value || dayQuery.isPending.value);
const failed = computed(() => (categoriesQuery.isError.value ? categoriesQuery : dayQuery.isError.value ? dayQuery : null));
const showSkeleton = useDelayedFlag(() => isPending.value);

/** A past day keeps the card while part of its plan has no answer yet. */
const showNow = computed(() => now.value !== null && (isToday.value || !!toLog(planned.value, actual.value, now.value)?.suggestion));

const dayLabel = computed(() => {
    const date = formatYmd(day.value, { weekday: "short", month: "short", day: "numeric" });
    return isToday.value ? `Today, ${date}` : date;
});

const lanes = computed((): (Lane & { title: string })[] => [
    { key: "planned", kind: "planned", day: day.value, title: "Plan" },
    { key: "actual", kind: "actual", day: day.value, title: "Logged" },
]);

const { open, form, edit, add, change } = useBlockEditor(
    () => blocks.value,
    () => ({ from: day.value, to: day.value }),
);
const categoriesOpen = ref(false);
const settingUp = ref(false);
</script>

<template>
    <Page title="Time" :links="[{ name: 'Categories', onClick: () => (categoriesOpen = true) }]">
        <TimeNav view="day" :label="dayLabel" :is-current="isToday" @step="(by) => (offset -= by)" @today="offset = 0" />
        <ErrorState v-if="failed" :error="failed.error.value" title="Couldn't load your time" @retry="failed.refetch()" />
        <template v-else-if="isPending">
            <Skeleton v-if="showSkeleton" shape="block" height="24rem" />
        </template>
        <TimeSetup v-else-if="!categories.length || settingUp" v-model:adding="settingUp" @categories="categoriesOpen = true" />
        <div v-else class="flex flex-col gap-6 lg:grid lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start">
            <div class="flex flex-col gap-6 lg:order-last">
                <NowCard v-if="showNow" :day :now="now!" :is-today="isToday" :planned :actual :categories="byId" @add="(kind, slot) => add(kind, day, slot)" />
                <DayTotals v-if="isDesktop" :planned :actual :categories="byId" />
            </div>
            <Timeline
                v-if="isDesktop"
                :lanes
                :blocks
                :now="nowWallTime()"
                :px-per-hour="60"
                :categories="byId"
                @edit="(block) => edit(block, day)"
                @add="(lane, slot) => add(lane.kind, day, slot)"
                @change="change"
            >
                <template #header="{ lane }">
                    <h2 class="m-0 text-base font-semibold">{{ lane.title }}</h2>
                    <Button size="sm" variant="ghost" :aria-label="`Add to ${lane.title.toLowerCase()}`" @click="add(lane.kind, day)">Add</Button>
                </template>
            </Timeline>
            <template v-else>
                <DayList :key="day" :planned :actual :now :is-today="isToday" :categories="byId" @edit="(block) => edit(block, day)" @add="(kind, slot) => add(kind, day, slot)" />
                <DayTotals :planned :actual :categories="byId" />
            </template>
        </div>
        <BlockDialog v-if="form" v-model:open="open" :day="form.day" :initial="form.draft" :blocks :categories @edit-categories="categoriesOpen = true" />
        <CategoriesDialog v-model:open="categoriesOpen" :categories />
    </Page>
</template>
