<script setup lang="ts">
import { Check, Plus } from "lucide-vue-next";
import { computed } from "vue";
import { formatInt } from "~/pages/diet/home/domain/dietDay";
import CountUp from "~/pages/diet/components/macrobar/CountUp.vue";
import PlanDivider from "./PlanDivider.vue";
import { Button, IconSwap, Sortable, SortableItem } from "~/shared/ui";
import { runningTotals, shortDayLabel, sumMacros, weekdayShort, type DayWorkout, type PlanDay } from "./domain/planWeek";

const props = defineProps<{
    day: PlanDay;
    previous?: PlanDay;
    /** Counts logged meals, which `previous.meals` leaves out but a copy includes. */
    previousHasMeals: boolean;
    /** The picked meals, for the add button: their summary for its label, and the short text it shows. */
    addLabel: string | null;
    addText: string | null;
    busyMealIds: Set<number>;
    /** Temp (unsaved) meals can't be reordered yet. */
    canReorder: boolean;
    /** The meal whose peek is open, if it's on this day. */
    peekId: number | null;
    /** Just added to: the add button confirms it for a moment. */
    added: boolean;
    /** Null without an active gym program. */
    workout: DayWorkout | null;
}>();

const emit = defineEmits<{
    open: [];
    add: [];
    copyFromPrevious: [];
    reorder: [from: number, to: number];
    remove: [mealId: number];
    peek: [mealId: number, el: HTMLElement];
}>();

const label = computed(() => shortDayLabel(props.day.date));
/** A past day whose routine wasn't logged. */
const missedWorkout = computed(() => !!props.workout?.names && props.day.isPast && !props.workout.trained);
const canCopyPrevious = computed(
    () =>
        !props.day.meals.length &&
        !props.day.logged.length &&
        !!props.previous &&
        (props.previous.meals.length > 0 || props.previousHasMeals),
);

const pct = (value: number, target: number) => (target > 0 ? Math.min(100, (value / target) * 100) : 0);
const MACROS = [
    { key: "protein", short: "P", cls: "text-macro-protein", bar: "bg-macro-protein", align: "items-start text-left" },
    { key: "carbs", short: "C", cls: "text-macro-carbs", bar: "bg-macro-carbs", align: "items-center text-center" },
    { key: "fat", short: "F", cls: "text-macro-fat", bar: "bg-macro-fat", align: "items-end text-right" },
] as const;
const running = computed(() => runningTotals(props.day.meals, sumMacros(props.day.logged.map((m) => m.macros))));
const macros = computed(() =>
    MACROS.map((m) => ({ ...m, value: props.day.planned[m.key], fill: pct(props.day.planned[m.key], props.day.target[m.key]) })),
);
</script>

