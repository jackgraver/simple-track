<script setup lang="ts">
import { computed } from "vue";
import { CircleCheck } from "lucide-vue-next";
import { Badge, Button, Card } from "~/shared/ui";
import { useShareAccess } from "~/composables/sharing/owners";
import { macroLine, mealMacros } from "../domain/dietDay";
import type { ChecklistRow } from "../domain/dietToday";
import MealDayEditor from "./MealDayEditor.vue";
import type { Ymd } from "~/utils/day";

const access = useShareAccess();
const canLog = computed(() => access.can("diet"));

const props = defineProps<{
    row: ChecklistRow;
    /** The day shown, `YYYY-MM-DD`. */
    date: Ymd;
    dayId: number;
    eatenKcal: number;
    targetKcal: number;
}>();

const emit = defineEmits<{ toggle: []; skip: []; more: []; delete: []; saveAsMeal: [] }>();

// A fresh editor once the row is logged (or saved): its items are the logged meal's, not the plan's.
const editorKey = computed(() => `${props.row.key}:${props.row.meal.ID}`);
const subtitle = computed(() => macroLine(mealMacros(props.row.meal)));
const state = computed(() => {
    if (props.row.kind === "quick") return "Quick log";
    if (props.row.kind === "unplanned") return "Unplanned";
    if (props.row.logged) return props.row.kind === "planned" && props.row.edited ? "Eaten · edited" : "Eaten";
    return props.row.skipped ? "Skipped" : "Planned";
});
</script>

<template>
    <Card padding="none">
        <section :aria-label="`${row.meal.name} details`" class="flex flex-col gap-3 p-4">
            <div class="flex items-start justify-between gap-3">
                <div class="flex min-w-0 flex-col">
                    <h3 class="m-0 truncate text-base font-semibold text-fg">{{ row.meal.name }}</h3>
                    <p class="m-0 text-xs text-fg-muted tabular-nums">{{ subtitle }}</p>
                </div>
                <Badge :tone="row.logged && row.kind === 'planned' ? 'success' : 'neutral'">{{ state }}</Badge>
            </div>
            <Button v-if="row.kind === 'planned' && row.logged && canLog" size="sm" class="self-start" @click="emit('toggle')">
                <template #icon-left><CircleCheck class="size-4 text-success" /></template>
                Un-log
            </Button>
            <MealDayEditor
                :key="editorKey"
                :row="row"
                :date="date"
                :day-id="dayId"
                :eaten-kcal="eatenKcal"
                :target-kcal="targetKcal"
                @log="emit('toggle')"
                @skip="emit('skip')"
                @more="emit('more')"
                @delete="emit('delete')"
                @save-as-meal="emit('saveAsMeal')"
            />
        </section>
    </Card>
</template>
