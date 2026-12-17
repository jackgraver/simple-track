<script setup lang="ts">
import { computed, TransitionGroup } from "vue";
import type { UseQueryReturnType } from "@tanstack/vue-query";
import type { RouteLocationRaw } from "vue-router";
import { Ellipsis, GripVertical, Plus, SlidersHorizontal, X } from "lucide-vue-next";
import { MEDIA_TYPES, type MediaItem, type MediaListParams, type MediaStats, type MediaType } from "~/api/media/types";
import { Button, EmptyState, ErrorState, Field, IconButton, Menu, Popover, Select, Skeleton, Sortable, SortableItem, useDelayedFlag } from "~/shared/ui";
import MediaCard from "./MediaCard.vue";
import { archiveCount } from "./domain/dashboard";
import { MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS, MEDIA_TYPE_PLURALS } from "./labels";
import { LIBRARY_VIEWS, type BrowseState, type LibrarySort, type LibraryView } from "./listState";
import { useRankedReorder } from "./useRankedReorder";

const props = defineProps<{
    view: LibraryView;
    type: MediaType | "";
    sort: LibrarySort;
    /** The search as typed, shown back; "" when not searching. */
    term: string;
    query: UseQueryReturnType<MediaItem[], Error>;
    params: MediaListParams;
    stats: MediaStats | null;
    linkTo: (item: MediaItem) => RouteLocationRaw;
    selectedId: number | null;
    isDesktop: boolean;
    addTo: RouteLocationRaw;
    gridClass: string;
}>();
const emit = defineEmits<{ change: [next: Partial<BrowseState>]; exit: [] }>();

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
        const s = props.stats;
        const count = !s || v === "favorites" ? null : v === "all" ? s.total : v === "archive" ? archiveCount(s.by_status) : (s.by_status[v] ?? 0);
        return { value: v, label: VIEW_LABELS[v], count };
    }),
);

const typeOptions = [{ label: "All types", value: "" as const }, ...MEDIA_TYPES.map((t) => ({ label: MEDIA_TYPE_LABELS[t], value: t }))];
const sortOptions = computed<{ label: string; value: LibrarySort }[]>(() => [
    ...(props.view === "planned" ? [{ label: "Priority", value: "priority" as const }] : []),
    { label: "Recently updated", value: "updated" },
    { label: "Recently added", value: "created" },
    { label: "Recently finished", value: "finished" },
    { label: "Rating", value: "rating" },
    { label: "Title", value: "title" },
    { label: "Release year", value: "release" },
]);
const filterCount = computed(() => (props.type ? 1 : 0) + (props.sort !== (props.view === "planned" ? "priority" : "updated") ? 1 : 0));
const typeModel = computed({ get: () => props.type, set: (type: MediaType | "") => emit("change", { type }) });
const sortModel = computed({ get: () => props.sort, set: (sort: LibrarySort) => emit("change", { sort }) });

const items = computed(() => props.query.data.value ?? []);
const showSkeleton = useDelayedFlag(() => props.query.data.value === undefined && !props.query.isError.value);
const where = computed(() => (props.view === "all" ? "on your list" : `in ${VIEW_LABELS[props.view]}`));
const countText = computed(() => {
    if (props.query.data.value === undefined) return "";
    const n = items.value.length;
    if (props.term) return `${n === 1 ? "1 match" : `${n} matches`} ${where.value}`;
    return n === 1 ? "1 item" : `${n} items`;
});
const emptyTitle = computed(() => {
    if (props.term) return `Nothing ${where.value} matches “${props.term}”`;
    if (props.type) return `No ${MEDIA_TYPE_PLURALS[props.type].toLowerCase()} ${where.value}`;
    return props.view === "all" ? "Nothing on your list yet" : `Nothing in ${VIEW_LABELS[props.view]} yet`;
});

// A search comes back in relevance order, not by rank, so it can't show or change ranks. A type
// filter can: its saves swap among the slots they hold.
const ranking = computed(() => props.view === "planned" && props.sort === "priority" && !props.params.q);
const { movingId, announcement, rankMenu, onRankMenu, onDragReorder } = useRankedReorder(items, computed(() => props.params));
</script>

