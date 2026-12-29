<script setup lang="ts">
import { ChevronLeft, ChevronRight, Clock } from "lucide-vue-next";
import { computed, ref } from "vue";
import { useMoveTimeBlock, useSaveTimeCategory } from "~/api/time/mutations";
import { useTimeCategories, useTimeDay } from "~/api/time/queries";
import type { TimeBlock, TimeKind } from "~/api/time/types";
import { useDayOffset } from "~/composables/useDayOffset";
import { Button, EmptyState, ErrorState, IconButton, Page, Skeleton, useDelayedFlag } from "~/shared/ui";
import { useIsDesktop } from "~/shared/ui/useIsDesktop";
import { toast } from "~/composables/toast/useToast";
import { formatYmd } from "~/utils/day";
import { nowWallTime, offsetToDate, todayYmd } from "~/utils/today";
import BlockDialog from "./BlockDialog.vue";
import CategoriesDialog from "./CategoriesDialog.vue";
import DayList from "./DayList.vue";
import DayTimeline from "./DayTimeline.vue";
import DayTotals from "./DayTotals.vue";
import NowCard from "./NowCard.vue";
import type { Range } from "./domain/drag";
import { draftOf, type BlockDraft } from "./domain/draft";
import { DAY_FROM, defaultSlot, formatRange, nowOn, spansOf, toLog, wallTimeOn } from "./domain/timeDay";

const STARTERS = ["Work", "Projects", "Gym", "Leisure", "Chores", "Sleep"];

const offset = useDayOffset();
const isDesktop = useIsDesktop();
const day = computed(() => offsetToDate(offset.value));
const isToday = computed(() => day.value === todayYmd());
const now = computed(() => nowOn(day.value, todayYmd(), nowWallTime()));

const categoriesQuery = useTimeCategories();
const dayQuery = useTimeDay(day);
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

const draft = ref<BlockDraft>();
const blockOpen = ref(false);
const categoriesOpen = ref(false);

function openDraft(d: BlockDraft) {
    draft.value = d;
    blockOpen.value = true;
}

const edit = (block: TimeBlock) => openDraft(draftOf(block, day.value));

function add(kind: TimeKind, slot?: Range) {
    const spans = kind === "planned" ? planned.value : actual.value;
    // With nothing there yet: plan from now, log the hour that just passed.
    const start = isToday.value && now.value !== null ? now.value - (kind === "actual" ? 60 : 0) : 9 * 60;
    openDraft({ kind, categoryId: null, label: "", plannedBlockId: null, ...(slot ?? defaultSlot(spans, Math.max(DAY_FROM, start))) });
}

const move = useMoveTimeBlock();
function change(before: TimeBlock, { from, to }: Range) {
    const on = day.value;
    const after = { ...before, starts_at: wallTimeOn(on, from), ends_at: wallTimeOn(on, to) };
    move.mutate({ day: on, before, after });
    toast.push({
        message: `Moved to ${formatRange(from, to)}`,
        tone: "success",
        action: { label: "Undo", onClick: () => move.mutate({ day: on, before: after, after: before }) },
    });
}

const createCategory = useSaveTimeCategory();
const starting = ref(false);
async function addStarters() {
    starting.value = true;
    try {
        for (const [i, name] of STARTERS.entries()) await createCategory.mutateAsync({ payload: { name, color: (i + 1) % STARTERS.length } });
    } catch {
        // The mutation's toast reports it; the ones added are listed.
    } finally {
        starting.value = false;
    }
}
</script>

<template>
    <Page title="Time" :links="[{ name: 'Categories', onClick: () => (categoriesOpen = true) }]">
        <div class="flex items-center justify-between gap-2 lg:justify-start">
            <IconButton label="Previous day" @click="offset += 1"><ChevronLeft /></IconButton>
            <h2 class="m-0 text-base font-semibold tabular-nums lg:min-w-48 lg:text-center" aria-live="polite">{{ dayLabel }}</h2>
            <IconButton label="Next day" @click="offset -= 1"><ChevronRight /></IconButton>
            <Button v-if="!isToday" size="sm" variant="ghost" @click="offset = 0">Today</Button>
        </div>
        <ErrorState v-if="failed" :error="failed.error.value" title="Couldn't load your time" @retry="failed.refetch()" />
        <template v-else-if="isPending">
            <Skeleton v-if="showSkeleton" shape="block" height="24rem" />
        </template>
        <EmptyState
            v-else-if="!categories.length || starting"
            :icon="Clock"
            title="What does your time go to?"
            :description="`Start with ${STARTERS.join(', ')}, or make your own categories. You can change them later.`"
        >
            <template #action>
                <div class="flex flex-wrap justify-center gap-2">
                    <Button @click="categoriesOpen = true">Make my own</Button>
                    <Button variant="primary" :loading="starting" @click="addStarters">Use these</Button>
                </div>
            </template>
        </EmptyState>
        <div v-else class="flex flex-col gap-6 lg:grid lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start">
            <div class="flex flex-col gap-6 lg:order-last">
                <NowCard v-if="showNow" :day :now="now!" :is-today="isToday" :planned :actual :categories="byId" @add="add" />
                <DayTotals v-if="isDesktop" :planned :actual :categories="byId" />
            </div>
            <DayTimeline v-if="isDesktop" :day :planned :actual :now="isToday ? now : null" :categories="byId" @edit="edit" @add="add" @change="change" />
            <template v-else>
                <DayList :key="day" :planned :actual :now :is-today="isToday" :categories="byId" @edit="edit" @add="add" />
                <DayTotals :planned :actual :categories="byId" />
            </template>
        </div>
        <BlockDialog v-if="draft" v-model:open="blockOpen" :day :initial="draft" :blocks :categories @edit-categories="categoriesOpen = true" />
        <CategoriesDialog v-model:open="categoriesOpen" :categories />
    </Page>
</template>
