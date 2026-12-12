<script setup lang="ts">
import {
    CalendarRange,
    ChevronLeft,
    ChevronRight,
    Copy,
    Eraser,
    Plus,
} from "lucide-vue-next";
import {
    computed,
    onBeforeUnmount,
    onMounted,
    reactive,
    ref,
    watch,
} from "vue";
import { useRoute, useRouter } from "vue-router";
import {
    useDietDays,
    useDietLogsToday,
    useSavedMeals,
} from "~/api/diet/queries";
import {
    dayRef,
    useAddPlannedFromSavedAt,
    useCopyPlannedDay,
    useDeletePlannedMealAt,
    useReorderPlannedMealsAt,
} from "~/api/diet/mutations";
import { isTempId } from "~/api/diet/cache";
import { newClientId } from "~/api/ids";
import type { SavedMeal } from "~/api/diet/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import { useDayOffset } from "~/composables/useDayOffset";
import { withDietDayOffsetQuery } from "~/utils/dateUtil";
import { dietWeek, formatInt } from "~/pages/diet/home/dietDay";
import {
    Button,
    ErrorState,
    IconButton,
    Overlay,
    Page,
    SegmentedControl,
    Skeleton,
    useDelayedFlag,
    useIsDesktop,
} from "~/shared/ui";
import CopyDayOverlay from "./CopyDayOverlay.vue";
import CopyWeeksDialog from "./CopyWeeksDialog.vue";
import DayView from "./DayView.vue";
import MealRail from "./MealRail.vue";
import PlanDayColumn from "./PlanDayColumn.vue";
import { EMPTY_SELECTION, type Selection } from "./domain/mealRail";
import {
    buildPlanDay,
    formatWeekSummary,
    moveId,
    shortDayLabel,
    weekRangeLabel,
    weekSummary,
    type PlanDay,
} from "./domain/planWeek";

// `?offset=` is the selected day (0 = today, positive = past), as on /diet; its week is shown.
// `?view=day` opens that day; anything else is the week.
const offset = useDayOffset();
const route = useRoute();
const router = useRouter();
type View = "week" | "day";
const view = computed<View>({
    get: () => (route.query.view === "day" ? "day" : "week"),
    set: (v) => {
        const { view: _, ...rest } = route.query;
        void router.replace({
            query: v === "day" ? { ...rest, view: "day" } : rest,
        });
    },
});
const viewOptions: { label: string; value: View }[] = [
    { label: "Week", value: "week" },
    { label: "Day", value: "day" },
];

const week = computed(() => dietWeek(offset.value));
const queries = useDietDays(() => week.value.map((d) => d.offset));
const loading = computed(() => queries.value.some((q) => q.isPending));
const failed = computed(() => queries.value.find((q) => q.isError));
const showSkeleton = useDelayedFlag(loading);

const days = computed<PlanDay[]>(() =>
    week.value.map((d, i) => buildPlanDay(d, queries.value[i]?.data)),
);
const selectedDay = computed(
    () => days.value.find((d) => d.offset === offset.value) ?? days.value[0]!,
);
const summary = computed(() => formatWeekSummary(weekSummary(days.value)));
const isCurrentWeek = computed(() => week.value.some((d) => d.isToday));
const rangeLabel = computed(() =>
    weekRangeLabel(week.value[0]!.date, week.value[6]!.date),
);

const lastWeek = useDietLogsToday(() => offset.value + 7);
const lastWeekKcal = computed(() => {
    const kcal = lastWeek.data.value?.totalCalories;
    return kcal ? kcal : null;
});

function shiftWeek(delta: number) {
    offset.value += delta;
}
// One navigation: two replaces in a row would each start from the old query, and the second wins.
function openDay(day: PlanDay) {
    const { offset: _, ...rest } = route.query as Record<string, string>;
    void router.replace({
        query: withDietDayOffsetQuery(day.offset, { ...rest, view: "day" }),
    });
}