<template>
    <section
        :aria-label="label"
        class="flex min-w-0 flex-col gap-2 rounded-card border bg-surface p-2 max-lg:p-3 lg:min-h-0"
        :class="day.isToday ? 'border-line-strong' : 'border-line'"
    >
        <h3 class="m-0 text-base font-semibold">
            <Button
                variant="ghost"
                size="sm"
                class="w-full flex-col items-stretch gap-1.5 px-1.5 py-1.5 text-left"
                :aria-label="`Open ${label}`"
                @click="emit('open')"
            >
                <span class="flex flex-wrap items-baseline gap-x-1.5 whitespace-normal">
                    <span :class="day.isPast ? 'text-fg-muted' : 'text-fg'">{{ label }}</span>
                    <span v-if="day.isToday" class="text-2xs font-medium text-fg-muted">Today</span>
                    <span
                        v-if="workout?.names"
                        class="ml-auto min-w-0 truncate text-2xs font-medium"
                        :class="missedWorkout ? 'text-fg-subtle' : 'text-accent'"
                        :title="missedWorkout ? `${workout.names} (missed)` : workout.names"
                        >{{ workout.names }}</span
                    >
                </span>
                <span class="block h-1 overflow-hidden rounded-full bg-surface-3" aria-hidden="true">
                    <span
                        class="block h-full rounded-full"
                        :class="day.status === 'over' ? 'bg-warn-fill' : 'bg-macro-calories'"
                        :style="{ width: `${pct(day.planned.calories, day.target.calories || day.planned.calories)}%` }"
                    ></span>
                </span>
                <span class="text-xs font-normal whitespace-normal text-fg-muted tabular-nums"
                    ><CountUp :value="day.planned.calories" /><template v-if="day.target.calories > 0">
                        / {{ formatInt(day.target.calories) }}</template
                    ><span class="lg:max-2xl:sr-only"> kcal</span></span
                >
                <span class="grid grid-cols-3 gap-1.5">
                    <span
                        v-for="m in macros"
                        :key="m.key"
                        class="flex min-w-0 flex-col gap-0.5"
                        :class="m.align"
                    >
                        <span class="truncate text-2xs font-normal tabular-nums">
                            <CountUp :value="m.value" class="font-medium" :class="m.cls" /><span class="text-fg-muted lg:max-2xl:sr-only">{{ m.short }}</span>
                        </span>
                        <span class="block h-0.5 w-full overflow-hidden rounded-full bg-surface-3">
                            <span class="block h-full rounded-full" :class="m.bar" :style="{ width: `${m.fill}%` }"></span>
                        </span>
                    </span>
                </span>
            </Button>
        </h3>

        <template v-if="day.logged.length">
            <PlanDivider as="h4" class="px-1 text-2xs font-semibold tracking-wide text-fg-muted uppercase">Logged</PlanDivider>
            <ul class="m-0 flex list-none flex-col gap-0.5 p-0" :aria-label="`${label} logged meals`">
                <li
                    v-for="meal in day.logged"
                    :key="meal.id"
                    class="flex min-w-0 flex-wrap items-baseline justify-between gap-x-1.5 rounded-control px-1.5 py-1"
                >
                    <span class="flex min-w-0 items-baseline gap-1 text-sm break-words text-fg-muted lg:text-xs"
                        ><Check class="size-3 shrink-0 self-center text-success" aria-hidden="true" /><span class="line-clamp-2">{{ meal.name }}</span></span
                    >
                    <span class="text-2xs text-fg-muted tabular-nums"
                        >{{ formatInt(meal.macros.calories) }}<span class="lg:max-2xl:sr-only"> kcal</span></span
                    >
                </li>
            </ul>
        </template>

        <PlanDivider v-if="day.meals.length" as="h4" class="px-1 text-2xs font-semibold tracking-wide text-fg-muted uppercase">{{
            day.logged.length ? "Still planned" : "Meals"
        }}</PlanDivider>
        <Sortable v-if="day.meals.length" @reorder="(from, to) => emit('reorder', from, to)">
            <ol class="m-0 flex list-none flex-col gap-0.5 p-0 lg:min-h-0 lg:overflow-y-auto" :aria-label="`${label} meals`">
                <SortableItem
                    v-for="(meal, index) in day.meals"
                    :id="meal.id"
                    :key="meal.id"
                    :index
                    :disabled="!canReorder || busyMealIds.has(meal.id)"
                    tag="li"
                    class="min-w-0"
                >
                    <Button
                        data-peek-anchor
                        variant="ghost"
                        size="sm"
                        class="w-full min-w-0 flex-col items-stretch gap-0 rounded-control border bg-surface-2 px-1.5 py-1 text-left transition-opacity duration-150 hover:border-line-strong"
                        :class="[busyMealIds.has(meal.id) ? 'opacity-60' : '', peekId === meal.id ? 'border-line-strong' : 'border-line']"
                        :disabled="busyMealIds.has(meal.id)"
                        :aria-expanded="peekId === meal.id"
                        :aria-label="`${index + 1}. ${meal.name}, ${formatInt(meal.macros.calories)} kcal. Options`"
                        aria-keyshortcuts="Delete"
                        @click="(e: MouseEvent) => emit('peek', meal.id, e.currentTarget as HTMLElement)"
                        @keydown.delete.prevent="emit('remove', meal.id)"
                    >
                        <span class="flex flex-wrap items-baseline justify-between gap-x-1.5">
                            <span class="line-clamp-2 text-sm font-medium break-words whitespace-normal text-fg lg:text-xs">{{ meal.name }}</span>
                            <span class="text-2xs font-normal text-fg-muted tabular-nums"
                                >{{ formatInt(meal.macros.calories) }}<span class="lg:max-2xl:sr-only"> kcal</span></span
                            >
                        </span>
                        <span class="grid grid-cols-3 gap-1.5 text-2xs font-normal tabular-nums">
                            <span v-for="m in MACROS" :key="m.key" class="min-w-0 truncate" :class="m.align"
                                ><span :class="m.cls">{{ formatInt(meal.macros[m.key]) }}</span><span class="text-fg-muted">{{ m.short }}</span></span
                            >
                        </span>
                    </Button>
                    <PlanDivider
                        v-if="index < day.meals.length - 1"
                        class="px-1 pt-0.5 text-2xs text-fg-muted tabular-nums"
                        ><span
                            ><span aria-hidden="true">→ </span><span class="sr-only">Day total after it: </span>{{ formatInt(running[index]!.calories)
                            }}<span class="sr-only"> kcal</span></span
                        ></PlanDivider
                    >
                </SortableItem>
            </ol>
        </Sortable>

        <Button v-if="canCopyPrevious" size="sm" variant="secondary" @click="emit('copyFromPrevious')">
            <span class="truncate">Same as {{ weekdayShort(previous!.date) }}</span>
        </Button>

        <span class="flex-1" aria-hidden="true"></span>
        <Button
            size="sm"
            :variant="addLabel ? 'primary' : 'secondary'"
            :aria-label="addLabel ? `Add ${addLabel} to ${label}` : `Add meals to ${label}`"
            @click="emit('add')"
        >
            <template #icon-left>
                <IconSwap :icon="added ? Check : Plus" class="size-4" :class="added ? 'text-success' : ''" />
            </template>
            <span class="grid min-w-0">
                <span class="col-start-1 row-start-1 truncate text-center">{{ added ? "Added" : (addText ?? "Add") }}</span>
                <span class="invisible col-start-1 row-start-1 truncate" aria-hidden="true">Added</span>
            </span>
        </Button>
    </section>
</template>
