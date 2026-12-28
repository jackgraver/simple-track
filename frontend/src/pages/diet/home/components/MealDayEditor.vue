<script setup lang="ts">
import { computed, ref } from "vue";
import type { Meal } from "~/api/diet/types";
import { useLogEditedOnDay, useUpdateLoggedOnDay, useUpdatePlannedMealAt } from "~/api/diet/mutations";
import { isTempId } from "~/api/diet/cache";
import { Button, NumberField } from "~/shared/ui";
import { useShareAccess } from "~/composables/sharing/owners";
import { itemLabel } from "~/pages/diet/logmeal/logmealItemFormat";
import { macroLine, mealMacros } from "../domain/dietDay";
import { type ChecklistRow, kcalAfter } from "../domain/dietToday";
import { displayQty, displayStep, draftMeal, isChanged, withDisplayQty } from "../domain/mealDraft";
import type { Ymd } from "~/utils/day";

const access = useShareAccess();
const canLog = computed(() => access.can("diet"));
const canPlan = computed(() => access.can("diet.plans"));

const props = defineProps<{
    row: ChecklistRow;
    /** The day shown, `YYYY-MM-DD`. */
    date: Ymd;
    dayId: number;
    eatenKcal: number;
    targetKcal: number;
}>();

const emit = defineEmits<{ done: []; more: []; delete: []; saveAsMeal: []; log: []; skip: [] }>();

const items = ref(props.row.meal.items.map((i) => ({ ...i })));
const draft = computed<Meal>(() => draftMeal(props.row.meal, items.value));
const changed = computed(() => isChanged(props.row.meal, items.value));
const empty = computed(() => draft.value.items.length === 0);
const summary = computed(() => macroLine(mealMacros(draft.value)));
const after = computed(() => (props.row.logged ? null : kcalAfter(props.eatenKcal, props.targetKcal, draft.value)));

const groupStarts = (i: number) =>
    !!items.value[i]!.group_label && (i === 0 || items.value[i - 1]!.group_id !== items.value[i]!.group_id);
const qty = (i: number) => displayQty(items.value[i]!);
function setQty(i: number, v: number | null | undefined) {
    items.value[i] = withDisplayQty(items.value[i]!, v ?? 0);
}

const logEdited = useLogEditedOnDay();
const updateLogged = useUpdateLoggedOnDay();
const updatePlanned = useUpdatePlannedMealAt();
const busy = computed(() => logEdited.isPending.value || updateLogged.isPending.value || updatePlanned.isPending.value);
const saving = computed(() => props.row.logged && isTempId(props.row.log.ID));

const day = () => ({ date: props.date, dayId: props.dayId, meal: draft.value });

async function logWithChanges() {
    if (props.row.logged) return;
    if (!changed.value) {
        emit("log");
        return;
    }
    await logEdited.mutateAsync({ ...day(), plannedSourceMealId: props.row.planned.meal_id }).catch(() => {});
}

async function changePlanOnly() {
    if (props.row.logged) return;
    await updatePlanned.mutateAsync({ ...day(), plannedMealId: props.row.planned.ID }).then(() => emit("done"), () => {});
}

async function save() {
    await updateLogged.mutateAsync(day()).then(() => emit("done"), () => {});
}
</script>

<template>
    <div class="flex flex-col gap-3 px-1 pt-1 pb-2 lg:px-2">
        <ul v-if="row.kind !== 'quick'" class="m-0 flex list-none flex-col gap-2 p-0">
            <template v-for="(it, i) in items" :key="it.ID">
                <li v-if="groupStarts(i)" class="pt-1 text-xs font-semibold text-fg-muted">{{ it.group_label }}</li>
                <li class="flex items-center justify-between gap-3" :class="it.group_label ? 'pl-3' : ''">
                <span class="min-w-0 flex-1 truncate text-sm text-fg">{{ it.food?.name ?? itemLabel(it) }}</span>
                <NumberField
                    class="w-44 shrink-0"
                    :model-value="qty(i)"
                    :label="it.food?.name ?? 'amount'"
                    :step="displayStep(it)"
                    :step-snapping="false"
                    :min="0"
                    :unit="it.food?.serving_type"
                    :disabled="busy || !canLog"
                    @update:model-value="setQty(i, $event)"
                />
                </li>
            </template>
        </ul>
        <p v-if="changed" class="m-0 flex justify-between gap-3 text-xs text-fg-muted tabular-nums">
            <span>{{ summary }}</span>
            <span v-if="after">{{ after }}</span>
        </p>
        <div v-if="canLog" class="flex flex-wrap items-center gap-2">
            <template v-if="!row.logged">
                <Button size="sm" class="min-w-24" :loading="logEdited.isPending.value" :disabled="busy || empty" @click="logWithChanges">
                    {{ changed ? "Log with changes" : "Log" }}
                </Button>
                <Button
                    v-if="changed && canPlan"
                    size="sm"
                    :loading="updatePlanned.isPending.value"
                    :disabled="busy || empty"
                    @click="changePlanOnly"
                >
                    Change plan only
                </Button>
            </template>
            <template v-else-if="row.kind !== 'quick'">
                <Button size="sm" class="min-w-24" :loading="updateLogged.isPending.value" :disabled="busy || saving || !changed || empty" @click="save">
                    Save
                </Button>
                <Button v-if="row.kind === 'unplanned' && canPlan" size="sm" variant="ghost" :disabled="busy || saving" @click="emit('saveAsMeal')">
                    Save as meal
                </Button>
            </template>
            <Button size="sm" variant="ghost" :disabled="busy" @click="emit('more')">
                Edit
            </Button>
            <Button v-if="!row.logged" size="sm" variant="ghost" class="ml-auto" :disabled="busy" @click="emit('skip')">
                {{ row.skipped ? "Unskip" : "Skip" }}
            </Button>
            <Button v-if="row.logged" size="sm" variant="danger" class="ml-auto" :disabled="busy" @click="emit('delete')">
                Unlog
            </Button>
        </div>
    </div>
</template>
