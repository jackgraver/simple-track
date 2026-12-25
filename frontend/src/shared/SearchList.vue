<script setup lang="ts">
import { Check, ChevronDown, Plus } from "lucide-vue-next";
import { computed, nextTick, onMounted, ref, watch } from "vue";
import type { Component } from "vue";
import { useRouteSearch } from "~/api/search/queries";
import { SEARCH_DEBOUNCE_MS, SLOW_RESULTS_CLASS } from "~/composables/useServerSearch";
import { usePickedFlash } from "~/composables/usePickedFlash";
import { useListNavigation } from "~/composables/useListNavigation";
import { EmptyState, ErrorState, FilterInput, IconButton, Input, List, ListRow, type QueryFilter, SkeletonList, useDelayedFlag } from "~/shared/ui";
import { filterParams, filtersOnly, mayBecomeFilter, plainText, tokenize } from "~/shared/ui/filterQuery";

const props = withDefaults(defineProps<{
    route: string;
    onSelect: (item: any) => Promise<boolean>;
    onCreate?: (name: string) => Promise<boolean>;
    /** Verb for the create row, e.g. "Create and add". Defaults to "Create". */
    createLabel?: string;
    displayComponent?: Component;
    /** Rows get a chevron that expands this component (given `item`) under the row. */
    peekComponent?: Component;
    /** Ids already in the target list: shown muted with "Already in list" and not selectable. */
    existing?: readonly number[];
    autoFocus?: boolean;
    initialSearch?: string;
    /** No side padding: the search box and row highlights span the full width; row text keeps its inset. */
    flush?: boolean;
    /** Filters that can be typed in the search box, e.g. `high:protein`. */
    filters?: readonly QueryFilter[];
    searchPlaceholder?: string;
    /** An extra button at the end of the rows it `shows` for. */
    rowAction?: { icon: Component; label: (item: any) => string; shows: (item: any) => boolean; run: (item: any) => void };
}>(), { searchPlaceholder: "Search" });

const search = ref(props.initialSearch ?? "");
const tokens = computed(() => tokenize(search.value, props.filters ?? []));
const searchText = computed(() => (props.filters ? plainText(tokens.value) : search.value));
const FILTER_KEY_PAUSE_MS = 700;
const typingFilterKey = computed(() => mayBecomeFilter(search.value, props.filters ?? []));
const activeFilters = computed(() => filterParams(tokens.value));
const hasFilters = computed(() => Object.keys(activeFilters.value).length > 0);
const searchInput = ref<{ $el: HTMLElement } | null>(null);
const hasAutoFocused = ref(false);
const itemsContainer = ref<HTMLElement | null>(null);
const isHovering = ref(false);
const isFocused = ref(false);

const expandedKeys = ref<Set<string>>(new Set());
function togglePeek(key: string) {
    const next = new Set(expandedKeys.value);
    if (!next.delete(key)) next.add(key);
    expandedKeys.value = next;
}

const existingIds = computed(() => new Set(props.existing ?? []));
const isExisting = (item: Row) => existingIds.value.has((item.id ?? item.ID) as number);

const requestPath = computed(() =>
    props.route.startsWith("/") ? props.route : `/${props.route}`,
);

const { data, isPending, isError, error, refetch, isSlow, isSearching, q } = useRouteSearch(
    requestPath,
    searchText,
    () => !!props.route,
    activeFilters,
    () => (typingFilterKey.value ? FILTER_KEY_PAUSE_MS : SEARCH_DEBOUNCE_MS),
);

// The previous rows stay on screen while a search runs, so what they matched must too.
const resultFilters = ref(activeFilters.value);
watch(
    [isSearching, activeFilters],
    () => {
        if (!isSearching.value) resultFilters.value = activeFilters.value;
    },
    { flush: "post" },
);

type Row = { id?: number; ID?: number; name?: string; score?: number; entry_kind?: string };

const list = computed<Row[]>(() => searchRows(data.value));

