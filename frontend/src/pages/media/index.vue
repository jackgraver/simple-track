<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, TransitionGroup, watch } from "vue";
import {
    MEDIA_STATUSES,
    MEDIA_TYPES,
    type MediaItem,
    type MediaListParams,
    type MediaStatus,
    type MediaType,
} from "~/api/media/types";
import { MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS } from "./labels";
import { mediaQueries, useMediaList, useMediaStats } from "~/api/media/queries";
import { useQueryClient } from "@tanstack/vue-query";
import { Ellipsis, GripVertical } from "lucide-vue-next";
import {
    Button,
    Checkbox,
    EmptyState,
    ErrorState,
    IconButton,
    Input,
    Menu,
    Page,
    Select,
    Skeleton,
    Sortable,
    SortableItem,
    useDelayedFlag,
    useIsDesktop,
} from "~/shared/ui";
import { loadMediaListState, saveMediaListState } from "./listState";
import MediaCard from "./MediaCard.vue";
import { useRankedReorder } from "./useRankedReorder";

// Filters survive a trip to an item and back (and a reload) for a while: see listState.ts.
const initial = loadMediaListState();
const status = ref<MediaStatus | "">(initial.status);
const type = ref<MediaType | "">(initial.type);
const search = ref(initial.search);
const sort = ref<NonNullable<MediaListParams["sort"]>>(initial.sort);
const favoritesOnly = ref(initial.favoritesOnly);
watch(
    [status, type, search, sort, favoritesOnly],
    () =>
        saveMediaListState({
            status: status.value,
            type: type.value,
            search: search.value,
            sort: sort.value,
            favoritesOnly: favoritesOnly.value,
        }),
    { immediate: true },
);

const typeOptions = [
    { label: "All types", value: "" as const },
    ...MEDIA_TYPES.map((t) => ({ label: MEDIA_TYPE_LABELS[t], value: t })),
];
type Sort = NonNullable<MediaListParams["sort"]>;
const sortOptions = computed<{ label: string; value: Sort }[]>(() => [
    ...(status.value === "planned" ? [{ label: "Priority", value: "priority" as const }] : []),
    { label: "Recently updated", value: "updated" as const },
    { label: "Recently added", value: "created" as const },
    { label: "Recently finished", value: "finished" as const },
    { label: "Rating", value: "rating" as const },
    { label: "Title", value: "title" as const },
    { label: "Release year", value: "release" as const },
]);
// Priority only exists on "Want to", and is its default there; other sorts carry across tabs.
function sortForTab(tab: MediaStatus | "", current: Sort): Sort {
    if (tab === "planned" && current === "updated") return "priority";
    if (tab !== "planned" && current === "priority") return "updated";
    return current;
}
watch(status, (tab) => (sort.value = sortForTab(tab, sort.value)));
// Debounced copy of the search box drives the query key; filters change the key, cached lists show instantly.
const debouncedSearch = ref(initial.search);
function listParams(tab: MediaStatus | "", tabSort: Sort): MediaListParams {
    return {
        status: tab || undefined,
        type: type.value || undefined,
        q: debouncedSearch.value.trim() || undefined,
        favorite: favoritesOnly.value || undefined,
        sort: tabSort,
    };
}
const params = computed(() => listParams(status.value, sort.value));
const listQuery = useMediaList(params);

// Warm every other tab so switching tabs swaps the cards at once instead of showing the old list.
const queryClient = useQueryClient();
onMounted(() => {
    for (const tab of ["", ...MEDIA_STATUSES] as const) {
        if (tab !== status.value) void queryClient.prefetchQuery(mediaQueries.list(listParams(tab, sortForTab(tab, sort.value))));
    }
});
const statsQuery = useMediaStats();
const items = computed<MediaItem[]>(() => listQuery.data.value ?? []);
const stats = computed(() => statsQuery.data.value ?? null);
// Skeleton only on a true cold load (no data at all).
const isLoading = computed(() => listQuery.isPending.value);
const isRefreshing = computed(() => listQuery.isPlaceholderData.value);
const hasError = computed(() => listQuery.isError.value && listQuery.data.value === undefined);
const loadError = computed(() => listQuery.error.value);
const showSkeleton = useDelayedFlag(isLoading);

const statusTabs = computed(() => [
    { value: "" as const, label: "All", count: stats.value?.total ?? 0 },
    ...MEDIA_STATUSES.map((s) => ({
        value: s,
        label: MEDIA_STATUS_LABELS[s],
        count: stats.value?.by_status[s] ?? 0,
    })),
]);

