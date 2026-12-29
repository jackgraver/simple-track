<script setup lang="ts">
import { computed, nextTick, useId, useTemplateRef, watch } from "vue";
import { ChevronDown, ChevronRight, Circle, CircleCheck, Dot } from "lucide-vue-next";
import { isTempId } from "~/api/diet/cache";
import { Badge, IconButton, ListRow } from "~/shared/ui";
import { useShareAccess } from "~/composables/sharing/owners";
import { formatInt, macroLine, mealMacros } from "../domain/dietDay";
import type { ChecklistRow } from "../domain/dietToday";
import MealDayEditor from "./MealDayEditor.vue";
import type { Ymd } from "~/utils/day";

const access = useShareAccess();
const canLog = computed(() => access.can("diet"));

const props = defineProps<{
    row: ChecklistRow;
    isNext: boolean;
    /** What logging it would leave of the kcal target (planned, not logged). */
    after: string | null;
    /** The day shown, `YYYY-MM-DD`. */
    date: Ymd;
    dayId: number;
    eatenKcal: number;
    targetKcal: number;
    /** Desktop: a click selects the row for the detail panel instead of opening it inline. */
    selectable?: boolean;
    selected?: boolean;
}>();

const emit = defineEmits<{ toggle: []; skip: []; more: []; delete: []; saveAsMeal: []; select: [] }>();

const open = defineModel<boolean>("open", { default: false });

function skip() {
    open.value = false;
    emit("skip");
}
const panelId = useId();
const panel = useTemplateRef<HTMLElement>("panel");
watch(open, async (isOpen) => {
    if (!isOpen) return;
    await nextTick();
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    panel.value?.scrollIntoView({ block: "nearest", behavior: reduce ? "auto" : "smooth" });
});
const macros = computed(() => mealMacros(props.row.meal));
// A fresh editor once the row is logged (or saved): its items are the logged meal's, not the plan's.
const editorKey = computed(() => `${props.row.key}:${props.row.meal.ID}`);
const subtitle = computed(() => macroLine(macros.value));
const pcf = computed(() => `P ${formatInt(macros.value.protein)} · C ${formatInt(macros.value.carbs)} · F ${formatInt(macros.value.fat)}`);
const pending = computed(() => props.row.logged && isTempId(props.row.log.ID));
const skipped = computed(() => !props.row.logged && props.row.skipped);
const tag = computed(() => {
    if (props.row.kind === "quick") return "Quick log";
    if (props.row.kind === "unplanned") return "Unplanned";
    if (props.row.kind === "planned" && props.row.logged && props.row.edited) return "Edited";
    return skipped.value ? "Skipped" : null;
});
const nameClass = computed(() =>
    props.row.logged || skipped.value ? "text-fg-muted" : props.isNext ? "font-semibold" : "font-medium",
);
const rowLabel = computed(() =>
    [`${props.row.meal.name} ${subtitle.value}`, tag.value, props.row.logged ? null : props.after].filter(Boolean).join(", "),
);
const eatenLabel = computed(() => (props.row.logged ? "Eaten" : "Not eaten"));
</script>

<template>
    <ListRow
        square
        :selected="selectable ? selected : isNext"
        :pending="pending"
        :aria-expanded="selectable ? undefined : open"
        :aria-controls="selectable ? undefined : panelId"
        :data-row-key="row.key"
        :aria-label="selectable ? rowLabel : undefined"
        @click="selectable ? emit('select') : (open = !open)"
    >
        <template #start>
            <IconButton
                v-if="row.kind === 'planned' && canLog"
                :label="`${row.meal.name} eaten`"
                :aria-pressed="row.logged"
                @click="emit('toggle')"
            >
                <CircleCheck v-if="row.logged" class="text-success" />
                <Circle v-else class="text-fg-subtle" />
            </IconButton>
            <span v-else-if="row.kind === 'planned'" class="flex size-touch items-center justify-center lg:size-row">
                <CircleCheck v-if="row.logged" class="size-5 text-success" aria-hidden="true" />
                <Circle v-else class="size-5 text-fg-subtle" aria-hidden="true" />
                <span class="sr-only">{{ eatenLabel }}</span>
            </span>
            <span v-else class="flex size-touch items-center justify-center text-fg-subtle lg:size-row" aria-hidden="true">
                <Dot class="size-6" />
            </span>
        </template>
        <span :class="nameClass">{{ row.meal.name }}</span>
        <span v-if="selectable && tag" class="ml-2 text-xs text-fg-muted">{{ tag }}</span>
        <template v-if="!selectable" #subtitle>{{ subtitle }}</template>
        <template #trailing>
            <Badge v-if="tag && !selectable">{{ tag }}</Badge>
            <template v-if="selectable">
                <span class="w-36 text-xs">{{ pcf }}</span>
                <span class="w-12 text-right" :class="row.logged || skipped ? '' : 'text-fg'">{{ formatInt(macros.calories) }}</span>
                <span class="w-20 text-right text-xs" :class="isNext ? 'text-fg' : ''">{{ row.logged ? "" : after }}</span>
            </template>
            <span v-else-if="!tag && !row.logged && after" :class="isNext ? 'text-fg' : ''">{{ after }}</span>
            <template v-if="!selectable">
                <ChevronDown v-if="open" class="size-4" aria-hidden="true" />
                <ChevronRight v-else class="size-4" aria-hidden="true" />
            </template>
        </template>
        <template v-if="open && !selectable" #below>
            <div :id="panelId" ref="panel" class="scroll-mb-bar">
                <MealDayEditor
                    :key="editorKey"
                    :row="row"
                    :date="date"
                    :day-id="dayId"
                    :eaten-kcal="eatenKcal"
                    :target-kcal="targetKcal"
                    @done="open = false"
                    @log="emit('toggle')"
                    @skip="skip"
                    @more="emit('more')"
                    @delete="emit('delete')"
                    @save-as-meal="emit('saveAsMeal')"
                />
            </div>
        </template>
    </ListRow>
</template>
