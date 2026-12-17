<script setup lang="ts">
import { computed, onBeforeUnmount, ref, TransitionGroup, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Ellipsis, GripVertical, SlidersHorizontal } from "lucide-vue-next";
import { MEDIA_TYPES, type MediaItem, type MediaType } from "~/api/media/types";
import { useMediaList, useMediaStats } from "~/api/media/queries";
import {
    Button,
    EmptyState,
    ErrorState,
    Field,
    IconButton,
    Input,
    Menu,
    Page,
    Popover,
    Select,
    Skeleton,
    Sortable,
    SortableItem,
    useDelayedFlag,
} from "~/shared/ui";
import DetailPanel from "./DetailPanel.vue";
import MediaCard from "./MediaCard.vue";
import { archiveCount, PLANNED_QUEUE } from "./domain/dashboard";
import { MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS } from "./labels";
import { LIBRARY_VIEWS, type LibrarySort, type LibraryView, libraryParams, loadMediaListState, saveMediaListState, sortForView } from "./listState";
import { useMediaSelection } from "./useMediaSelection";
import { useRankedReorder } from "./useRankedReorder";

const route = useRoute();
const router = useRouter();
const { selectedId, linkTo, close, isDesktop } = useMediaSelection();

// Filters survive a trip to an item and back (and a reload) for a while: see listState.ts. A
// `?view=` link (from the dashboard) wins over the remembered view.
const initial = loadMediaListState();
const linkedView = LIBRARY_VIEWS.find((v) => v === route.query.view);
const view = ref<LibraryView>(linkedView ?? initial.view);
const type = ref<MediaType | "">(initial.type);
const search = ref(initial.search);
const sort = ref<LibrarySort>(sortForView(view.value, initial.sort));
watch(
    [view, type, search, sort],
    () => saveMediaListState({ view: view.value, type: type.value, search: search.value, sort: sort.value }),
    { immediate: true },
);
watch(view, (v) => {
    sort.value = sortForView(v, sort.value);
    if (route.query.view) {
        const { view: _view, ...rest } = route.query;
        void router.replace({ query: rest });
    }
});

const debouncedSearch = ref(initial.search);
let searchTimer: ReturnType<typeof setTimeout> | undefined;
watch(search, (value) => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => (debouncedSearch.value = value), 250);
});
onBeforeUnmount(() => clearTimeout(searchTimer));

const params = computed(() => libraryParams({ view: view.value, type: type.value, sort: sort.value }, debouncedSearch.value));
const listQuery = useMediaList(params);
const statsQuery = useMediaStats();
const plannedQuery = useMediaList(PLANNED_QUEUE);
const stats = computed(() => statsQuery.data.value ?? null);
const items = computed<MediaItem[]>(() => listQuery.data.value ?? []);
const isLoading = computed(() => listQuery.isPending.value);
const showSkeleton = useDelayedFlag(isLoading);

const VIEW_LABELS: Record<LibraryView, string> = {
    in_progress: MEDIA_STATUS_LABELS.in_progress,
    planned: MEDIA_STATUS_LABELS.planned,
    completed: MEDIA_STATUS_LABELS.completed,
    favorites: "Favourites",
    archive: "Archive",
    all: "All",
};
const views = computed(() =>
    LIBRARY_VIEWS.map((v) => {
        const s = stats.value;
        const count = !s
            ? null
            : v === "all"
              ? s.total
              : v === "archive"
                ? archiveCount(s.by_status)
                : v === "favorites"
                  ? null
                  : (s.by_status[v] ?? 0);
        return { value: v, label: VIEW_LABELS[v], count };
    }),
);

const typeOptions = [{ label: "All types", value: "" as const }, ...MEDIA_TYPES.map((t) => ({ label: MEDIA_TYPE_LABELS[t], value: t }))];
const sortOptions = computed<{ label: string; value: LibrarySort }[]>(() => [
    ...(view.value === "planned" ? [{ label: "Priority", value: "priority" as const }] : []),
    { label: "Recently updated", value: "updated" as const },
    { label: "Recently added", value: "created" as const },
    { label: "Recently finished", value: "finished" as const },
    { label: "Rating", value: "rating" as const },
    { label: "Title", value: "title" as const },
    { label: "Release year", value: "release" as const },
]);
const filterCount = computed(() => (type.value ? 1 : 0) + (sort.value !== sortForView(view.value, "updated") ? 1 : 0));

// A search comes back in relevance order, not by rank, so it can't show or change ranks. A type
// filter can: its saves swap among the slots they hold.
const ranking = computed(() => view.value === "planned" && sort.value === "priority" && !params.value.q);
const { movingId, announcement, rankMenu, onRankMenu, onDragReorder } = useRankedReorder(items, params);
</script>

