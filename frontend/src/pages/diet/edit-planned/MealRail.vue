<script setup lang="ts">
import { Eye, Pencil, Plus, Search, X } from "lucide-vue-next";
import { computed, ref, watch } from "vue";
import type { SavedMeal } from "~/api/diet/types";
import { formatInt } from "~/pages/diet/home/dietDay";
import { CREATE_TYPE, EDIT_SAVED_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { withDietDayOffsetQuery } from "~/utils/dateUtil";
import {
    Button,
    EmptyState,
    ErrorState,
    IconButton,
    Input,
    List,
    ListRow,
    Popover,
    SegmentedControl,
    SkeletonList,
    useDelayedFlag,
    useIsDesktop,
} from "~/shared/ui";
import { EMPTY_SELECTION, pick, pruneSelection, railMeals, type RailTab, type Selection } from "./domain/mealRail";
import MealPeekCard from "./MealPeekCard.vue";
import { savedMealMacros } from "./domain/planWeek";

const props = defineProps<{
    savedMeals: SavedMeal[];
    pending: boolean;
    error: unknown;
    /**
     * `select`: a click picks meals and the days' add buttons add them (Week view).
     * `add`: a click adds straight to `target`; modifier clicks still pick several (Day view, mobile sheet).
     */
    mode: "select" | "add";
    /** The day `add` mode adds to and Fits measures against. */
    target: { label: string; plannedKcal: number; targetKcal: number } | null;
}>();
const emit = defineEmits<{ add: [meals: SavedMeal[]]; retry: [] }>();
const selection = defineModel<Selection>("selection", { required: true });

const showSkeleton = useDelayedFlag(() => props.pending);
const query = ref("");
const tab = ref<RailTab>("most");
const tabs: { label: string; value: RailTab }[] = [
    { label: "Frequent", value: "most" },
    { label: "Recent", value: "recent" },
    { label: "Fits", value: "fits" },
];
const left = computed(() =>
    props.target && props.target.targetKcal > 0 ? props.target.targetKcal - props.target.plannedKcal : null,
);
const list = computed(() => railMeals(props.savedMeals, tab.value, query.value, left.value));
const order = computed(() => list.value.map((m) => m.ID));
const byId = computed(() => new Map(props.savedMeals.map((m) => [m.ID, m])));
const picked = computed(() => selection.value.ids.map((id) => byId.value.get(id)).filter((m): m is SavedMeal => !!m));

watch(
    () => props.savedMeals.map((m) => m.ID),
    (ids) => (selection.value = pruneSelection(selection.value, ids)),
);

const rows = computed(() =>
    list.value.map((sm) => {
        const macros = savedMealMacros(sm);
        const at = selection.value.ids.indexOf(sm.ID);
        return {
            sm,
            macros,
            order: at >= 0 ? at + 1 : null,
            after: props.target ? props.target.plannedKcal + macros.calories : null,
        };
    }),
);

function onRow(sm: SavedMeal, e: MouseEvent) {
    const mods = { shift: e.shiftKey, toggle: e.ctrlKey || e.metaKey };
    if (props.mode === "add" && !mods.shift && !mods.toggle && selection.value.ids.length === 0) {
        emit("add", [sm]);
        return;
    }
    selection.value = pick(selection.value, sm.ID, order.value, mods);
}

function addPicked() {
    emit("add", picked.value);
    selection.value = EMPTY_SELECTION;
}

const isDesktop = useIsDesktop();
const peeked = ref<number | null>(null);
const createTo = computed(() => ({ name: "diet-log", query: withDietDayOffsetQuery(0, { type: CREATE_TYPE }) }));
const editTo = (sm: SavedMeal) => ({
    name: "diet-log",
    query: withDietDayOffsetQuery(0, { type: EDIT_SAVED_TYPE, id: String(sm.ID) }),
});

const fitsNote = computed(() => {
    if (tab.value !== "fits" || !props.target) return "";
    if (left.value === null) return `No kcal target on ${props.target.label}`;
    return left.value > 0
        ? `${formatInt(left.value)} kcal left on ${props.target.label}`
        : `${props.target.label} is ${formatInt(-left.value)} kcal over`;
});
</script>

<template>
    <section aria-label="Meals" class="flex min-h-0 flex-col gap-3">
        <Input v-model="query" type="search" placeholder="Search meals" aria-label="Search meals" enterkeyhint="search">
            <template #prefix><Search class="size-4" aria-hidden="true" /></template>
        </Input>
        <SegmentedControl v-model="tab" :options="tabs" label="Sort meals" size="sm" />
        <p v-if="selection.ids.length === 0 && fitsNote" class="m-0 text-xs text-fg-muted">{{ fitsNote }}</p>
        <div v-else-if="selection.ids.length" class="flex items-center gap-2 rounded-control bg-accent-soft px-2 py-1.5 text-sm" role="status">
            <span class="min-w-0 flex-1 truncate text-fg">
                {{ picked.length }} picked
            </span>
            <Button v-if="mode === 'add' && target" size="sm" variant="primary" @click="addPicked">
                Add to {{ target.label }}
            </Button>
            <IconButton label="Clear picked meals" size="sm" @click="selection = EMPTY_SELECTION">
                <X class="size-4" />
            </IconButton>
        </div>

        <ErrorState v-if="error" compact title="Couldn't load your meals" :error="error" @retry="emit('retry')" />
        <SkeletonList v-else-if="pending" :rows="showSkeleton ? 6 : 0" :leading="false" />
        <EmptyState v-else-if="!savedMeals.length" title="No meals yet">
            <template #action><Button :to="createTo">Create meal</Button></template>
        </EmptyState>
        <p v-else-if="!rows.length" class="m-0 py-4 text-center text-sm text-fg-muted">No meals match “{{ query }}”.</p>
        <List v-else class="-mx-1 min-h-0 overflow-y-auto">
            <ListRow
                v-for="r in rows"
                :key="r.sm.ID"
                flush
                :selected="r.order !== null"
                :aria-pressed="mode === 'select' ? r.order !== null : undefined"
                @click="(e: MouseEvent) => onRow(r.sm, e)"
            >
                <template #leading>
                    <span
                        v-if="r.order !== null"
                        class="flex size-5 items-center justify-center rounded-full bg-accent text-2xs font-semibold text-on-solid tabular-nums"
                        :aria-label="`Picked ${r.order}`"
                        >{{ r.order }}</span
                    >
                    <Plus v-else class="size-4" aria-hidden="true" />
                </template>
                {{ r.sm.name }}
                <template #subtitle>
                    {{ formatInt(r.macros.calories) }} kcal · P {{ formatInt(r.macros.protein) }}<template
                        v-if="r.sm.planned_count"
                    >
                        · ×{{ r.sm.planned_count }}</template
                    >
                </template>
                <template v-if="mode === 'add' && r.after !== null" #trailing>
                    <span :aria-label="`${target?.label} would be ${formatInt(r.after)} kcal`">→ {{ formatInt(r.after) }}</span>
                </template>
                <template #end>
                    <Popover
                        :open="peeked === r.sm.ID"
                        :label="r.sm.name"
                        :side="isDesktop ? 'right' : 'bottom'"
                        align="start"
                        @update:open="(v: boolean) => (peeked = v ? r.sm.ID : null)"
                    >
                        <template #anchor>
                            <IconButton
                                :label="`Show what's in ${r.sm.name}`"
                                size="sm"
                                :aria-expanded="peeked === r.sm.ID"
                                @click="peeked = peeked === r.sm.ID ? null : r.sm.ID"
                            >
                                <Eye class="size-4" />
                            </IconButton>
                        </template>
                        <MealPeekCard :meal="r.sm" :macros="r.macros">
                            <Button size="sm" :to="editTo(r.sm)">
                                <template #icon-left><Pencil class="size-4" /></template>
                                Edit meal
                            </Button>
                        </MealPeekCard>
                    </Popover>
                </template>
            </ListRow>
        </List>
        <Button :to="createTo" variant="ghost" block>
            <template #icon-left><Plus class="size-4" /></template>
            Create meal
        </Button>
    </section>
</template>
