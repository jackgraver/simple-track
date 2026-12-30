<script setup lang="ts">
import {
    ArrowDown,
    ArrowUp,
    CalendarRange,
    ChevronLeft,
    ChevronRight,
    Copy,
    Eraser,
    Plus,
    Trash2,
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
    useSavedMeals,
} from "~/api/diet/queries";
import {
    useAddPlannedFromSavedAt,
    useCopyPlannedDayAt,
    useUndoPlannedCopy,
    useDeletePlannedMealAt,
    useReorderPlannedMealsAt,
    useRestorePlannedMealsAt,
} from "~/api/diet/mutations";
import { isTempId } from "~/api/diet/cache";
import { newClientId } from "~/api/ids";
import type { SavedMeal } from "~/api/diet/types";
import { useDayOffset } from "~/composables/useDayOffset";
import { withDietDayOffsetQuery } from "~/utils/dateUtil";
import { dietWeek } from "~/pages/diet/home/domain/dietDay";
import { useGymWeek } from "~/pages/gym/home/useGymWeek";
import {
    Button,
    ErrorState,
    IconButton,
    Overlay,
    Page,
    Popover,
    SegmentedControl,
    Skeleton,
    useDelayedFlag,
    useIsDesktop,
} from "~/shared/ui";
import CopyDayDialog from "./CopyDayDialog.vue";
import CopyWeeksDialog from "./CopyWeeksDialog.vue";
import CreateMealDialog from "./CreateMealDialog.vue";
import DayView from "./DayView.vue";
import MealPeekCard from "./MealPeekCard.vue";
import MealRail from "./MealRail.vue";
import PlanDayColumn from "./PlanDayColumn.vue";
import { toast } from "~/composables/toast/useToast";
import { EMPTY_SELECTION, type Selection } from "./domain/mealRail";
import type { DayWorkout, PlannedRow } from "./domain/planWeek";
import {
    buildPlanDay,
    formatWeekSummary,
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
// The week, then the same weekday a week earlier for the "last week" comparison.
const dietDays = useDietDays(() => [...week.value.map((d) => d.offset), offset.value + 7]);
const loading = dietDays.isPending;
const failed = dietDays.error;
const showSkeleton = useDelayedFlag(loading);

const days = computed<PlanDay[]>(() =>
    week.value.map((d, i) => buildPlanDay(d, dietDays.days.value[i])),
);
const selectedDay = computed(
    () => days.value.find((d) => d.offset === offset.value) ?? days.value[0]!,
);
const summary = computed(() => formatWeekSummary(weekSummary(days.value)));
// A non-breaking space keeps the line's height while loading or with nothing to say, so the title doesn't move.
const summaryText = computed(() => (!loading.value && summary.value?.text) || "\u00a0");
const summaryClass = computed(() => {
    if (loading.value) return "";
    const tone = summary.value?.tone;
    return tone === "warn" ? "text-warn" : tone === "success" ? "text-success" : "";
});
const isCurrentWeek = computed(() => week.value.some((d) => d.isToday));
const rangeLabel = computed(() =>
    weekRangeLabel(week.value[0]!.key, week.value[6]!.key),
);

const lastWeekKcal = computed(() => {
    const kcal = dietDays.days.value[week.value.length]?.totalCalories;
    return kcal ? kcal : null;
});

// What the active gym program has on each day (what was logged, for past days).
const gym = useGymWeek(offset);
const workouts = computed(() => {
    const map = new Map<number, DayWorkout>();
    if (!gym.activeProgram.value) return map;
    for (const d of gym.days.value)
        map.set(d.offset, { names: d.routines.join(" + "), trained: d.trained });
    return map;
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
              label: shortDayLabel(day.key),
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

// Edits are optimistic; each day's writes run in order.
const addMeal = useAddPlannedFromSavedAt();
const removeMeal = useDeletePlannedMealAt();
const restoreMeals = useRestorePlannedMealsAt();
const reorder = useReorderPlannedMealsAt();
const copyDay = useCopyPlannedDayAt();
const undoCopy = useUndoPlannedCopy();
const busyMeals = reactive(new Set<number>());

const justAdded = reactive(new Map<number, ReturnType<typeof setTimeout>>());
function flashAdded(offset: number) {
    clearTimeout(justAdded.get(offset));
    justAdded.set(
        offset,
        setTimeout(() => justAdded.delete(offset), 1200),
    );
}
onBeforeUnmount(() => justAdded.forEach((t) => clearTimeout(t)));

function addMeals(day: PlanDay, meals: SavedMeal[]) {
    for (const sm of meals)
        addMeal.mutate({
            savedMeal: sm,
            date: day.key,
            client_id: newClientId(),
        });
    if (meals.length) flashAdded(day.offset);
}

// One peek popover for every meal in the week: it moves between meals instead of reopening.
const peek = ref<{ offset: number; mealId: number; el: HTMLElement } | null>(
    null,
);
const peekOpen = computed({
    get: () => peek.value !== null,
    set: (v) => {
        if (!v) peek.value = null;
    },
});
const peekTarget = computed(() => {
    if (!peek.value) return null;
    const day = days.value.find((d) => d.offset === peek.value!.offset);
    const index = day?.meals.findIndex((m) => m.id === peek.value!.mealId) ?? -1;
    return day && index >= 0 ? { day, index, meal: day.meals[index]! } : null;
});
watch(peekTarget, (t) => {
    if (!t) peek.value = null;
});
watch(view, () => (peek.value = null));
function onPeek(day: PlanDay, mealId: number, el: HTMLElement) {
    const same = peek.value?.offset === day.offset && peek.value.mealId === mealId;
    peek.value = same ? null : { offset: day.offset, mealId, el };
}
function peekMove(dir: -1 | 1) {
    const t = peekTarget.value;
    peek.value = null;
    if (t) reorderTo(t.day, t.index, t.index + dir);
}
function peekRemove() {
    const t = peekTarget.value;
    peek.value = null;
    if (t) remove(t.day, t.meal.id);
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

/**
 * Gone at once, with Undo straight away: it queues behind the deletes (same day scope). Undo restores
 * rows by id, so it's only offered when none of them was still saving.
 */
function removeRows(day: PlanDay, rows: PlannedRow[], message: string) {
    const removable = rows.filter((r) => r.ref);
    if (!removable.length) return;
    const planned = dietDays.days.value[days.value.indexOf(day)]?.day.plannedMeals ?? [];
    const restorable = planned.filter((p) => !isTempId(p.ID) && removable.some((r) => r.id === p.ID));
    for (const { id, ref } of removable) {
        if (ref) removeMeal.mutate({ plannedMealId: id, ref, date: day.key, client_id: newClientId() });
    }
    toast.push({
        message,
        action:
            restorable.length === removable.length
                ? { label: "Undo", onClick: () => restoreMeals.mutate({ date: day.key, rows: restorable }) }
                : undefined,
    });
}

function remove(day: PlanDay, mealId: number) {
    const row = day.meals.find((m) => m.id === mealId);
    if (row) removeRows(day, [row], `Removed ${row.name} from ${shortDayLabel(day.key)}`);
}

function clear(day: PlanDay) {
    removeRows(day, day.meals, `Cleared ${shortDayLabel(day.key)}`);
}

const canReorder = (day: PlanDay) => day.meals.every((m) => m.ref);

function reorderTo(day: PlanDay, from: number, to: number) {
    if (from === to || !canReorder(day)) return;
    const meals = [...day.meals];
    const [moved] = meals.splice(from, 1);
    meals.splice(to, 0, moved!);
    reorder.mutate({
        ids: meals.map((m) => m.id),
        refs: meals.flatMap((m) => m.ref ?? []),
        date: day.key,
        client_id: newClientId(),
    });
}

function copyFromPrevious(from: PlanDay, to: PlanDay) {
    if (from.meals.some((m) => isTempId(m.id))) return; // the server would copy without them
    copyDay.mutate(
        { date: to.key, fromDate: from.key, rows: from.meals.map((m) => ({ meal: m.meal })), client_id: newClientId() },
        {
            onSuccess: (res) =>
                toast.push({
                    message: `Copied ${shortDayLabel(from.key)} to ${shortDayLabel(to.key)}`,
                    tone: "success",
                    action: {
                        label: "Undo",
                        onClick: () =>
                            undoCopy.mutate(res, {
                                onSuccess: () => toast.push("Copy undone"),
                                onError: () => toast.push("Couldn't undo the copy", "error"),
                            }),
                    },
                }),
        },
    );
}

const copyWeeksOpen = ref(false);
const copyOpen = ref(false);
const copySource = ref<PlanDay | null>(null);
// Create meal: from Day view (or the mobile sheet) it can go straight onto that day; from the
// week it comes back picked, ready for a day's add button.
const createOpen = ref(false);
const createDay = computed<PlanDay | null>(() => {
    if (sheetOpen.value && sheetDay.value) return sheetDay.value;
    return view.value === "day" ? selectedDay.value : null;
});
const createTarget = computed(() =>
    createDay.value ? { label: shortDayLabel(createDay.value.key) } : null,
);
function onCreated(meal: SavedMeal, addToTarget: boolean) {
    if (addToTarget && createDay.value) addMeals(createDay.value, [meal]);
    else selection.value = { ids: [meal.ID], anchor: meal.ID };
}

function onCopyTo(day: PlanDay) {
    copySource.value = day;
    copyOpen.value = true;
}
</script>

<template>
    <Page title="Plan meals" class="pb-above-tabbar lg:min-h-0 lg:flex-1 lg:pb-6">
        <template #meta>
            <span :class="summaryClass">{{ summaryText }}</span>
        </template>
        <template #actions>
            <span class="hidden lg:contents">
                <Button
                    v-if="view === 'week'"
                    size="sm"
                    @click="copyWeeksOpen = true"
                >
                    <template #icon-left
                        ><CalendarRange class="size-4"
                    /></template>
                    Copy weeks
                </Button>
                <template v-else>
                    <Button
                        size="sm"
                        :disabled="!selectedDay.copyable"
                        @click="onCopyTo(selectedDay)"
                    >
                        <template #icon-left><Copy class="size-4" /></template>
                        Copy day
                    </Button>
                    <Button
                        size="sm"
                        :disabled="!selectedDay.meals.length"
                        @click="clear(selectedDay)"
                    >
                        <template #icon-left
                            ><Eraser class="size-4"
                        /></template>
                        Clear day
                    </Button>
                </template>
            </span>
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
            <span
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
            <Button
                v-if="!isCurrentWeek"
                size="sm"
                variant="ghost"
                @click="offset = 0"
                >Today</Button
            >
        </template>

        <div class="flex flex-col gap-3 lg:hidden">
            <SegmentedControl
                v-model="view"
                :options="viewOptions"
                label="View"
            />
            <div class="flex flex-wrap gap-2">
                <template v-if="view === 'week'">
                    <Button size="sm" @click="copyWeeksOpen = true">
                        <template #icon-left
                            ><CalendarRange class="size-4"
                        /></template>
                        Copy weeks
                    </Button>
                </template>
                <template v-else>
                    <Button
                        size="sm"
                        @click="
                            ((sheetOffset = selectedDay.offset),
                            (sheetOpen = true))
                        "
                    >
                        <template #icon-left><Plus class="size-4" /></template>
                        Add meals
                    </Button>
                    <Button
                        size="sm"
                        :disabled="!selectedDay.copyable"
                        @click="onCopyTo(selectedDay)"
                    >
                        <template #icon-left><Copy class="size-4" /></template>
                        Copy day
                    </Button>
                    <Button
                        size="sm"
                        :disabled="!selectedDay.meals.length"
                        @click="clear(selectedDay)"
                    >
                        <template #icon-left
                            ><Eraser class="size-4"
                        /></template>
                        Clear day
                    </Button>
                </template>
            </div>
        </div>
        <div class="flex min-w-0 flex-col gap-6 lg:min-h-0 lg:flex-1 lg:flex-row">
            <aside
                class="hidden w-60 shrink-0 flex-col rounded-card border border-line bg-surface p-3 lg:flex 2xl:w-72"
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
                    @create="createOpen = true"
                />
            </aside>

            <div class="flex min-w-0 flex-1 flex-col gap-4 lg:min-h-0">
                <ErrorState
                    v-if="failed"
                    title="Couldn't load this week"
                    :error="failed"
                    @retry="dietDays.refetch()"
                />
                <template v-else-if="loading">
                    <div
                        v-if="showSkeleton"
                        class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:min-h-0 lg:flex-1 lg:grid-cols-7 lg:grid-rows-1 lg:gap-1.5"
                        role="status"
                        aria-busy="true"
                    >
                        <span class="sr-only">Loading the week</span>
                        <div
                            v-for="i in 7"
                            :key="i"
                            class="flex min-h-48 flex-col gap-2 rounded-card border border-line bg-surface p-2 max-lg:p-3"
                            aria-hidden="true"
                        >
                            <Skeleton shape="line" width="50%" />
                            <Skeleton shape="block" height="0.25rem" />
                            <Skeleton shape="line" width="70%" />
                            <span class="flex-1"></span>
                            <Skeleton shape="block" height="2rem" />
                        </div>
                    </div>
                </template>

                <template v-else-if="view === 'day'">
                    <DayView
                        class="lg:min-h-0 lg:flex-1 lg:overflow-y-auto"
                        :days="days"
                        :day="selectedDay"
                        :last-week-kcal="lastWeekKcal"
                        :workouts="workouts"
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
                                :previous-has-meals="!!days[i - 1]?.copyable"
                                :add-label="addLabel"
                                :add-text="addText"
                                :busy-meal-ids="busyMeals"
                                :peek-id="peek?.offset === day.offset ? peek.mealId : null"
                                :added="justAdded.has(day.offset)"
                                :workout="workouts.get(day.offset) ?? null"
                                @peek="(id, el) => onPeek(day, id, el)"
                                @open="openDay(day)"
                                @add="onColumnAdd(day)"
                                @copy-from-previous="
                                    days[i - 1] &&
                                    copyFromPrevious(days[i - 1]!, day)
                                "
                                :can-reorder="canReorder(day)"
                                @reorder="(from, to) => reorderTo(day, from, to)"
                                @remove="(id) => remove(day, id)"
                            />
                        </li>
                    </ol>
                </template>
            </div>
        </div>

        <Overlay
            v-model:open="sheetOpen"
            :title="
                sheetDay
                    ? `Add to ${shortDayLabel(sheetDay.key)}`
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
                @create="createOpen = true"
            />
            <template #footer>
                <Button variant="primary" @click="sheetOpen = false"
                    >Done</Button
                >
            </template>
        </Overlay>
        <Popover
            v-model:open="peekOpen"
            :reference="peek?.el ?? null"
            keep-open-on="[data-peek-anchor]"
            :label="peekTarget?.meal.name"
            :side="isDesktop ? 'right' : 'bottom'"
            align="start"
        >
            <MealPeekCard
                v-if="peekTarget"
                :meal="{
                    name: peekTarget.meal.name,
                    items: peekTarget.meal.meal?.items,
                }"
                :macros="peekTarget.meal.macros"
            >
                <Button
                    size="sm"
                    :disabled="peekTarget.index === 0"
                    @click="peekMove(-1)"
                >
                    <template #icon-left><ArrowUp class="size-4" /></template>
                    Earlier
                </Button>
                <Button
                    size="sm"
                    :disabled="
                        peekTarget.index === peekTarget.day.meals.length - 1
                    "
                    @click="peekMove(1)"
                >
                    <template #icon-left><ArrowDown class="size-4" /></template>
                    Later
                </Button>
                <Button
                    size="sm"
                    variant="danger"
                    @click="peekRemove()"
                >
                    <template #icon-left><Trash2 class="size-4" /></template>
                    Remove
                </Button>
            </MealPeekCard>
        </Popover>
        <CreateMealDialog
            v-model:open="createOpen"
            :target="createTarget"
            @created="onCreated"
        />
        <CopyWeeksDialog
            v-model:open="copyWeeksOpen"
            :sunday="week[0]!.offset"
        />
        <CopyDayDialog
            v-model:open="copyOpen"
            :source="copySource"
            :sunday="week[0]!.offset"
        />
    </Page>
</template>