<template>
    <section aria-labelledby="media-library-title" class="flex flex-col gap-4">
        <div class="flex items-center gap-3">
            <h2 id="media-library-title" class="m-0 text-base font-semibold text-fg">Library</h2>
            <span class="min-w-0 truncate text-sm text-fg-muted tabular-nums" aria-live="polite">{{ countText }}</span>
            <div class="ml-auto flex shrink-0 items-center gap-1">
                <Popover trigger-label="Filters" align="end">
                    <template #trigger>
                        <span class="inline-flex min-h-touch items-center gap-2 rounded-control px-3 text-sm text-fg-muted hover:bg-surface-3 hover:text-fg lg:min-h-control-sm">
                            <SlidersHorizontal aria-hidden="true" class="size-4" />Filters
                            <span v-if="filterCount" class="text-xs text-accent tabular-nums">{{ filterCount }}</span>
                        </span>
                    </template>
                    <div class="flex w-56 flex-col gap-3">
                        <Field label="Type"><Select v-model="typeModel" :options="typeOptions" /></Field>
                        <Field label="Sort by"><Select v-model="sortModel" :options="sortOptions" /></Field>
                    </div>
                </Popover>
                <IconButton label="Back to dashboard" size="sm" @click="emit('exit')"><X /></IconButton>
            </div>
        </div>

        <div role="group" aria-label="View" class="-mx-4 flex gap-1 overflow-x-auto px-4 lg:mx-0 lg:flex-wrap lg:px-0">
            <Button
                v-for="v in views"
                :key="v.value"
                size="sm"
                :variant="view === v.value ? 'secondary' : 'ghost'"
                :aria-pressed="view === v.value"
                @click="emit('change', { view: v.value })"
            >
                {{ v.label }} <span v-if="v.count != null" class="text-xs text-fg-subtle tabular-nums">{{ v.count }}</span>
            </Button>
        </div>

        <p class="sr-only" aria-live="polite">{{ announcement }}</p>
        <ErrorState v-if="query.isError.value && !query.data.value" :error="query.error.value" title="Couldn't load your list" @retry="query.refetch()" />
        <div v-else-if="query.data.value === undefined" :class="gridClass">
            <template v-if="showSkeleton">
                <div v-for="n in 8" :key="n" class="flex flex-col gap-2">
                    <div class="aspect-[2/3] w-full"><Skeleton shape="block" width="100%" height="100%" /></div>
                    <Skeleton width="75%" />
                </div>
            </template>
        </div>
        <EmptyState v-else-if="!items.length" :title="emptyTitle" :description="term ? 'Look it up and add it instead.' : undefined">
            <template #action>
                <div class="flex flex-wrap justify-center gap-2">
                    <Button v-if="term" variant="primary" :to="addTo">Add “{{ term }}”</Button>
                    <Button v-if="term && view !== 'all'" @click="emit('change', { view: 'all', type: '' })">Search everything</Button>
                    <Button v-else-if="type" @click="emit('change', { type: '' })">Show all types</Button>
                </div>
            </template>
        </EmptyState>
        <template v-else>
            <Sortable @reorder="onDragReorder">
                <TransitionGroup
                    :key="view"
                    tag="div"
                    :move-class="movingId !== null ? 'transition-transform duration-250 ease-out' : ''"
                    :class="[gridClass, query.isPlaceholderData.value ? 'opacity-60' : '']"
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
                    <router-link
                        v-if="term"
                        key="add"
                        :to="addTo"
                        class="flex aspect-[2/3] flex-col items-center justify-center gap-2 rounded-card border border-dashed border-line px-3 text-center text-sm text-fg-muted no-underline hover:bg-surface-2 hover:text-fg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                    >
                        <Plus aria-hidden="true" class="size-5" />
                        <span class="line-clamp-3">Add “{{ term }}”</span>
                    </router-link>
                </TransitionGroup>
            </Sortable>
        </template>
    </section>
</template>