/**
 * Rows from any picker response: an array, `{foods, composite_foods}` (merged, by the server's
 * `score` when it sends one, otherwise foods first), or an object's first array (`{exercises}`...).
 */
function searchRows(value: unknown): Row[] {
    if (!value) return [];
    if (Array.isArray(value)) return value as Row[];
    const obj = value as Record<string, unknown>;
    if ("foods" in obj || "composite_foods" in obj) {
        const foods = (Array.isArray(obj.foods) ? obj.foods : []) as Row[];
        const composites = (Array.isArray(obj.composite_foods) ? obj.composite_foods : []) as Row[];
        const merged = [...foods.map((f) => ({ ...f, entry_kind: f.entry_kind ?? "food" })), ...composites];
        const scored = merged.every((r) => typeof r.score === "number");
        return scored ? merged.sort((a, b) => (b.score as number) - (a.score as number)) : merged;
    }
    const firstArray = Object.values(obj).find((v) => Array.isArray(v));
    return (firstArray ?? []) as Row[];
}

const showCreate = computed(
    () => !isPending.value && searchText.value.trim().length > 0 && !(typingFilterKey.value && isSearching.value) && props.onCreate,
);

const navigableCount = computed(
    () => list.value.length + (showCreate.value ? 1 : 0),
);

const globalNavActive = computed(() => isHovering.value && !isFocused.value);
const { activeIndex, handleKey, setEnterHandler, reset } = useListNavigation(
    navigableCount,
    globalNavActive,
);

const rowKey = (item: any, index: number) => `${item.entry_kind ?? "food"}-${item.id ?? item.ID ?? index}`;
const { isPicked, ariaAnnouncement, flash: flashPicked, isUnmounted } = usePickedFlash(itemsContainer);

const handleFunctionCall = async <T extends (arg: any) => Promise<boolean>>(
    fn?: T,
    args?: any,
    key?: string,
) => {
    if (!fn) return;
    if (args && typeof args === "object" && isExisting(args)) return;
    const success = await fn(args);
    if (isUnmounted()) return;
    if (success) {
        if (key) flashPicked(key, args?.name ?? "");
        search.value = filtersOnly(tokens.value);
        reset();
    }
};

// New results (another query, or a refresh) can keep the same row count: don't leave the
// highlight on whatever row now sits at that index.
watch(list, () => reset());

// Create is the only row left: Enter picks it without arrowing down first. Only once the results
// are for what's typed, so a fast Enter can't create something the server was about to return.
const createIsOnlyRow = computed(() => !!showCreate.value && !isSearching.value && list.value.length === 0);

function selectActive() {
    if (activeIndex.value === -1) {
        if (createIsOnlyRow.value) handleFunctionCall(props.onCreate, searchText.value);
        return;
    }
    const createIdx = list.value.length;
    if (activeIndex.value < createIdx) {
        handleFunctionCall(
            props.onSelect,
            list.value[activeIndex.value],
            rowKey(list.value[activeIndex.value], activeIndex.value),
        );
    } else if (showCreate.value) {
        handleFunctionCall(props.onCreate, searchText.value);
    }
}

setEnterHandler(selectActive);

function onInputKeydown(e: KeyboardEvent) {
    if (e.key === "Enter") {
        e.preventDefault();
        selectActive();
        return;
    }
    handleKey(e);
    nextTick(() => {
        const el = itemsContainer.value?.querySelector("[aria-current=true]");
        el?.scrollIntoView({ block: "nearest" });
    });
}

const showSkeleton = useDelayedFlag(isPending);

const focusSearchInput = () => {
    if (!props.autoFocus || hasAutoFocused.value || isPending.value || !searchInput.value) {
        return;
    }
    hasAutoFocused.value = true;
    nextTick(() => searchInput.value?.$el.querySelector("input")?.focus());
};

onMounted(focusSearchInput);
watch(isPending, (pending) => {
    if (!pending) focusSearchInput();
});
</script>

