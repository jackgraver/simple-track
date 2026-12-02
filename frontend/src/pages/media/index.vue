<script setup lang="ts">
import { computed, onBeforeUnmount, ref, TransitionGroup, watch } from "vue";
import {
    MEDIA_STATUS_LABELS,
    MEDIA_STATUSES,
    MEDIA_TYPE_LABELS,
    MEDIA_TYPES,
    type MediaItem,
    type MediaListParams,
    type MediaStatus,
    type MediaType,
} from "~/api/media/api";
import { useMediaList, useMediaStats, useReorderPlannedMedia } from "~/api/media/queries";
import { ArrowDown, ArrowDownToLine, ArrowUp, ArrowUpToLine, Check, Ellipsis, GripVertical, Heart } from "lucide-vue-next";
import {
    Badge,
    Button,
    Checkbox,
    CoverImage,
    EmptyState,
    ErrorState,
    IconButton,
    Input,
    Menu,
    PageHeader,
    Select,
    Skeleton,
    useDelayedFlag,
    useIsDesktop,
    type MenuItem,
} from "~/shared/ui";
import { loadMediaListState, saveMediaListState } from "./listState";
import StarRating from "./StarRating.vue";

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
// "Want to" is ranked: it opens in priority order, and the priority sort exists only there.
watch(status, (next, prev) => {
    if (next === "planned" && sort.value === "updated") sort.value = "priority";
    else if (prev === "planned" && sort.value === "priority") sort.value = "updated";
});
// Debounced copy of the search box drives the query key; filters change the key, cached lists show instantly.
const debouncedSearch = ref(initial.search);
const params = computed<MediaListParams>(() => ({
    status: status.value || undefined,
    type: type.value || undefined,
    q: debouncedSearch.value.trim() || undefined,
    favorite: favoritesOnly.value || undefined,
    sort: sort.value,
}));
const listQuery = useMediaList(params);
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

// --- ranking ("Want to" in priority order) ------------------------------------------------------
const ranking = computed(() => status.value === "planned" && sort.value === "priority");
const isDesktop = useIsDesktop();
const reorder = useReorderPlannedMedia();

// Feedback for a move, on the card itself: the cards slide to their new places (TransitionGroup),
// the page follows the moved card if it lands off screen, it's outlined while saving, and its rank
// badge shows a check once the server has it. A failed save snaps back with the usual error toast.
const moved = ref<{ id: number; phase: "saving" | "saved" } | null>(null);
const announcement = ref("");
let followId: number | null = null;
let movedTimer: ReturnType<typeof setTimeout> | undefined;
onBeforeUnmount(() => clearTimeout(movedTimer));

// Once the optimistic order is on screen, bring the moved card into view (no-op if it already is).
watch(
    items,
    () => {
        if (followId === null) return;
        const el = document.querySelector(`[data-media-id="${followId}"]`);
        followId = null;
        const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
        el?.scrollIntoView({ block: "nearest", behavior: reduce ? "auto" : "smooth" });
    },
    { flush: "post" },
);

function move(from: number, to: number) {
    const list = items.value;
    if (from === to || from < 0 || to < 0 || from >= list.length || to >= list.length) return;
    const next = [...list];
    const [item] = next.splice(from, 1);
    if (!item) return;
    next.splice(to, 0, item);

    clearTimeout(movedTimer);
    moved.value = { id: item.ID, phase: "saving" };
    followId = item.ID;
    announcement.value = `${item.title} moved to number ${to + 1}`;
    reorder.mutate(
        { params: params.value, ids: next.map((it) => it.ID) },
        {
            // Per-call callbacks fire for the latest call only: the latest move is the one shown.
            onSuccess: () => {
                moved.value = { id: item.ID, phase: "saved" };
                movedTimer = setTimeout(() => (moved.value = null), 1500);
            },
            onError: () => (moved.value = null),
        },
    );
}

function rankMenu(index: number): MenuItem[] {
    const last = items.value.length - 1;
    return [
        { key: "top", label: "Move to top", icon: ArrowUpToLine, disabled: index === 0 },
        { key: "up", label: "Move up", icon: ArrowUp, disabled: index === 0 },
        { key: "down", label: "Move down", icon: ArrowDown, disabled: index === last },
        { key: "bottom", label: "Move to bottom", icon: ArrowDownToLine, disabled: index === last },
    ];
}
function onRankMenu(key: string, index: number) {
    const to = { top: 0, up: index - 1, down: index + 1, bottom: items.value.length - 1 }[key];
    if (to !== undefined) move(index, to);
}

// Drag to reorder (desktop; the card menu covers keyboard and touch).
const dragFrom = ref<number | null>(null);
const dragOver = ref<number | null>(null);
function onDragStart(e: DragEvent, index: number) {
    dragFrom.value = index;
    if (e.dataTransfer) {
        e.dataTransfer.effectAllowed = "move";
        e.dataTransfer.setData("text/plain", String(index));
    }
}
function onDragOver(e: DragEvent, index: number) {
    if (dragFrom.value === null) return;
    e.preventDefault();
    dragOver.value = index;
}
function onDragEnd() {
    dragFrom.value = null;
    dragOver.value = null;
}
function onDrop(index: number) {
    const from = dragFrom.value;
    onDragEnd();
    if (from !== null) move(from, index);
}

