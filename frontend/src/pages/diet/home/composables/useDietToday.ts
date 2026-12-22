import { computed, type MaybeRefOrGetter, ref, toValue, watch } from "vue";
import { useDietLogsToday } from "~/api/diet/queries";
import { dayRef, useDeleteLoggedMeal, useLogPlannedMeal, useSkipPlannedMeal } from "~/api/diet/mutations";
import { isTempId } from "~/api/diet/cache";
import { fatSplit } from "~/utils/fatBreakdown";
import { type MacroKey } from "../domain/dietDay";
import {
    type ChecklistRow,
    checklistRows,
    eatenTotals,
    inVisitOrder,
    nextPlanned,
    plannedLeft,
    type Projection,
    projection,
} from "../domain/dietToday";

/** The selected day's meals as one checklist, its totals and projections, and tick / un-tick. */
export function useDietToday(offset: MaybeRefOrGetter<number>) {
    const query = useDietLogsToday(offset);
    const { data } = query;

    const rows = computed(() => checklistRows(data.value?.day.plannedMeals ?? [], data.value?.day.loggedMeals ?? []));

    // The order is fixed when a day's data first shows, so a tick doesn't move rows during the visit.
    const visit = ref<{ offset: number; order: string[] } | null>(null);
    watch(
        [() => toValue(offset), data],
        ([o, d]) => {
            if (d && visit.value?.offset !== o) visit.value = { offset: o, order: rows.value.map((r) => r.key) };
        },
        { immediate: true },
    );
    const ordered = computed(() => inVisitOrder(rows.value, visit.value?.order ?? []));
    const next = computed(() => nextPlanned(ordered.value));

    const eaten = computed(() => eatenTotals(data.value));
    const fats = computed(() => fatSplit((data.value?.day.loggedMeals ?? []).flatMap((l) => l.meal?.items ?? [])));
    const planned = computed(() => plannedLeft(rows.value));
    const target = (k: MacroKey) => data.value?.day.plan?.[k] ?? 0;
    const projections = computed(() => {
        const out = {} as Record<MacroKey, Projection>;
        for (const k of ["calories", "protein", "carbs", "fat", "fiber"] as MacroKey[]) {
            out[k] = projection(eaten.value[k], planned.value[k], target(k));
        }
        return out;
    });

    const logMutation = useLogPlannedMeal();
    const unlogMutation = useDeleteLoggedMeal();
    const skipMutation = useSkipPlannedMeal();

    // Optimistic both ways; a failure rolls back with the mutation's Retry toast.
    function toggle(row: ChecklistRow) {
        const dayId = data.value?.day.ID;
        if (!dayId) return;
        const day = dayRef(toValue(offset));
        if (!row.logged) {
            if (isTempId(row.planned.meal_id)) return;
            logMutation.mutate({ mealId: row.planned.meal_id, dayId, ...day });
        } else {
            unlogMutation.mutate({ mealId: row.log.meal_id, mealClientId: row.meal.client_id, dayId, ...day });
        }
    }

    function logNext() {
        if (next.value) toggle(next.value);
    }

    function toggleSkip(row: ChecklistRow) {
        if (row.logged || isTempId(row.planned.ID)) return;
        skipMutation.mutate({ plannedMealId: row.planned.ID, skipped: !row.skipped, ...dayRef(toValue(offset)) });
    }

    return { query, rows: ordered, next, eaten, fats, projections, toggle, toggleSkip, logNext };
}