// ---- Meals and picking -----------------------------------------------------------------------
const {
    savedMeals,
    isPending: savedPending,
    error: savedError,
    refetch: refetchSaved,
} = useSavedMeals();
const selection = ref<Selection>(EMPTY_SELECTION);
const byId = computed(() => new Map(savedMeals.value.map((m) => [m.ID, m])));
const picked = computed(() =>
    selection.value.ids
        .map((id) => byId.value.get(id))
        .filter((m): m is SavedMeal => !!m),
);
// Columns are narrow: the button shows how many it adds; its label names them.
const addText = computed(() =>
    picked.value.length ? String(picked.value.length) : null,
);
const addLabel = computed(() => {
    if (!picked.value.length) return null;
    return picked.value.length === 1
        ? picked.value[0]!.name
        : `${picked.value.length} meals`;
});

const isDesktop = useIsDesktop();
const sheetOpen = ref(false);
const sheetOffset = ref<number | null>(null);
const sheetDay = computed(
    () => days.value.find((d) => d.offset === sheetOffset.value) ?? null,
);
const railTarget = (day: PlanDay | null) =>
    day
        ? {
              label: shortDayLabel(day.date),
              plannedKcal: day.planned.calories,
              targetKcal: day.target.calories,
          }
        : null;

function onKey(e: KeyboardEvent) {
    if (
        e.key === "Escape" &&
        selection.value.ids.length &&
        !sheetOpen.value &&
        !copyOpen.value &&
        !copyWeeksOpen.value
    )
        selection.value = EMPTY_SELECTION;
}
onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));
watch(isDesktop, (d) => {
    if (d) sheetOpen.value = false;
});

// ---- Edits (optimistic; each day's writes run in order) ---------------------------------------
const addMeal = useAddPlannedFromSavedAt();
const removeMeal = useDeletePlannedMealAt();
const reorder = useReorderPlannedMealsAt();
const copyDay = useCopyPlannedDay();
const busyDays = reactive(new Set<number>());
const busyMeals = reactive(new Set<number>());

function addMeals(day: PlanDay, meals: SavedMeal[]) {
    for (const sm of meals)
        addMeal.mutate({
            savedMeal: sm,
            ...dayRef(day.offset),
            client_id: newClientId(),
        });
}

function onColumnAdd(day: PlanDay) {
    if (picked.value.length) {
        addMeals(day, picked.value);
        return;
    }
    if (isDesktop.value) {
        openDay(day);
        return;
    }
    sheetOffset.value = day.offset;
    sheetOpen.value = true;
}

function remove(day: PlanDay, mealId: number) {
    if (isTempId(mealId)) return; // still saving
    removeMeal.mutate({
        plannedMealId: mealId,
        ...dayRef(day.offset),
        client_id: newClientId(),
    });
}

function sendOrder(day: PlanDay, ids: number[]) {
    reorder.mutate({ ids, ...dayRef(day.offset), client_id: newClientId() });
}
function move(day: PlanDay, index: number, dir: -1 | 1) {
    if (day.meals.some((m) => isTempId(m.id))) return; // reorder needs the server ids
    const ids = moveId(
        day.meals.map((m) => m.id),
        index,
        dir,
    );
    if (ids) sendOrder(day, ids);
}
function reorderTo(day: PlanDay, from: number, to: number) {
    if (from === to || day.meals.some((m) => isTempId(m.id))) return;
    const ids = day.meals.map((m) => m.id);
    const [id] = ids.splice(from, 1);
    ids.splice(to, 0, id!);
    sendOrder(day, ids);
}

async function clear(day: PlanDay) {
    const n = day.meals.length;
    const ok = await dialogManager.confirm({
        title: `Clear ${shortDayLabel(day.date)}?`,
        message: `Removes ${n} planned ${n === 1 ? "meal" : "meals"} (${formatInt(day.planned.calories)} kcal). Logged meals stay.`,
        confirmText: "Clear day",
        cancelText: "Cancel",
        tone: "danger",
    });
    if (!ok) return;
    for (const m of day.meals) remove(day, m.id);
}

