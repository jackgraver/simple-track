<script setup lang="ts">
import { computed, useId } from "vue";
import { ChevronDown, ChevronRight, Circle, CircleCheck, Dot } from "lucide-vue-next";
import { isTempId } from "~/api/diet/cache";
import { Badge, IconButton, ListRow } from "~/shared/ui";
import { macroLine, mealMacros } from "./dietDay";
import type { ChecklistRow } from "./dietToday";
import MealDayEditor from "./MealDayEditor.vue";

const props = defineProps<{
    row: ChecklistRow;
    isNext: boolean;
    /** What logging it would leave of the kcal target (planned, not logged). */
    after: string | null;
    dateOffset: number;
    dayId: number;
    eatenKcal: number;
    targetKcal: number;
    /** Desktop: a click selects the row for the detail panel instead of opening it inline. */
    selectable?: boolean;
    selected?: boolean;
}>();

const emit = defineEmits<{ toggle: []; more: []; delete: []; saveAsMeal: []; select: [] }>();

const open = defineModel<boolean>("open", { default: false });
const panelId = useId();
const subtitle = computed(() => macroLine(mealMacros(props.row.meal)));
const pending = computed(() => props.row.logged && isTempId(props.row.log.ID));
const tag = computed(() => (props.row.kind === "quick" ? "Quick log" : props.row.kind === "unplanned" ? "Unplanned" : null));
</script>

<template>
    <ListRow
        :selected="selectable ? selected : isNext"
        :pending="pending"
        :aria-expanded="selectable ? undefined : open"
        :aria-controls="selectable ? undefined : panelId"
        :data-row-key="row.key"
        @click="selectable ? emit('select') : (open = !open)"
    >
        <template #start>
            <IconButton
                v-if="row.kind === 'planned'"
                :label="`${row.meal.name} eaten`"
                :aria-pressed="row.logged"
                @click="emit('toggle')"
            >
                <CircleCheck v-if="row.logged" class="text-success" />
                <Circle v-else class="text-fg-subtle" />
            </IconButton>
            <span v-else class="flex size-touch items-center justify-center text-fg-subtle lg:size-row" aria-hidden="true">
                <Dot class="size-6" />
            </span>
        </template>
        <span :class="row.logged ? 'text-fg-muted' : isNext ? 'font-semibold' : 'font-medium'">{{ row.meal.name }}</span>
        <template #subtitle>{{ subtitle }}</template>
        <template #trailing>
            <Badge v-if="tag">{{ tag }}</Badge>
            <span v-else-if="!row.logged && after" :class="isNext ? 'text-fg' : ''">{{ after }}</span>
            <template v-if="!selectable">
                <ChevronDown v-if="open" class="size-4" aria-hidden="true" />
                <ChevronRight v-else class="size-4" aria-hidden="true" />
            </template>
        </template>
        <template v-if="open && !selectable" #below>
            <div :id="panelId">
                <MealDayEditor
                    :row="row"
                    :date-offset="dateOffset"
                    :day-id="dayId"
                    :eaten-kcal="eatenKcal"
                    :target-kcal="targetKcal"
                    @done="open = false"
                    @log="emit('toggle')"
                    @more="emit('more')"
                    @delete="emit('delete')"
                    @save-as-meal="emit('saveAsMeal')"
                />
            </div>
        </template>
    </ListRow>
</template>