function progressLabel(item: MediaItem) {
    if (item.progress == null) return "";
    return item.length ? `${item.progress}/${item.length}` : `${item.progress}`;
}

</script>

<template>
    <div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
        <PageHeader title="Media">
            <template #meta>
                <template v-if="stats">
                    {{ stats.completed_this_year }} finished this year<template v-if="stats.average_rating != null">
                        · avg ★ {{ stats.average_rating.toFixed(1) }}</template>
                </template>
                <template v-else>Things you've watched, read and played</template>
            </template>
            <template #actions>
                <Button
                    variant="primary"
                    :to="{ name: 'media-new', query: status === 'planned' ? { status: 'planned' } : undefined }"
                    >Add</Button
                >
            </template>
        </PageHeader>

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
        <TransitionGroup
            v-else-if="items.length"
            tag="section"
            :move-class="ranking ? 'transition-transform duration-250 ease-out' : ''"
            class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5"
            :class="isRefreshing ? 'opacity-60' : ''"
        >
            <div
                v-for="(item, index) in items"
                :key="item.ID"
                :data-media-id="item.ID"
                class="relative flex flex-col rounded-card outline-offset-4 transition-[outline-color] duration-250"
                :class="[
                    dragFrom === index ? 'opacity-60' : '',
                    (dragOver === index && dragFrom !== index) || moved?.id === item.ID ? 'outline-2 outline-accent' : 'outline-0 outline-transparent',
                ]"
                :draggable="ranking && isDesktop ? 'true' : undefined"
                @dragstart="ranking && onDragStart($event, index)"
                @dragover="onDragOver($event, index)"
                @drop.prevent="onDrop(index)"
                @dragend="onDragEnd"
            >
                <router-link
                    :to="{ name: 'media-detail', params: { id: item.ID } }"
                    :draggable="ranking && isDesktop ? 'false' : undefined"
                    class="group flex flex-col gap-2 no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                >
                    <div class="relative aspect-[2/3] overflow-hidden rounded-card border border-line bg-surface-2">
                        <CoverImage :src="item.cover_url" :alt="item.title" class="transition group-hover:scale-[1.02]">
                            <template #fallback>
                                <span class="flex h-full items-center justify-center p-3 text-center text-sm text-fg-muted">{{ item.title }}</span>
                            </template>
                        </CoverImage>
                        <Badge class="absolute top-1.5 left-1.5 uppercase">{{ MEDIA_TYPE_LABELS[item.type] }}</Badge>
                        <span v-if="item.favorite" class="absolute top-1.5 right-1.5 text-danger">
                            <Heart aria-hidden="true" class="size-4 fill-current" />
                            <span class="sr-only">Favourite</span>
                        </span>
                        <Badge
                            v-if="ranking"
                            :tone="moved?.id === item.ID && moved.phase === 'saved' ? 'success' : 'accent'"
                            size="md"
                            class="absolute bottom-1.5 left-1.5 tabular-nums"
                        >
                            <Check v-if="moved?.id === item.ID && moved.phase === 'saved'" aria-hidden="true" class="size-3.5" />
                            <span class="sr-only">Rank </span>#{{ index + 1 }}
                        </Badge>
                        <Badge v-else-if="status === '' && item.status !== 'completed'" class="absolute bottom-1.5 left-1.5">
                            {{ MEDIA_STATUS_LABELS[item.status] }}<template v-if="progressLabel(item)"> · {{ progressLabel(item) }}</template>
                        </Badge>
                    </div>
                    <div class="min-w-0">
                        <p class="m-0 truncate text-sm font-medium text-fg">{{ item.title }}</p>
                        <p class="m-0 truncate text-xs text-fg-muted">
                            {{ [item.creator, item.release_year].filter(Boolean).join(" · ") || " " }}
                        </p>
                        <StarRating v-if="item.rating != null" :model-value="item.rating" readonly size="sm" />
                    </div>
                </router-link>
                <!-- Over the cover's bottom-right corner: a sibling of the link (no buttons inside a link). -->
                <div v-if="ranking" class="pointer-events-none absolute inset-x-0 top-0 flex aspect-[2/3] items-end justify-end p-1.5">
                    <div class="pointer-events-auto flex items-center rounded-control border border-line bg-surface shadow-sm">
                        <span
                            v-if="isDesktop"
                            title="Drag to reorder"
                            class="flex size-control-sm cursor-grab items-center justify-center text-fg-muted"
                        >
                            <GripVertical aria-hidden="true" class="size-4" />
                        </span>
                        <Menu :items="rankMenu(index)" align="end" @select="onRankMenu($event, index)">
                            <IconButton :label="`Reorder ${item.title}`" size="sm" variant="secondary"><Ellipsis /></IconButton>
                        </Menu>
                    </div>
                </div>
            </div>
        </TransitionGroup>
    </div>
</template>