async function copy(from: PlanDay, to: number[]) {
    if (!to.length) return;
    for (const o of to) busyDays.add(o);
    try {
        await copyDay.mutateAsync({ from: from.offset, to });
        toast.push(
            `Copied ${shortDayLabel(from.date)} to ${to.length} ${to.length === 1 ? "day" : "days"}`,
            "success",
        );
        copyOpen.value = false;
    } catch {
        toast.push("Couldn't copy that day", "error");
    } finally {
        for (const o of to) busyDays.delete(o);
    }
}

const copyWeeksOpen = ref(false);
const copyOpen = ref(false);
const copySource = ref<PlanDay | null>(null);
function onCopyTo(day: PlanDay) {
    copySource.value = day;
    copyOpen.value = true;
}
</script>

<template>
    <Page title="Plan meals" class="pb-above-tabbar lg:min-h-0 lg:flex-1 lg:pb-6">
        <template #meta>
            <span class="tabular-nums">{{
                isCurrentWeek ? "This week" : rangeLabel
            }}</span>
            <template v-if="summary && !loading">
                ·
                <span
                    :class="
                        summary.tone === 'warn'
                            ? 'text-warn'
                            : summary.tone === 'success'
                              ? 'text-success'
                              : ''
                    "
                    >{{ summary.text }}</span
                >
            </template>
        </template>
        <template #actions>
            <div class="hidden w-36 lg:block">
                <SegmentedControl
                    v-model="view"
                    :options="viewOptions"
                    label="View"
                    size="sm"
                />
            </div>
            <IconButton
                label="Previous week"
                variant="secondary"
                @click="shiftWeek(7)"
            >
                <ChevronLeft class="size-5" />
            </IconButton>
            <Button
                v-if="!isCurrentWeek"
                size="sm"
                variant="ghost"
                @click="offset = 0"
                >This week</Button
            >
            <span
                v-else
                class="hidden min-w-28 text-center text-sm text-fg-muted tabular-nums sm:inline"
                >{{ rangeLabel }}</span
            >
            <IconButton
                label="Next week"
                variant="secondary"
                @click="shiftWeek(-7)"
            >
                <ChevronRight class="size-5" />
            </IconButton>
        </template>

        <SegmentedControl
            v-model="view"
            class="lg:hidden"
            :options="viewOptions"
            label="View"
        />
        <div class="flex min-w-0 flex-col gap-6 lg:min-h-0 lg:flex-1 lg:flex-row">
            <aside
                class="hidden w-56 shrink-0 flex-col rounded-card border border-line bg-surface p-3 lg:flex 2xl:w-64"
            >
                <MealRail
                    v-model:selection="selection"
                    :saved-meals="savedMeals"
                    :pending="savedPending"
                    :error="savedError"
                    :mode="view === 'day' ? 'add' : 'select'"
                    :target="railTarget(view === 'day' ? selectedDay : null)"
                    @add="(meals) => addMeals(selectedDay, meals)"
                    @retry="refetchSaved()"
                />
            </aside>

            <div class="flex min-w-0 flex-1 flex-col gap-4 lg:min-h-0">
                <ErrorState
                    v-if="failed"
                    title="Couldn't load this week"
                    :error="failed.error"
                    @retry="queries.forEach((q) => q.isError && q.refetch())"
                />
                <template v-else-if="loading">
                    <div
                        v-if="showSkeleton"
                        class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:flex-1 lg:grid-cols-7 lg:grid-rows-1"
                        role="status"
                        aria-busy="true"
                    >
                        <span class="sr-only">Loading the week</span>
                        <Skeleton
                            v-for="i in 7"
                            :key="i"
                            shape="block"
                            height="12rem"
                        />
                    </div>
                </template>

                <template v-else-if="view === 'day'">
                    <div class="flex flex-wrap gap-2">
                        <Button
                            size="sm"
                            class="lg:hidden"
                            @click="
                                ((sheetOffset = selectedDay.offset),
                                (sheetOpen = true))
                            "
                        >
                            <template #icon-left
                                ><Plus class="size-4"
                            /></template>
                            Add meals
                        </Button>
                        <Button
                            size="sm"
                            variant="ghost"
                            :disabled="!selectedDay.meals.length"
                            @click="onCopyTo(selectedDay)"
                        >
                            <template #icon-left
                                ><Copy class="size-4"
                            /></template>
                            Copy to other days
                        </Button>
                        <Button
                            size="sm"
                            variant="ghost"
                            :disabled="!selectedDay.meals.length"
                            @click="clear(selectedDay)"
                        >
                            <template #icon-left
                                ><Eraser class="size-4"
                            /></template>
                            Clear day
                        </Button>
                    </div>
                    <DayView
                        class="lg:min-h-0 lg:flex-1 lg:overflow-y-auto"
                        :days="days"
                        :day="selectedDay"
                        :last-week-kcal="lastWeekKcal"
                        :busy-meal-ids="busyMeals"
                        @pick="(o) => (offset = o)"
                        @week="view = 'week'"
                        @remove="(id) => remove(selectedDay, id)"
                        @reorder="
                            (from, to) => reorderTo(selectedDay, from, to)
                        "
                    />
                </template>

                <template v-else>
                    <ol
                        class="m-0 grid list-none grid-cols-1 gap-2 p-0 sm:grid-cols-2 lg:min-h-0 lg:flex-1 lg:grid-cols-7 lg:grid-rows-1 lg:gap-1.5"
                        :aria-label="`Week of ${rangeLabel}`"
                    >
                        <li
                            v-for="(day, i) in days"
                            :key="day.key"
                            class="flex min-w-0 lg:min-h-0"
                        >
                            <PlanDayColumn
                                class="flex-1"
                                :day="day"
                                :previous="days[i - 1]"
                                :add-label="addLabel"
                                :add-text="addText"
                                :busy="busyDays.has(day.offset)"
                                :busy-meal-ids="busyMeals"
                                @open="openDay(day)"
                                @add="onColumnAdd(day)"
                                @copy-from-previous="
                                    days[i - 1] &&
                                    copy(days[i - 1]!, [day.offset])
                                "
                                @move="(idx, dir) => move(day, idx, dir)"
                                @remove="(id) => remove(day, id)"
                            />
                        </li>
                    </ol>
                    <div class="flex flex-wrap items-center gap-3">
                        <Button size="sm" @click="copyWeeksOpen = true">
                            <template #icon-left
                                ><CalendarRange class="size-4"
                            /></template>
                            Copy weeks forward…
                        </Button>
                        <span class="text-xs text-fg-muted"
                            >Repeat this week, or two in rotation, over the
                            weeks or months ahead.</span
                        >
                    </div>
                </template>
            </div>
        </div>

        <Overlay
            v-model:open="sheetOpen"
            :title="
                sheetDay
                    ? `Add to ${shortDayLabel(sheetDay.date)}`
                    : 'Add meals'
            "
            presentation="sheet"
        >
            <MealRail
                v-model:selection="selection"
                :saved-meals="savedMeals"
                :pending="savedPending"
                :error="savedError"
                mode="add"
                :target="railTarget(sheetDay)"
                @add="(meals) => sheetDay && addMeals(sheetDay, meals)"
                @retry="refetchSaved()"
            />
            <template #footer>
                <Button variant="primary" @click="sheetOpen = false"
                    >Done</Button
                >
            </template>
        </Overlay>
        <CopyWeeksDialog
            v-model:open="copyWeeksOpen"
            :sunday="week[0]!.offset"
        />
        <CopyDayOverlay
            v-model:open="copyOpen"
            :source="copySource"
            :pending="copyDay.isPending.value"
            @copy="(to) => copySource && copy(copySource, to)"
        />
    </Page>
</template>
