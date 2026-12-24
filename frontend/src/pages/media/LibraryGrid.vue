<script setup lang="ts">
import { computed, TransitionGroup } from "vue";
import type { UseQueryReturnType } from "@tanstack/vue-query";
import type { RouteLocationRaw } from "vue-router";
import { Ellipsis, GripVertical, Plus } from "lucide-vue-next";
import type { MediaItem, MediaListParams, MediaType } from "~/api/media/types";
import { Button, EmptyState, ErrorState, IconButton, Menu, Skeleton, Sortable, SortableItem, useDelayedFlag } from "~/shared/ui";
import MediaCard from "./MediaCard.vue";
import { MEDIA_TYPE_PLURALS } from "./labels";
import { type BrowseState, type LibrarySort, type LibraryView, VIEW_LABELS, viewPlace } from "./listState";
import { useRankedReorder } from "./useRankedReorder";

const props = defineProps<{
    view: LibraryView;
    type: MediaType | "";
    sort: LibrarySort;
    /** The search as typed, shown back; "" when not searching. */
    term: string;
    query: UseQueryReturnType<MediaItem[], Error>;
    params: MediaListParams;
    linkTo: (item: MediaItem) => RouteLocationRaw;
    selectedId: number | null;
    isDesktop: boolean;
    addTo: RouteLocationRaw;
    gridClass: string;
    canWrite: boolean;
}>();
const emit = defineEmits<{ change: [next: Partial<BrowseState>] }>();

const items = computed(() => props.query.data.value ?? []);
const showSkeleton = useDelayedFlag(() => props.query.data.value === undefined && !props.query.isError.value);
const where = computed(() => viewPlace(props.view));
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
    <section aria-label="Library" class="flex flex-col gap-4">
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
        <EmptyState v-else-if="!items.length" :title="emptyTitle" :description="term && canWrite ? 'Look it up and add it instead.' : undefined">
            <template #action>
                <div class="flex flex-wrap justify-center gap-2">
                    <Button v-if="term && canWrite" variant="primary" :to="addTo">Add “{{ term }}”</Button>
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
                    <SortableItem v-for="(item, index) in items" v-slot="{ dragging }" :id="item.ID" :key="item.ID" :index :disabled="!ranking || !canWrite" variant="plain">
                        <MediaCard
                            :item
                            :to="linkTo(item)"
                            :lifted="dragging"
                            :rank="ranking ? index + 1 : undefined"
                            :show-progress="item.status === 'in_progress'"
                            :selected="selectedId === item.ID"
                            :sortable="ranking && canWrite"
                            :actions-on-hover="isDesktop"
                            class="outline-offset-4 transition-[outline-color] duration-250"
                            :class="movingId === item.ID ? 'outline-2 outline-accent' : 'outline-0 outline-transparent'"
                        >
                            <template v-if="ranking && canWrite" #actions>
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
                        v-if="term && canWrite"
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
