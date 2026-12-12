<script setup lang="ts">
import { ArrowDown, ArrowUp, CopyPlus, Plus, Trash2, X } from "lucide-vue-next";
import { computed } from "vue";
import { formatInt } from "~/pages/diet/home/dietDay";
import { Button, IconButton, Menu, ProgressBar, type MenuItem } from "~/shared/ui";
import { kcalLine, shortDayLabel, statusText, weekdayShort, type PlanDay } from "./domain/planWeek";

const props = defineProps<{
    day: PlanDay;
    previous?: PlanDay;
    /** The picked meals, for the add button: their summary for its label, and the short text it shows. */
    addLabel: string | null;
    addText: string | null;
    busy: boolean;
    busyMealIds: Set<number>;
}>();

const emit = defineEmits<{
    open: [];
    add: [];
    copyFromPrevious: [];
    move: [index: number, dir: -1 | 1];
    remove: [mealId: number];
}>();

const label = computed(() => shortDayLabel(props.day.date));
const kcalText = computed(() => {
    if (props.day.meals.length) return kcalLine(props.day.planned.calories, props.day.target.calories);
    return props.day.isPast ? "No plan" : "Nothing planned";
});
const canCopyPrevious = computed(() => !props.day.meals.length && (props.previous?.meals.length ?? 0) > 0);

function mealMenu(index: number): MenuItem[] {
    return [
        { key: "up", label: "Move earlier", icon: ArrowUp, disabled: index === 0 },
        { key: "down", label: "Move later", icon: ArrowDown, disabled: index === props.day.meals.length - 1 },
        { key: "remove", label: "Remove", icon: Trash2, tone: "danger" },
    ];
}
function onMealMenu(index: number, mealId: number, key: string) {
    if (key === "up") emit("move", index, -1);
    else if (key === "down") emit("move", index, 1);
    else if (key === "remove") emit("remove", mealId);
}
</script>

<template>
    <section
        :aria-label="label"
        :aria-busy="busy || undefined"
        class="flex min-w-0 flex-col gap-3 rounded-card border bg-surface p-3 lg:min-h-0 lg:p-2"
        :class="day.isToday ? 'border-line-strong' : 'border-line'"
    >
        <div class="flex flex-col gap-1.5">
            <h3 class="m-0 text-base font-semibold">
                <Button
                    variant="ghost"
                    size="sm"
                    class="-mx-2 -my-1 w-full justify-start gap-1.5 px-2"
                    :aria-label="`Open ${label}`"
                    @click="emit('open')"
                >
                    <span :class="day.isPast ? 'text-fg-muted' : 'text-fg'">{{ label }}</span>
                    <span v-if="day.isToday" class="text-xs font-medium text-accent">Today</span>
                </Button>
            </h3>
            <ProgressBar
                :value="day.planned.calories"
                :max="day.target.calories || day.planned.calories || 1"
                :tone="day.status === 'over' ? 'warn' : 'accent'"
                :label="`${label}: ${statusText(day) || kcalLine(day.planned.calories, day.target.calories)}`"
            />
            <span class="text-xs text-fg-muted tabular-nums">{{ kcalText }}</span>
        </div>

        <ol v-if="day.meals.length" class="m-0 flex list-none flex-col gap-1.5 p-0 lg:min-h-0 lg:overflow-y-auto" :aria-label="`${label} meals`">
            <li
                v-for="(meal, index) in day.meals"
                :key="meal.id"
                class="group relative flex min-w-0 items-center rounded-control border border-line bg-surface-2 transition-opacity duration-150"
                :class="busyMealIds.has(meal.id) ? 'opacity-60' : ''"
            >
                <Menu :items="mealMenu(index)" align="start" @select="(k) => onMealMenu(index, meal.id, k)">
                    <Button
                        variant="ghost"
                        size="sm"
                        class="min-w-0 flex-1 items-start justify-start gap-1.5 px-1.5 py-1 text-left"
                        :disabled="busyMealIds.has(meal.id)"
                        :aria-label="`${index + 1}. ${meal.name}, ${formatInt(meal.macros.calories)} kcal. Options`"
                    >
                        <span class="flex min-w-0 flex-col">
                            <span class="line-clamp-2 text-sm font-medium hyphens-auto break-words whitespace-normal text-fg lg:text-xs">{{ meal.name }}</span>
                            <span class="text-2xs text-fg-muted tabular-nums">{{ formatInt(meal.macros.calories) }} kcal</span>
                        </span>
                    </Button>
                </Menu>
                <!-- Desktop: on hover or focus, over the chip's corner (the menu has Remove too). Touch: always. -->
                <IconButton
                    class="lg:absolute lg:top-0 lg:right-0 lg:bg-surface-2 lg:opacity-0 lg:group-hover:opacity-100 lg:focus-visible:opacity-100"
                    :label="`Remove ${meal.name} from ${label}`"
                    variant="danger"
                    size="sm"
                    :disabled="busyMealIds.has(meal.id)"
                    @click="emit('remove', meal.id)"
                >
                    <X class="size-4" />
                </IconButton>
            </li>
        </ol>

        <Button v-if="canCopyPrevious" size="sm" variant="secondary" @click="emit('copyFromPrevious')">
            <template #icon-left><CopyPlus class="size-4" /></template>
            Same as {{ weekdayShort(previous!.date) }}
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
