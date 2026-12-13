<script setup lang="ts">
import { Trash2 } from "lucide-vue-next";
import { computed } from "vue";
import MacroBar from "~/pages/diet/components/macrobar/MacroBar.vue";
import type { MacroBarNutrientType } from "~/pages/diet/components/macrobar/useMacroBarStyling";
import { formatInt } from "~/pages/diet/home/dietDay";
import { itemLabel } from "~/pages/diet/logmeal/logmealItemFormat";
import { Button, Card, EmptyState, ReorderList } from "~/shared/ui";
import {
    calorieSplit,
    kcalLine,
    longDayLabel,
    LOW_PROTEIN_MEAL,
    runningKcal,
    sameSequenceDays,
    shortDayLabel,
    weekdayShort,
    type DayWorkout,
    type PlanDay,
    type PlanMealRow,
} from "./domain/planWeek";

const props = defineProps<{
    days: PlanDay[];
    day: PlanDay;
    /** Logged kcal on the same weekday a week earlier; null while loading or with nothing logged. */
    lastWeekKcal: number | null;
    busyMealIds: Set<number>;
    workouts: Map<number, DayWorkout>;
}>();
const emit = defineEmits<{
    pick: [offset: number];
    week: [];
    remove: [mealId: number];
    reorder: [from: number, to: number];
}>();

const TILES = ["calories", "protein", "carbs", "fat", "fiber"] as const satisfies readonly MacroBarNutrientType[];

const running = computed(() => runningKcal(props.day.meals));
const split = computed(() => calorieSplit(props.day.planned));
const proteinMax = computed(() => Math.max(LOW_PROTEIN_MEAL * 2, ...props.day.meals.map((m) => m.macros.protein)));
const lowMeals = computed(() => props.day.meals.filter((m) => m.macros.protein < LOW_PROTEIN_MEAL).length);
const proteinNote = computed(() => {
    const short = props.day.target.protein - props.day.planned.protein;
    const parts = [short > 0 ? `${formatInt(short)} g short of the target.` : "Target met."];
    if (lowMeals.value) parts.push(`${lowMeals.value} ${lowMeals.value === 1 ? "meal is" : "meals are"} under ${LOW_PROTEIN_MEAL} g.`);
    return parts.join(" ");
});
const workout = computed(() => props.workouts.get(props.day.offset) ?? null);
const same = computed(() => sameSequenceDays(props.days, props.day).map((d) => weekdayShort(d.date)).join(", "));

function mealSplit(m: PlanMealRow) {
    const s = calorieSplit(m.macros);
    return [
        { cls: "bg-macro-protein", pct: s.protein },
        { cls: "bg-macro-carbs", pct: s.carbs },
        { cls: "bg-macro-fat", pct: s.fat },
    ];
}
const foods = (m: PlanMealRow) => (m.meal?.items ?? []).map((it) => it.food?.name ?? "").filter(Boolean).join(", ");
</script>