let searchTimer: ReturnType<typeof setTimeout> | undefined;
watch(search, (value) => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => (debouncedSearch.value = value), 250);
});
onBeforeUnmount(() => clearTimeout(searchTimer));

function load() {
    void listQuery.refetch();
    void statsQuery.refetch();
}

// A search comes back in relevance order, not by rank, so it can't show or change ranks.
const ranking = computed(() => status.value === "planned" && sort.value === "priority" && !params.value.q);
const isDesktop = useIsDesktop();
const { movingId, announcement, rankMenu, onRankMenu, onDragReorder } = useRankedReorder(items, params);
</script>

<template>
    <Page title="Media" class="max-w-5xl">
        <template #meta>
            <template v-if="stats">
                {{ stats.completed_this_year }} finished this year<template v-if="stats.average_rating != null">
                    · avg ★ {{ stats.average_rating.toFixed(1) }}</template>
            </template>
            <template v-else>Things you've watched, read and played</template>
        </template>
        <template #actions>
            <Button :to="{ name: 'media-rank' }">Rank</Button>
            <Button
                variant="primary"
                :to="{ name: 'media-new', query: status === 'planned' ? { status: 'planned' } : undefined }"
                >Add</Button
            >
        </template>

        <nav aria-label="Status" class="-mx-4 flex gap-1 overflow-x-auto px-4 pb-1 lg:mx-0 lg:px-0">
            <Button
                v-for="tab in statusTabs"
                :key="tab.value"
                :variant="status === tab.value ? 'secondary' : 'ghost'"
                size="sm"
                :aria-pressed="status === tab.value"
                @click="status = tab.value"
            >
                {{ tab.label }} <span class="text-xs text-fg-subtle tabular-nums">{{ tab.count }}</span>
            </Button>
        </nav>

        <div class="grid gap-2 lg:grid-cols-[1fr_auto_auto_auto]">
            <Input v-model="search" type="search" placeholder="Search title or creator" aria-label="Search title or creator" />
            <Select v-model="type" :options="typeOptions" aria-label="Type" />
            <Select v-model="sort" :options="sortOptions" aria-label="Sort by" />
            <Checkbox v-model="favoritesOnly" label="Favourites" />
        </div>

        <p class="sr-only" aria-live="polite">{{ announcement }}</p>
        <ErrorState v-if="hasError" :error="loadError" title="Couldn't load media" @retry="load" />
        <div v-else-if="showSkeleton" class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            <div v-for="n in 10" :key="n" class="flex flex-col gap-2">
                <div class="aspect-[2/3] w-full"><Skeleton shape="block" width="100%" height="100%" /></div>
                <Skeleton width="75%" />
            </div>
        </div>
        <EmptyState
            v-else-if="!isLoading && !items.length"
            title="Nothing here yet"
            description="Add something you've watched, read or played."
        >
            <template #action>
                <Button variant="primary" :to="{ name: 'media-new' }">Add something</Button>
            </template>
        </EmptyState>
        <Sortable v-else-if="items.length" @reorder="onDragReorder">
            <TransitionGroup
                :key="status"
                tag="section"
                :move-class="movingId !== null ? 'transition-transform duration-250 ease-out' : ''"
                class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5"
                :class="isRefreshing ? 'opacity-60' : ''"
            >
                <SortableItem v-for="(item, index) in items" v-slot="{ dragging }" :id="item.ID" :key="item.ID" :index :disabled="!ranking" variant="plain">
                    <MediaCard
                        :item
                        :lifted="dragging"
                        :rank="ranking ? index + 1 : undefined"
                        :show-status="status === ''"
                        :sortable="ranking"
                        class="outline-offset-4 transition-[outline-color] duration-250"
                        :class="movingId === item.ID ? 'outline-2 outline-accent' : 'outline-0 outline-transparent'"
                    >
                        <template v-if="ranking" #actions>
                            <div class="flex items-center rounded-control border border-line bg-surface shadow-sm">
                                <span v-if="isDesktop" title="Drag to reorder" class="flex size-control-sm cursor-grab items-center justify-center text-fg-muted">
                                    <GripVertical aria-hidden="true" class="size-4" />
                                </span>
                                <Menu :items="rankMenu(index)" align="end" @select="onRankMenu($event, index)">
                                    <IconButton :label="`Reorder ${item.title}`" size="sm" variant="secondary"><Ellipsis /></IconButton>
                                </Menu>
                            </div>
                        </template>
                    </MediaCard>
                </SortableItem>
            </TransitionGroup>
        </Sortable>
    </Page>
</template>