<template>
    <div
        class="flex min-h-0 flex-1 flex-col gap-4 overflow-hidden"
        :class="flush ? 'py-2' : 'p-2'"
        @mouseenter="isHovering = true"
        @mouseleave="isHovering = false"
    >
        <span class="sr-only" role="status" aria-live="polite">{{ ariaAnnouncement }}</span>
        <FilterInput
            v-if="filters"
            ref="searchInput"
            v-model="search"
            :filters="filters"
            :placeholder="searchPlaceholder"
            aria-label="Search"
            :disabled="isPending && !isError"
            @keydown="onInputKeydown"
            @focusin="isFocused = true"
            @focusout="isFocused = false"
        />
        <Input
            v-else
            ref="searchInput"
            v-model="search"
            :placeholder="searchPlaceholder"
            aria-label="Search"
            autocomplete="off"
            :disabled="isPending && !isError"
            @keydown="onInputKeydown"
            @focusin="isFocused = true"
            @focusout="isFocused = false"
        />
        <div ref="itemsContainer" class="min-h-0 overflow-auto max-lg:max-h-[min(45dvh,20rem)] lg:flex-1">
            <ErrorState v-if="isError" :error="error" title="Couldn't load the list" compact @retry="refetch()" />
            <SkeletonList v-else-if="isPending && showSkeleton" :rows="4" :leading="false" />
            <List
                v-else-if="!isPending"
                class="transition-opacity duration-150"
                :class="isSlow ? SLOW_RESULTS_CLASS : ''"
                :aria-busy="isSearching"
            >
                <ListRow
                    v-for="(item, index) in list"
                    :key="rowKey(item, index)"
                    :data-key="rowKey(item, index)"
                    :selected="activeIndex === index"
                    :flush="flush"
                    :disabled="isExisting(item)"
                    @click="handleFunctionCall(onSelect, item, rowKey(item, index))"
                >
                    <component :is="props.displayComponent" v-if="props.displayComponent" :item="item" v-bind="filters ? { filters: resultFilters } : {}" />
                    <template v-else>{{ item.name || `#${item.id ?? item.ID}` }}</template>
                    <template #trailing>
                        <span v-if="isExisting(item)" class="text-xs">Already in list</span>
                        <Check v-else-if="isPicked(rowKey(item, index))" aria-hidden="true" class="size-4 text-success" />
                        <Plus v-else aria-hidden="true" class="size-4" />
                    </template>
                    <template v-if="peekComponent || rowAction?.shows(item)" #end>
                        <IconButton v-if="rowAction?.shows(item)" :label="rowAction.label(item)" @click="rowAction.run(item)">
                            <component :is="rowAction.icon" class="size-4" />
                        </IconButton>
                        <IconButton
                            v-if="peekComponent"
                            class="ml-2"
                            :label="expandedKeys.has(rowKey(item, index)) ? 'Hide items' : 'Show items'"
                            :aria-expanded="expandedKeys.has(rowKey(item, index))"
                            @click="togglePeek(rowKey(item, index))"
                        >
                            <ChevronDown
                                class="transition-transform duration-150"
                                :class="expandedKeys.has(rowKey(item, index)) ? 'rotate-180' : ''"
                            />
                        </IconButton>
                    </template>
                    <template v-if="peekComponent && expandedKeys.has(rowKey(item, index))" #below>
                        <component :is="peekComponent" :item="item" />
                    </template>
                </ListRow>
                <ListRow
                    v-if="showCreate"
                    :selected="activeIndex === list.length || createIsOnlyRow"
                    :flush="flush"
                    @click="handleFunctionCall(onCreate, searchText)"
                >
                    <template #leading><Plus aria-hidden="true" class="size-4" /></template>
                    {{ createLabel ?? "Create" }} "{{ searchText }}"
                </ListRow>
            </List>
            <template v-if="!isPending && !isError && !isSearching && !list.length">
                <EmptyState v-if="hasFilters && !(q && onCreate)" title="Nothing matches these filters" />
                <EmptyState v-else-if="!q" title="Nothing here yet" />
                <EmptyState v-else-if="!onCreate" :title="`${search} does not exist`" />
            </template>
        </div>
    </div>
</template>
