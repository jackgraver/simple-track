<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Pencil } from "lucide-vue-next";
import { Button, Card, EmptyState, List, Section, SkeletonList, useDelayedFlag } from "~/shared/ui";
import { EDIT_LOGGED_TYPE, EDIT_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { useDietDayMealHandlers } from "../components/useDietDayMealHandlers";
import type { ChecklistRow as Row } from "./dietToday";
import { kcalAfter } from "./dietToday";
import ChecklistRow from "./ChecklistRow.vue";

const props = defineProps<{
    dateOffset: number;
    dayId: number;
    rows: Row[];
    nextKey: string | null;
    eatenKcal: number;
    targetKcal: number;
    isPending: boolean;
}>();

const emit = defineEmits<{ toggle: [row: Row] }>();

const showSkeleton = useDelayedFlag(() => props.isPending);
const { logMeal, deleteLoggedMeal, saveAsMeal } = useDietDayMealHandlers(() => props.dateOffset);

const editPlanRoute = computed(() => ({ name: "diet-edit-planned", query: { offset: String(props.dateOffset) } }));
// One row open at a time; a new day starts closed.
const openKey = ref<string | null>(null);
watch(() => props.dateOffset, () => (openKey.value = null));

const toGo = computed(() => props.rows.filter((r) => !r.logged).length);
const title = computed(() => (toGo.value ? `Meals · ${toGo.value} to go` : "Meals"));

function more(row: Row) {
    void logMeal(row.meal, row.logged ? EDIT_TYPE : EDIT_LOGGED_TYPE);
}
</script>

<template>
    <Section :title="title">
        <template #actions>
            <Button variant="ghost" size="sm" :to="editPlanRoute">
                <template #icon-left><Pencil class="size-4" /></template>
                Edit plan
            </Button>
        </template>
        <Card padding="none">
            <SkeletonList v-if="isPending" :rows="showSkeleton ? 4 : 0" :leading="true" />
            <EmptyState
                v-else-if="rows.length === 0"
                title="Nothing planned"
                description="Plan meals for this day and tick them off here as you eat."
            >
                <template #action>
                    <Button variant="secondary" size="sm" :to="editPlanRoute">Plan meals</Button>
                </template>
            </EmptyState>
            <List v-else>
                <ChecklistRow
                    v-for="r in rows"
                    :key="r.key"
                    :row="r"
                    :open="openKey === r.key"
                    @update:open="openKey = $event ? r.key : null"
                    :is-next="r.key === nextKey"
                    :after="r.logged ? null : kcalAfter(eatenKcal, targetKcal, r.meal)"
                    :date-offset="dateOffset"
                    :day-id="dayId"
                    :eaten-kcal="eatenKcal"
                    :target-kcal="targetKcal"
                    @toggle="emit('toggle', r)"
                    @more="more(r)"
                    @delete="r.logged && deleteLoggedMeal(r.meal)"
                    @save-as-meal="saveAsMeal(r.meal)"
                />
            </List>
        </Card>
    </Section>
</template>
