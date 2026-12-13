<script setup lang="ts">
import { Copy, Eye, Pencil, Plus, Search, X } from "lucide-vue-next";
import { computed, ref, watch } from "vue";
import type { SavedMeal } from "~/api/diet/types";
import { formatInt } from "~/pages/diet/home/dietDay";
import { editSavedMealTo, useSavedMealActions } from "~/pages/diet/saved-meals/useSavedMealActions";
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
import { EMPTY_SELECTION, pick, pruneSelection, railSections, type RailTab, type Selection } from "./domain/mealRail";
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
const emit = defineEmits<{ add: [meals: SavedMeal[]]; retry: []; create: [] }>();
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
const sections = computed(() => railSections(props.savedMeals, tab.value, query.value, left.value));
const order = computed(() => [...sections.value.top, ...sections.value.others].map((m) => m.ID));
const byId = computed(() => new Map(props.savedMeals.map((m) => [m.ID, m])));
const picked = computed(() => selection.value.ids.map((id) => byId.value.get(id)).filter((m): m is SavedMeal => !!m));

watch(
    () => props.savedMeals.map((m) => m.ID),
    (ids) => (selection.value = pruneSelection(selection.value, ids)),
);

const toRows = (list: SavedMeal[]) =>
    list.map((sm) => {
        const macros = savedMealMacros(sm);
        const at = selection.value.ids.indexOf(sm.ID);
        return {
            sm,
            macros,
            order: at >= 0 ? at + 1 : null,
            after: props.target ? props.target.plannedKcal + macros.calories : null,
        };
    });
const groups = computed(() =>
    [
        { key: "top", heading: null, rows: toRows(sections.value.top) },
        { key: "others", heading: sections.value.top.length ? "Others" : null, rows: toRows(sections.value.others) },
    ].filter((g) => g.rows.length),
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
// One peek popover for the list: it moves between meals instead of reopening.
const peeked = ref<{ id: number; el: HTMLElement } | null>(null);
const peekOpen = computed({
    get: () => peeked.value !== null,
    set: (v) => {
        if (!v) peeked.value = null;
    },
});
const peekMeal = computed(() => (peeked.value ? byId.value.get(peeked.value.id) ?? null : null));
function onPeek(id: number, e: MouseEvent) {
    peeked.value = peeked.value?.id === id ? null : { id, el: e.currentTarget as HTMLElement };
}
const { busy, duplicate } = useSavedMealActions();

const fitsNote = computed(() => {
    if (tab.value !== "fits" || !props.target) return "";
    if (left.value === null) return `No kcal target on ${props.target.label}`;
    return left.value > 0
        ? `${formatInt(left.value)} kcal left on ${props.target.label}`
        : `${props.target.label} is ${formatInt(-left.value)} kcal over`;
});
</script>

<template>
    <section aria-label="Meals" class="flex min-h-0 flex-1 flex-col gap-3">
        <Input v-model="query" type="search" placeholder="Search meals" aria-label="Search meals" enterkeyhint="search">
            <template #prefix><Search class="size-4" aria-hidden="true" /></template>
        </Input>
        <SegmentedControl v-model="tab" :options="tabs" label="Sort meals" size="sm" />
        <p v-if="fitsNote" class="m-0 text-xs text-fg-muted">{{ fitsNote }}</p>

        <div class="flex min-h-0 flex-1 flex-col">
            <ErrorState v-if="error" compact title="Couldn't load your meals" :error="error" @retry="emit('retry')" />
            <SkeletonList v-else-if="pending" :rows="showSkeleton ? 6 : 0" :leading="false" />
            <EmptyState v-else-if="!savedMeals.length" title="No meals yet">
                <template #action><Button @click="emit('create')">Create meal</Button></template>
            </EmptyState>
            <p v-else-if="!groups.length" class="m-0 py-4 text-center text-sm text-fg-muted">No meals match “{{ query }}”.</p>
            <div v-else class="-mx-1 flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto">
                <template v-for="g in groups" :key="g.key">
                    <h3 v-if="g.heading" class="m-0 flex items-center gap-2 px-1 text-xs font-semibold tracking-wide text-fg-muted uppercase">
                        <span class="h-px flex-1 bg-line" aria-hidden="true"></span>
                        {{ g.heading }}
                        <span class="h-px flex-1 bg-line" aria-hidden="true"></span>
                    </h3>
                    <List plain>
                        <ListRow
                            v-for="r in g.rows"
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
                                {{ formatInt(r.macros.calories) }} kcal ·
                                <span class="text-macro-protein">{{ formatInt(r.macros.protein) }}</span>P<template v-if="r.sm.planned_count">
                                    · ×{{ r.sm.planned_count }}</template
                                >
                            </template>
                            <template v-if="mode === 'add' && r.after !== null" #trailing>
                                <span :aria-label="`${target?.label} would be ${formatInt(r.after)} kcal`">→ {{ formatInt(r.after) }}</span>
                            </template>
                            <template #end>
                                <IconButton
                                    data-peek-anchor
                                    :label="`Show what's in ${r.sm.name}`"
                                    size="sm"
                                    :aria-expanded="peeked?.id === r.sm.ID"
                                    @click="(e: MouseEvent) => onPeek(r.sm.ID, e)"
                                >
                                    <Eye class="size-4" />
                                </IconButton>
                            </template>
                        </ListRow>
                    </List>
                </template>
            </div>
        </div>
        <!-- Picks take the Create meal slot: same height, so the list above never moves. -->
        <div
            v-if="selection.ids.length"
            class="flex min-h-touch shrink-0 items-center gap-2 rounded-control bg-accent-soft pl-3 pr-1 text-sm lg:min-h-row"
            role="status"
        >
            <span class="min-w-0 flex-1 truncate text-fg">{{ picked.length }} picked</span>
            <Button v-if="mode === 'add' && target" size="sm" variant="primary" @click="addPicked">
                Add to {{ target.label }}
            </Button>
            <IconButton label="Clear picked meals" size="sm" @click="selection = EMPTY_SELECTION">
                <X class="size-4" />
            </IconButton>
        </div>
        <Button v-else variant="ghost" block class="shrink-0" @click="emit('create')">
            <template #icon-left><Plus class="size-4" /></template>
            Create meal
        </Button>
        <Popover
            v-model:open="peekOpen"
            :reference="peeked?.el ?? null"
            keep-open-on="[data-peek-anchor]"
            :label="peekMeal?.name"
            :side="isDesktop ? 'right' : 'bottom'"
            align="start"
        >
            <MealPeekCard v-if="peekMeal" :meal="peekMeal" :macros="savedMealMacros(peekMeal)">
                <Button size="sm" :to="editSavedMealTo(peekMeal)">
                    <template #icon-left><Pencil class="size-4" /></template>
                    Edit meal
                </Button>
                <Button size="sm" :loading="busy.has(peekMeal.ID)" @click="duplicate(peekMeal, savedMeals)">
                    <template #icon-left><Copy class="size-4" /></template>
                    Duplicate
                </Button>
            </MealPeekCard>
        </Popover>
    </section>
</template>
