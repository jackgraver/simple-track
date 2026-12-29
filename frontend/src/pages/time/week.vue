<script setup lang="ts">
import { MoreVertical } from "lucide-vue-next";
import { computed, ref } from "vue";
import { useTimeBlocks, useTimeCategories } from "~/api/time/queries";
import type { TimeKind } from "~/api/time/types";
import { useDayOffset } from "~/composables/useDayOffset";
import { Button, ErrorState, IconButton, Menu, Page, SegmentedControl, Skeleton, useDelayedFlag, type MenuItem } from "~/shared/ui";
import { useIsDesktop } from "~/shared/ui/useIsDesktop";
import { weekLandingOffset, withDietDayOffsetQuery } from "~/utils/dateUtil";
import { addDays, formatYmd, startOfWeek, type Ymd } from "~/utils/day";
import { dateToOffset, nowWallTime, offsetToDate, todayYmd } from "~/utils/today";
import { useRouter } from "vue-router";
import BlockDialog from "./BlockDialog.vue";
import CategoriesDialog from "./CategoriesDialog.vue";
import CopyDayDialog from "./CopyDayDialog.vue";
import DayTotals from "./DayTotals.vue";
import TimeNav from "./TimeNav.vue";
import TimeSetup from "./TimeSetup.vue";
import Timeline from "./Timeline.vue";
import WeekList from "./WeekList.vue";
import { fromLastWeek, weekDays } from "./domain/copyPlan";
import { spansOf, type Lane } from "./domain/timeDay";
import { useBlockEditor } from "./useBlockEditor";
import { useCopyPlan } from "./useCopyPlan";

const router = useRouter();
const offset = useDayOffset();
const isDesktop = useIsDesktop();
const sunday = computed(() => startOfWeek(offsetToDate(offset.value)));
const saturday = computed(() => addDays(sunday.value, 6));
const days = computed(() => weekDays(sunday.value));
const label = computed(() => [sunday.value, saturday.value].map((d) => formatYmd(d, { month: "short", day: "numeric" })).join(" – "));
const step = (by: 1 | -1) => (offset.value = weekLandingOffset(dateToOffset(sunday.value), by));

const categoriesQuery = useTimeCategories();
const weekQuery = useTimeBlocks(sunday, saturday);
const categories = computed(() => categoriesQuery.data.value ?? []);
const byId = computed(() => new Map(categories.value.map((c) => [c.id, c])));
const blocks = computed(() => weekQuery.data.value ?? []);
const isPending = computed(() => categoriesQuery.isPending.value || weekQuery.isPending.value);
const failed = computed(() => (categoriesQuery.isError.value ? categoriesQuery : weekQuery.isError.value ? weekQuery : null));
const showSkeleton = useDelayedFlag(() => isPending.value);

const kind = ref<TimeKind>("planned");
const kinds = [
    { label: "Plan", value: "planned" as const },
    { label: "Logged", value: "actual" as const },
];
const lanes = computed(() =>
    days.value.map((day) => ({ key: day, kind: kind.value, day, title: formatYmd(day, { weekday: "long", month: "short", day: "numeric" }) })),
);
const spans = (of: TimeKind) => days.value.flatMap((d) => spansOf(blocks.value, of, d));

const { open, form, edit, add, change } = useBlockEditor(
    () => blocks.value,
    () => ({ from: sunday.value, to: saturday.value }),
);
const categoriesOpen = ref(false);
const settingUp = ref(false);

const { copy, copying, repeat } = useCopyPlan();
const copyDay = ref<Ymd>();
const copyOpen = ref(false);
const links = computed(() => {
    const nextWeek = fromLastWeek(addDays(sunday.value, 7), todayYmd());
    const thisWeek = fromLastWeek(sunday.value, todayYmd());
    return [
        ...(thisWeek.length ? [{ name: "Copy last week here", onClick: () => copyWeek(thisWeek) }] : []),
        ...(nextWeek.length ? [{ name: "Copy to next week", onClick: async () => (await copyWeek(nextWeek)) && step(1) }] : []),
        { name: "Categories", onClick: () => (categoriesOpen.value = true) },
    ];
});
async function copyWeek(pairs: ReturnType<typeof fromLastWeek>) {
    if (copying.value) return false;
    kind.value = "planned";
    return copy(pairs);
}

const menuFor = (lane: Lane): MenuItem[] => [
    { key: "open", label: "Open day" },
    ...(isDesktop.value ? [{ key: "add", label: lane.kind === "planned" ? "Plan time" : "Log time" }] : []),
    { key: "copy", label: "Copy plan to…", disabled: !spansOf(blocks.value, "planned", lane.day).length },
];
function onMenu(key: string, { kind: of, day }: Lane) {
    if (key === "open") void router.push({ name: "time", query: withDietDayOffsetQuery(dateToOffset(day), {}) });
    if (key === "add") add(of, day);
    if (key === "copy") {
        copyDay.value = day;
        copyOpen.value = true;
    }
}
</script>

<template>
    <Page title="Time" :links>
        <TimeNav view="week" :label :is-current="days.includes(todayYmd())" @step="step" @today="offset = 0" />
        <ErrorState v-if="failed" :error="failed.error.value" title="Couldn't load your time" @retry="failed.refetch()" />
        <template v-else-if="isPending">
            <Skeleton v-if="showSkeleton" shape="block" height="24rem" />
        </template>
        <TimeSetup v-else-if="!categories.length || settingUp" v-model:adding="settingUp" @categories="categoriesOpen = true" />
        <template v-else>
            <SegmentedControl v-model="kind" class="lg:w-auto lg:self-start" :options="kinds" label="Show" />
            <Timeline
                v-if="isDesktop"
                :lanes
                :blocks
                :now="nowWallTime()"
                :px-per-hour="48"
                :repeat
                :categories="byId"
                @edit="(block, lane) => edit(block, lane.day)"
                @add="(lane, slot) => add(lane.kind, lane.day, slot)"
                @change="change"
            >
                <template #header="{ lane }">
                    <Button
                        size="sm"
                        variant="ghost"
                        :aria-label="`Open ${lane.title}`"
                        :to="{ name: 'time', query: withDietDayOffsetQuery(dateToOffset(lane.day), {}) }"
                        ><span :class="lane.day === todayYmd() ? 'text-accent' : ''">{{ formatYmd(lane.day, { weekday: "short", day: "numeric" }) }}</span></Button
                    >
                    <Menu :items="menuFor(lane)" @select="onMenu($event, lane)">
                        <IconButton :label="`Options for ${lane.title}`" size="sm"><MoreVertical class="size-4" /></IconButton>
                    </Menu>
                </template>
            </Timeline>
            <WeekList v-else :lanes :blocks :categories="byId" :menu-for="menuFor" @edit="(block, lane) => edit(block, lane.day)" @add="(lane) => add(lane.kind, lane.day)" @menu="onMenu" />
            <DayTotals class="lg:max-w-md" :planned="spans('planned')" :actual="spans('actual')" :categories="byId" />
        </template>
        <BlockDialog v-if="form" v-model:open="open" :day="form.day" :days :initial="form.draft" :blocks :categories @edit-categories="categoriesOpen = true" />
        <CopyDayDialog v-if="copyDay" v-model:open="copyOpen" :day="copyDay" />
        <CategoriesDialog v-model:open="categoriesOpen" :categories />
    </Page>
</template>