<template>
    <Page title="Library" class="pb-above-tabbar lg:min-h-0 lg:flex-1 lg:pb-0">
        <template #meta><router-link :to="{ name: 'media' }">Back to Media</router-link></template>
        <template #actions>
            <Button variant="primary" :to="{ name: 'media-new', query: view === 'planned' ? { status: 'planned' } : undefined }">Add</Button>
        </template>

        <div class="flex flex-col gap-4 lg:grid lg:min-h-0 lg:flex-1 lg:gap-8" :class="selectedId !== null ? 'lg:grid-cols-[11rem_minmax(0,1fr)_22.5rem]' : 'lg:grid-cols-[11rem_minmax(0,1fr)]'">
            <nav aria-label="Views" class="-mx-4 flex gap-1 overflow-x-auto px-4 lg:mx-0 lg:flex-col lg:overflow-visible lg:px-0">
                <Button
                    v-for="v in views"
                    :key="v.value"
                    size="sm"
                    :variant="view === v.value ? 'secondary' : 'ghost'"
                    :aria-pressed="view === v.value"
                    class="lg:justify-between"
                    @click="view = v.value"
                >
                    {{ v.label }} <span v-if="v.count != null" class="text-xs text-fg-subtle tabular-nums">{{ v.count }}</span>
                </Button>
            </nav>

            <div class="flex min-w-0 flex-col gap-4 lg:-mx-1 lg:min-h-0 lg:overflow-y-auto lg:px-1 lg:pt-1 lg:pb-6">
                <div class="flex gap-2">
                    <div class="min-w-0 flex-1">
                        <Input v-model="search" type="search" placeholder="Search title or creator" aria-label="Search title or creator" />
                    </div>
                    <Popover trigger-label="Filters" align="end">
                        <template #trigger>
                            <span class="inline-flex min-h-touch items-center gap-2 rounded-control border border-line bg-surface-2 px-3 text-sm text-fg hover:bg-surface-3 lg:min-h-row">
                                <SlidersHorizontal aria-hidden="true" class="size-4" />Filters
                                <span v-if="filterCount" class="text-xs text-accent tabular-nums">{{ filterCount }}</span>
                            </span>
                        </template>
                        <div class="flex w-56 flex-col gap-3">
                            <Field label="Type"><Select v-model="type" :options="typeOptions" /></Field>
                            <Field label="Sort by"><Select v-model="sort" :options="sortOptions" /></Field>
                        </div>
                    </Popover>
                </div>

                <p class="sr-only" aria-live="polite">{{ announcement }}</p>
                <ErrorState v-if="listQuery.isError.value && !listQuery.data.value" :error="listQuery.error.value" title="Couldn't load media" @retry="listQuery.refetch()" />
                <div v-else-if="isLoading" class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-[repeat(auto-fill,minmax(8rem,1fr))]">
                    <template v-if="showSkeleton">
                        <div v-for="n in 10" :key="n" class="flex flex-col gap-2">
                            <div class="aspect-[2/3] w-full"><Skeleton shape="block" width="100%" height="100%" /></div>
                            <Skeleton width="75%" />
                        </div>
                    </template>
                </div>
                <EmptyState
                    v-else-if="!items.length"
                    :title="params.q || type ? 'No matches' : 'Nothing here yet'"
                    :description="params.q || type ? 'Try another search or clear the filters.' : 'Add something you\'ve watched, read or played.'"
                >
                    <template v-if="!params.q && !type" #action>
                        <Button variant="primary" :to="{ name: 'media-new' }">Add something</Button>
                    </template>
                </EmptyState>
                <Sortable v-else @reorder="onDragReorder">
                    <TransitionGroup
                        :key="view"
                        tag="section"
                        :move-class="movingId !== null ? 'transition-transform duration-250 ease-out' : ''"
                        class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-[repeat(auto-fill,minmax(8rem,1fr))]"
                        :class="listQuery.isPlaceholderData.value ? 'opacity-60' : ''"
                    >
                        <SortableItem v-for="(item, index) in items" v-slot="{ dragging }" :id="item.ID" :key="item.ID" :index :disabled="!ranking" variant="plain">
                            <MediaCard
                                :item
                                :to="linkTo(item)"
                                :lifted="dragging"
                                :rank="ranking ? index + 1 : undefined"
                                :show-progress="item.status === 'in_progress'"
                                :selected="selectedId === item.ID"
                                :sortable="ranking"
                                :actions-on-hover="isDesktop"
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
            </div>

            <aside v-if="selectedId !== null" class="lg:-mx-1 lg:min-h-0 lg:overflow-y-auto lg:px-1 lg:pt-1 lg:pb-6" aria-label="Details">
                <DetailPanel :id="selectedId" :key="selectedId" :planned="plannedQuery.data.value ?? []" @close="close" />
            </aside>
        </div>
    </Page>
</template>
