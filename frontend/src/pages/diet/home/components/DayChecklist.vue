<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from "vue";
import { Pencil } from "lucide-vue-next";
import { Button, Card, EmptyState, List, SkeletonList, useDelayedFlag, useIsDesktop } from "~/shared/ui";
import { useShareAccess } from "~/composables/sharing/owners";
import { EDIT_LOGGED_TYPE, EDIT_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { useDietDayMealHandlers } from "../composables/useDietDayMealHandlers";
import type { ChecklistRow as Row } from "../domain/dietToday";
import { kcalAfter, toEat } from "../domain/dietToday";
import ChecklistRow from "./ChecklistRow.vue";
import MealDetailPanel from "./MealDetailPanel.vue";
import type { Ymd } from "~/utils/day";

const access = useShareAccess();
const canPlan = computed(() => access.can("diet.plans"));

const props = defineProps<{
    dateOffset: number;
    /** The day shown, `YYYY-MM-DD`. */
    date: Ymd;
    dayId: number;
    rows: Row[];
    nextKey: string | null;
    eatenKcal: number;
    targetKcal: number;
    isPending: boolean;
}>();

const emit = defineEmits<{ toggle: [row: Row]; skip: [row: Row] }>();

const showSkeleton = useDelayedFlag(() => props.isPending);
const isDesktop = useIsDesktop();
const { logMeal, deleteLoggedMeal, saveAsMeal } = useDietDayMealHandlers(() => props.dateOffset);

const editPlanRoute = computed(() => ({ name: "diet-edit-planned", query: { offset: String(props.dateOffset) } }));

// Phone: one row open inline at a time. Desktop: one row selected, shown in the detail panel
// (the next meal until another is picked). A new day starts over.
const openKey = ref<string | null>(null);
const pickedKey = ref<string | null>(null);
watch(
    () => props.dateOffset,
    () => {
        openKey.value = null;
        pickedKey.value = null;
    },
);
const selected = computed(
    () => props.rows.find((r) => r.key === pickedKey.value) ?? props.rows.find((r) => r.key === props.nextKey) ?? props.rows[0] ?? null,
);

const toGo = computed(() => toEat(props.rows).length);
const headingId = useId();

function more(row: Row) {
    void logMeal(row.meal, row.logged ? EDIT_TYPE : EDIT_LOGGED_TYPE);
}

const listEl = ref<HTMLElement | null>(null);
async function select(row: Row, focus = false) {
    pickedKey.value = row.key;
    if (!focus) return;
    await nextTick();
    listEl.value?.querySelector<HTMLElement>(`[data-row-key="${row.key}"]`)?.focus();
}

// Desktop keyboard: ↑ ↓ move, Space logs or un-logs, Enter opens the full meal page.
function onKeydown(e: KeyboardEvent) {
    if (!isDesktop.value || !selected.value) return;
    if ((e.target as HTMLElement).closest("input, [role=menu]")) return;
    const i = props.rows.indexOf(selected.value);
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        const next = props.rows[i + (e.key === "ArrowDown" ? 1 : -1)];
        if (next) void select(next, true);
    } else if (e.key === " ") {
        if (selected.value.kind === "planned") emit("toggle", selected.value);
    } else if (e.key === "Enter") {
        more(selected.value);
    } else {
        return;
    }
    e.preventDefault();
}
</script>

<template>
    <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,22rem)] lg:gap-4">
        <Card as="section" padding="none" class="overflow-hidden" :aria-labelledby="headingId">
            <template #header>
                <h2 :id="headingId" class="m-0 text-base font-semibold text-fg lg:text-sm">
                    Meals<span v-if="toGo" class="font-normal text-fg-muted"> · {{ toGo }} to go</span>
                </h2>
                <Button v-if="canPlan" variant="ghost" size="sm" :to="editPlanRoute">
                    <template #icon-left><Pencil class="size-4" /></template>
                    Edit plan
                </Button>
            </template>
            <SkeletonList v-if="isPending" :rows="showSkeleton ? 4 : 0" :leading="true" />
            <EmptyState
                v-else-if="rows.length === 0"
                title="Nothing planned"
                :description="canPlan ? 'Plan meals for this day and tick them off here as you eat.' : undefined"
            >
                <template v-if="canPlan" #action>
                    <Button variant="secondary" size="sm" :to="editPlanRoute">Plan meals</Button>
                </template>
            </EmptyState>
            <div v-else ref="listEl" @keydown="onKeydown">
                <List>
                    <ChecklistRow
                        v-for="r in rows"
                        :key="r.key"
                        :row="r"
                        :open="openKey === r.key"
                        :is-next="r.key === nextKey"
                        :after="r.logged || r.skipped ? null : kcalAfter(eatenKcal, targetKcal, r.meal)"
                        :date="date"
                        :day-id="dayId"
                        :eaten-kcal="eatenKcal"
                        :target-kcal="targetKcal"
                        :selectable="isDesktop"
                        :selected="selected?.key === r.key"
                        @update:open="openKey = $event ? r.key : null"
                        @select="select(r)"
                        @toggle="emit('toggle', r)"
                        @skip="emit('skip', r)"
                        @more="more(r)"
                        @delete="r.logged && deleteLoggedMeal(r.meal)"
                        @save-as-meal="saveAsMeal(r.meal)"
                    />
                </List>
            </div>
        </Card>
        <MealDetailPanel
            v-if="isDesktop && selected && !isPending"
            :row="selected"
            :date="date"
            :day-id="dayId"
            :eaten-kcal="eatenKcal"
            :target-kcal="targetKcal"
            @toggle="emit('toggle', selected)"
            @skip="emit('skip', selected)"
            @more="more(selected)"
            @delete="selected.logged && deleteLoggedMeal(selected.meal)"
            @save-as-meal="saveAsMeal(selected.meal)"
        />
    </div>
</template>
