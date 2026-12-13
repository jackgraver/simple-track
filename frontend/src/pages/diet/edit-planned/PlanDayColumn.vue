<script setup lang="ts">
import { ArrowDown, ArrowUp, CopyPlus, Plus, Trash2, X } from "lucide-vue-next";
import { computed, ref } from "vue";
import { formatInt } from "~/pages/diet/home/dietDay";
import { Button, IconButton, Popover, Sortable, SortableItem, useIsDesktop } from "~/shared/ui";
import MealPeekCard from "./MealPeekCard.vue";
import { shortDayLabel, weekdayShort, type PlanDay } from "./domain/planWeek";

const props = defineProps<{
    day: PlanDay;
    previous?: PlanDay;
    /** The picked meals, for the add button: their summary for its label, and the short text it shows. */
    addLabel: string | null;
    addText: string | null;
    busy: boolean;
    busyMealIds: Set<number>;
    /** Temp (unsaved) meals can't be reordered yet. */
    canReorder: boolean;
}>();

const emit = defineEmits<{
    open: [];
    add: [];
    copyFromPrevious: [];
    reorder: [from: number, to: number];
    remove: [mealId: number];
}>();

const label = computed(() => shortDayLabel(props.day.date));
const kcalText = computed(() => {
    const { calories } = props.day.planned;
    const target = props.day.target.calories;
    if (props.day.meals.length) return target > 0 ? `${formatInt(calories)} / ${formatInt(target)}` : formatInt(calories);
    return props.day.isPast ? "No plan" : "Nothing planned";
});
const canCopyPrevious = computed(() => !props.day.meals.length && (props.previous?.meals.length ?? 0) > 0);

const pct = (value: number, target: number) => (target > 0 ? Math.min(100, (value / target) * 100) : 0);
const macros = computed(() =>
    (
        [
            { key: "protein", short: "P", cls: "text-macro-protein", bar: "bg-macro-protein" },
            { key: "carbs", short: "C", cls: "text-macro-carbs", bar: "bg-macro-carbs" },
            { key: "fat", short: "F", cls: "text-macro-fat", bar: "bg-macro-fat" },
        ] as const
    ).map((m) => ({ ...m, value: props.day.planned[m.key], fill: pct(props.day.planned[m.key], props.day.target[m.key]) })),
);

const isDesktop = useIsDesktop();
const peekId = ref<number | null>(null);
function peekAction(fn: () => void) {
    peekId.value = null;
    fn();
}
</script>