<template>
    <div class="flex min-w-0 flex-col gap-4">
        <nav aria-label="Days of the week" class="grid grid-cols-7 gap-1.5">
            <Button
                v-for="d in days"
                :key="d.key"
                size="sm"
                :variant="d.key === day.key ? 'secondary' : 'ghost'"
                class="flex-col gap-1 px-1.5 py-1.5"
                :aria-current="d.key === day.key ? 'date' : undefined"
                :aria-label="d.key === day.key ? `${shortDayLabel(d.date)}, open. Back to the week` : `Open ${shortDayLabel(d.date)}`"
                @click="d.key === day.key ? emit('week') : emit('pick', d.offset)"
            >
                <span class="text-xs" :class="d.isToday ? 'text-accent' : ''">{{ shortDayLabel(d.date) }}</span>
                <span class="block h-1 w-full overflow-hidden rounded-full bg-surface-3" aria-hidden="true">
                    <span class="block h-full rounded-full" :class="d.status === 'over' ? 'bg-warn' : 'bg-macro-calories'" :style="{ width: `${d.fill}%` }"></span>
                </span>
            </Button>
        </nav>

        <div class="flex flex-col gap-4 2xl:flex-row">
            <Card as="section" class="min-w-0 flex-1" :aria-label="longDayLabel(day.date)">
                <div class="flex flex-col gap-4">
                    <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                        <h2 class="m-0 text-lg font-semibold">{{ longDayLabel(day.date) }}</h2>
                        <span class="text-sm text-fg-muted tabular-nums">{{ kcalLine(day.planned.calories, day.target.calories) }}</span>
                        <span
                            v-if="workout?.names"
                            class="ml-auto text-sm font-medium"
                            :class="day.isPast && !workout.trained ? 'text-fg-subtle' : 'text-accent'"
                            >{{ workout.names }}<template v-if="day.isPast && !workout.trained"> (missed)</template></span
                        >
                    </div>
                    <div class="grid grid-cols-2 gap-x-4 gap-y-3 sm:grid-cols-5">
                        <MacroBar
                            v-for="t in TILES"
                            :key="t"
                            :type="t"
                            :total="day.planned[t]"
                            :planned="day.target[t]"
                            :indicate-overflow="t === 'calories' || t === 'protein'"
                        />
                    </div>

                    <EmptyState
                        v-if="!day.meals.length"
                        :title="`Nothing planned for ${weekdayShort(day.date)}`"
                    />
                    <ReorderList
                        v-else
                        :items="day.meals"
                        :item-key="(m) => m.id"
                        :item-label="(m) => m.name"
                        :pending="(m) => busyMealIds.has(m.id)"
                        numbered
                        class="-mx-4 lg:-mx-5"
                        @reorder="(from, to) => emit('reorder', from, to)"
                    >
                        <template #default="{ item }">
                            <span class="flex min-w-0 flex-col gap-1">
                                <span class="truncate font-medium">{{ item.name }}</span>
                                <span class="truncate text-xs text-fg-muted">{{ foods(item) }}</span>
                            </span>
                        </template>
                        <template #trailing="{ item, index }">
                            <span class="hidden w-36 flex-col gap-1 text-xs sm:flex">
                                <span>{{ formatInt(item.macros.calories) }} kcal · P {{ formatInt(item.macros.protein) }}</span>
                                <span class="flex h-1 overflow-hidden rounded-full bg-surface-3" aria-hidden="true">
                                    <span v-for="(s, i) in mealSplit(item)" :key="i" :class="s.cls" :style="{ width: `${s.pct}%` }"></span>
                                </span>
                            </span>
                            <span class="w-16 text-right text-xs text-fg-subtle" :aria-label="`Day total after it: ${formatInt(running[index] ?? 0)} kcal`"
                                >→ {{ formatInt(running[index] ?? 0) }}</span
                            >
                        </template>
                        <template #panel="{ item }">
                            <ul class="m-0 flex list-none flex-col gap-1 p-0 text-sm">
                                <li v-for="it in item.meal?.items ?? []" :key="it.ID" class="text-fg-muted">{{ itemLabel(it) }}</li>
                            </ul>
                        </template>
                        <template #actions="{ item }">
                            <Button size="sm" variant="danger" @click="emit('remove', item.id)">
                                <template #icon-left><Trash2 class="size-4" /></template>
                                Remove
                            </Button>
                        </template>
                    </ReorderList>
                </div>
            </Card>

            <aside aria-label="Day at a glance" class="grid gap-4 sm:grid-cols-3 2xl:flex 2xl:w-72 2xl:shrink-0 2xl:flex-col">
                <Card as="section" padding="sm" aria-labelledby="dv-protein">
                    <div class="flex flex-col gap-2">
                        <h3 id="dv-protein" class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Protein by meal</h3>
                        <p v-if="!day.meals.length" class="m-0 text-sm text-fg-muted">No meals yet.</p>
                        <div v-for="(m, i) in day.meals" :key="m.id" class="flex items-center gap-2 text-xs tabular-nums">
                            <span class="w-4 text-fg-subtle">{{ i + 1 }}</span>
                            <span class="block h-1.5 flex-1 overflow-hidden rounded-full bg-surface-3" aria-hidden="true">
                                <span
                                    class="block h-full rounded-full"
                                    :class="m.macros.protein < LOW_PROTEIN_MEAL ? 'bg-warn' : 'bg-macro-protein'"
                                    :style="{ width: `${(m.macros.protein / proteinMax) * 100}%` }"
                                ></span>
                            </span>
                            <span class="sr-only">{{ m.name }}:</span>
                            <span class="w-10 text-right">{{ formatInt(m.macros.protein) }} g</span>
                        </div>
                        <p v-if="day.meals.length" class="m-0 text-xs text-fg-muted">{{ proteinNote }}</p>
                    </div>
                </Card>
                <Card as="section" padding="sm" aria-labelledby="dv-split">
                    <div class="flex flex-col gap-2">
                        <h3 id="dv-split" class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Calories from</h3>
                        <span class="flex h-2 overflow-hidden rounded-full bg-surface-3" aria-hidden="true">
                            <span class="bg-macro-protein" :style="{ width: `${split.protein}%` }"></span>
                            <span class="bg-macro-carbs" :style="{ width: `${split.carbs}%` }"></span>
                            <span class="bg-macro-fat" :style="{ width: `${split.fat}%` }"></span>
                        </span>
                        <p class="m-0 flex justify-between text-xs text-fg-muted tabular-nums">
                            <span>Protein {{ split.protein }}%</span><span>Carbs {{ split.carbs }}%</span><span>Fat {{ split.fat }}%</span>
                        </p>
                    </div>
                </Card>
                <Card as="section" padding="sm" aria-labelledby="dv-context">
                    <div class="flex flex-col gap-1.5 text-sm">
                        <h3 id="dv-context" class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Context</h3>
                        <p class="m-0 flex justify-between gap-3">
                            <span class="text-fg-muted">Last {{ weekdayShort(day.date) }}, logged</span>
                            <span class="tabular-nums">{{ lastWeekKcal === null ? "—" : `${formatInt(lastWeekKcal)} kcal` }}</span>
                        </p>
                        <p class="m-0 flex justify-between gap-3">
                            <span class="text-fg-muted">Same meals as</span>
                            <span>{{ same || "—" }}</span>
                        </p>
                        <p v-if="day.isPast || day.isToday" class="m-0 flex justify-between gap-3">
                            <span class="text-fg-muted">Logged so far</span>
                            <span class="tabular-nums">{{ formatInt(day.loggedKcal) }} kcal</span>
                        </p>
                    </div>
                </Card>
            </aside>
        </div>
    </div>
</template>