<template>
    <section
        :aria-label="label"
        :aria-busy="busy || undefined"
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
                <span class="flex flex-wrap items-baseline justify-between gap-x-1 whitespace-normal">
                    <span :class="day.isPast ? 'text-fg-muted' : 'text-fg'">{{ label }}</span>
                    <span v-if="day.isToday" class="text-xs font-medium text-accent">Today</span>
                </span>
                <span class="block h-1 overflow-hidden rounded-full bg-surface-3" aria-hidden="true">
                    <span
                        class="block h-full rounded-full"
                        :class="day.status === 'over' ? 'bg-warn' : 'bg-macro-calories'"
                        :style="{ width: `${pct(day.planned.calories, day.target.calories || day.planned.calories)}%` }"
                    ></span>
                </span>
                <span class="text-xs font-normal whitespace-normal text-fg-muted tabular-nums"
                    >{{ kcalText }}<span v-if="day.meals.length" class="lg:max-2xl:sr-only"> kcal</span></span
                >
                <span v-if="day.meals.length" class="grid grid-cols-1 gap-1 max-lg:grid-cols-3 2xl:grid-cols-3">
                    <span v-for="m in macros" :key="m.key" class="flex min-w-0 items-center gap-1.5 max-lg:flex-col max-lg:items-stretch max-lg:gap-0.5 2xl:flex-col 2xl:items-stretch 2xl:gap-0.5">
                        <span class="w-8 shrink-0 truncate text-2xs font-normal tabular-nums max-lg:w-auto 2xl:w-auto">
                            <span class="font-medium" :class="m.cls">{{ formatInt(m.value) }}</span
                            ><span class="text-fg-muted">{{ m.short }}</span>
                        </span>
                        <span class="block h-0.5 flex-1 overflow-hidden rounded-full bg-surface-3">
                            <span class="block h-full rounded-full" :class="m.bar" :style="{ width: `${m.fill}%` }"></span>
                        </span>
                    </span>
                </span>
            </Button>
        </h3>

        <Sortable v-if="day.meals.length" @reorder="(from, to) => emit('reorder', from, to)">
            <ol class="m-0 flex list-none flex-col gap-1.5 p-0 lg:min-h-0 lg:overflow-y-auto" :aria-label="`${label} meals`">
                <SortableItem
                    v-for="(meal, index) in day.meals"
                    :id="meal.id"
                    :key="meal.id"
                    :index
                    :disabled="!canReorder || busyMealIds.has(meal.id)"
                    tag="li"
                    class="min-w-0"
                >
                    <Popover
                        :open="peekId === meal.id"
                        :label="meal.name"
                        :side="isDesktop ? 'right' : 'bottom'"
                        align="start"
                        @update:open="(v: boolean) => (peekId = v ? meal.id : null)"
                    >
                        <template #anchor>
                            <div
                                class="group relative flex min-w-0 rounded-control border border-line bg-surface-2 transition-opacity duration-150 hover:border-line-strong"
                                :class="busyMealIds.has(meal.id) ? 'opacity-60' : ''"
                            >
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    class="min-w-0 flex-1 items-start justify-start px-1.5 py-1 text-left"
                                    :disabled="busyMealIds.has(meal.id)"
                                    :aria-expanded="peekId === meal.id"
                                    :aria-label="`${index + 1}. ${meal.name}, ${formatInt(meal.macros.calories)} kcal. Options`"
                                    @click="peekId = peekId === meal.id ? null : meal.id"
                                >
                                    <span class="flex min-w-0 flex-col">
                                        <span class="line-clamp-2 text-sm font-medium hyphens-auto break-words whitespace-normal text-fg lg:text-xs">{{ meal.name }}</span>
                                        <span class="text-2xs font-normal whitespace-normal text-fg-muted tabular-nums"
                                            >{{ formatInt(meal.macros.calories) }} kcal ·
                                            <span class="text-macro-protein">{{ formatInt(meal.macros.protein) }}</span>P</span
                                        >
                                    </span>
                                </Button>
                                <!-- Desktop: over the chip's right end on hover or focus (the peek has Remove too). Touch: always, beside it. -->
                                <IconButton
                                    class="lg:absolute lg:inset-y-0 lg:right-0 lg:my-auto lg:bg-surface-2 lg:opacity-0 lg:shadow-raised lg:group-hover:opacity-100 lg:focus-visible:opacity-100"
                                    :label="`Remove ${meal.name} from ${label}`"
                                    variant="danger"
                                    size="sm"
                                    :disabled="busyMealIds.has(meal.id)"
                                    @click="emit('remove', meal.id)"
                                >
                                    <X class="size-4" />
                                </IconButton>
                            </div>
                        </template>
                        <MealPeekCard :meal="{ name: meal.name, items: meal.meal?.items }" :macros="meal.macros">
                            <Button size="sm" :disabled="index === 0 || !canReorder" @click="peekAction(() => emit('reorder', index, index - 1))">
                                <template #icon-left><ArrowUp class="size-4" /></template>
                                Earlier
                            </Button>
                            <Button
                                size="sm"
                                :disabled="index === day.meals.length - 1 || !canReorder"
                                @click="peekAction(() => emit('reorder', index, index + 1))"
                            >
                                <template #icon-left><ArrowDown class="size-4" /></template>
                                Later
                            </Button>
                            <Button size="sm" variant="danger" @click="peekAction(() => emit('remove', meal.id))">
                                <template #icon-left><Trash2 class="size-4" /></template>
                                Remove
                            </Button>
                        </MealPeekCard>
                    </Popover>
                </SortableItem>
            </ol>
        </Sortable>

        <Button v-if="canCopyPrevious" size="sm" variant="secondary" @click="emit('copyFromPrevious')">
            <template #icon-left><CopyPlus class="size-4 shrink-0 lg:max-2xl:hidden" /></template>
            <span class="truncate">Same as {{ weekdayShort(previous!.date) }}</span>
        </Button>

        <span class="flex-1" aria-hidden="true"></span>
        <Button
            size="sm"
            :variant="addLabel ? 'primary' : 'secondary'"
            :aria-label="addLabel ? `Add ${addLabel} to ${label}` : `Add meals to ${label}`"
            @click="emit('add')"
        >
            <template #icon-left><Plus class="size-4 shrink-0" /></template>
            <span class="truncate">{{ addText ?? "Add" }}</span>
        </Button>
    </section>
</template>
