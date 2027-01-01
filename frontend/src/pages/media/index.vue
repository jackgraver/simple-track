<script setup lang="ts">
import { useShareAccess } from "~/composables/sharing/owners";
import ModuleOwnerSwitcher from "~/shared/sharing/ModuleOwnerSwitcher.vue";
import { computed, ref, TransitionGroup, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Ellipsis, GripVertical } from "lucide-vue-next";
import type { MediaType } from "~/api/media/types";
import { useMediaList, useMediaStats } from "~/api/media/queries";
import { useDebouncedSearchText } from "~/composables/useServerSearch";
import {
    Button,
    EmptyState,
    ErrorState,
    IconButton,
    Menu,
    Page,
    Section,
    Skeleton,
    Sortable,
    SortableItem,
    useDelayedFlag,
} from "~/shared/ui";
import DetailPanel from "./DetailPanel.vue";
import FavouritesCard from "./FavouritesCard.vue";
import LibraryBar from "./LibraryBar.vue";
import AddMediaOverlay from "./add/AddMediaOverlay.vue";
import PlaceOverlay from "./place/PlaceOverlay.vue";
import { addQuery } from "./add/addQuery";
import BrowseBar from "./BrowseBar.vue";
import LibraryGrid from "./LibraryGrid.vue";
import MediaCard from "./MediaCard.vue";
import SearchBox from "./SearchBox.vue";
import NowCard from "./NowCard.vue";
import YearCard from "./YearCard.vue";
import { nextInType, PLANNED_QUEUE, shortDate, upNextChips, upNextQueue } from "./domain/dashboard";
import { MEDIA_TYPE_LABELS, MEDIA_TYPE_PLURALS } from "./labels";
import { type BrowseState, browseCount, browseQuery, libraryParams, loadUpNextType, readBrowse, saveUpNextType, sortForView } from "./listState";
import { useMediaActions } from "./useMediaActions";
import { useMediaSelection } from "./useMediaSelection";
import { useRankedReorder } from "./useRankedReorder";

const SHELF = 8;
const POSTER_GRID = "grid grid-cols-3 gap-4 sm:grid-cols-4 lg:grid-cols-[repeat(auto-fill,minmax(9.5rem,1fr))] lg:gap-5";
const now = new Date();
const route = useRoute();
const router = useRouter();

// Browse mode swaps the dashboard for the whole list, filtered: a Library view (`?view=`), a search
// (`?q=`), or both. The URL holds it all, so back, refresh and an item page and back keep it.
const browse = computed(() => readBrowse(route.query));
const queryQ = () => (typeof route.query.q === "string" ? route.query.q : "");
const search = ref(queryQ());
const searchQ = useDebouncedSearchText(search);
watch(searchQ, (q) => {
    if (q === queryQ()) return;
    const { q: _q, ...rest } = route.query;
    void router.replace({ query: q ? { ...rest, q } : rest });
});
watch(queryQ, (q) => {
    if (q !== searchQ.value) search.value = q;
});
const browseView = computed(() => browse.value.view ?? "all");
const listParams = computed(() => libraryParams({ view: browseView.value, type: browse.value.type, sort: browse.value.sort }, searchQ.value));
const listQuery = useMediaList(listParams, () => browse.value.view !== null || searchQ.value !== "");
// A search alone keeps the dashboard up until its first matches arrive, so typing doesn't blank the page.
const browsing = computed(
    () =>
        browse.value.view !== null ||
        (search.value.trim() !== "" && searchQ.value !== "" && (listQuery.data.value !== undefined || listQuery.isError.value)),
);

function changeBrowse(next: Partial<BrowseState>) {
    const view = next.view ?? browseView.value;
    const state = { ...browse.value, ...next, view, sort: next.sort ?? sortForView(view, browse.value.sort) };
    const { view: _v, type: _t, sort: _s, ...rest } = route.query;
    void router.replace({ query: { ...rest, ...browseQuery(state) } });
}
function exitBrowse() {
    search.value = "";
    const { view: _v, type: _t, sort: _s, q: _q, ...rest } = route.query;
    void router.replace({ query: rest });
}
const addSearched = computed(() => ({ query: { ...route.query, ...addQuery("planned", undefined, search.value) } }));
const addTo = computed(() =>
    search.value.trim() ? addSearched.value : { query: { ...route.query, ...addQuery(browseView.value === "planned" ? "planned" : undefined) } },
);
const links = computed(() => [{ name: "Ranking", to: { name: "media-rank", query: browse.value.type ? { type: browse.value.type } : {} } }]);
const { selectedId, linkTo, close, isDesktop } = useMediaSelection();
const actions = useMediaActions();

const statsQuery = useMediaStats();
const stats = computed(() => statsQuery.data.value ?? null);
const nowQuery = useMediaList({ status: "in_progress", sort: "updated" });
const plannedQuery = useMediaList(PLANNED_QUEUE);
const doneQuery = useMediaList({ status: "completed", sort: "finished" });

const inProgress = computed(() => nowQuery.data.value ?? []);
const planned = computed(() => plannedQuery.data.value ?? []);
const finished = computed(() => (doneQuery.data.value ?? []).slice(0, SHELF));

const upNextType = ref<MediaType | "">(loadUpNextType());
watch(upNextType, (t) => saveUpNextType(t));
const chips = computed(() => (stats.value ? upNextChips(stats.value.planned_by_type) : []));
// A remembered type with nothing left planned falls back to All.
const activeType = computed<MediaType | "">(() =>
    upNextType.value && chips.value.length && !chips.value.some((c) => c.value === upNextType.value) ? "" : upNextType.value,
);
const queue = computed(() => upNextQueue(planned.value, activeType.value));
const shelf = computed(() => queue.value.slice(0, SHELF));
const { movingId, announcement, rankMenu, onRankMenu, onDragReorder } = useRankedReorder(shelf, ref(PLANNED_QUEUE));

function showNext(type: MediaType) {
    upNextType.value = type;
    document.getElementById("media-up-next")?.scrollIntoView({ block: "nearest", behavior: "smooth" });
}

const isEmpty = computed(() => stats.value?.total === 0);
const firstLoad = computed(() => statsQuery.isPending.value || nowQuery.isPending.value || plannedQuery.isPending.value);
const access = useShareAccess();
const canWrite = computed(() => access.can("media"));
const showSkeleton = useDelayedFlag(firstLoad);
const meta = computed(() => {
    if (browsing.value) {
        const n = listQuery.data.value?.length;
        return n === undefined ? "" : browseCount(n, browseView.value, searchQ.value !== "");
    }
    const s = stats.value;
    if (!s) return "Things you've watched, read and played";
    return `${s.completed_this_year} finished in ${now.getFullYear()}`;
});
const upNextHint = computed(() =>
    activeType.value
        ? `Order within ${MEDIA_TYPE_PLURALS[activeType.value]}. Moving one keeps its place among the other types.`
        : "Your whole queue in priority order. Pick a type to see just its next few.",
);
</script>

<template>
    <Page title="Media" :links class="pb-above-tabbar lg:flex-1 lg:pb-8">
        <template #meta><span aria-live="polite">{{ meta }}</span></template>
        <template #actions>
            <ModuleOwnerSwitcher />
            <SearchBox v-if="isDesktop" v-model="search" />
            <Button v-if="canWrite" variant="primary" :to="{ name: 'media', query: addQuery() }">Add</Button>
        </template>

        <SearchBox v-if="!isDesktop" v-model="search" />

        <ErrorState v-if="statsQuery.isError.value && !stats" title="Couldn't load media" :error="statsQuery.error.value" @retry="statsQuery.refetch()" />
        <template v-else-if="firstLoad">
            <div v-if="showSkeleton" class="flex flex-col gap-6">
                <Skeleton shape="block" height="8rem" />
                <div class="grid grid-cols-3 gap-4 lg:grid-cols-8">
                    <Skeleton v-for="n in 8" :key="n" shape="block" height="9rem" />
                </div>
            </div>
        </template>
        <EmptyState v-else-if="isEmpty" title="Nothing here yet" description="Add something you've watched, read or played, or something you want to.">
            <template v-if="canWrite" #action><Button variant="primary" :to="{ name: 'media', query: addQuery() }">Add something</Button></template>
        </EmptyState>
        <div v-else class="flex flex-col gap-6 lg:grid lg:flex-1 lg:grid-cols-[minmax(0,1fr)_22.5rem] lg:items-start lg:gap-8">
            <div class="flex min-w-0 flex-col gap-4 lg:self-stretch">
                <BrowseBar
                    :view="browsing ? browseView : null"
                    :type="browse.type"
                    :sort="browse.sort"
                    :stats
                    @change="changeBrowse"
                    @overview="exitBrowse"
                />
                <LibraryGrid
                    v-if="browsing"
                    :view="browseView"
                    :type="browse.type"
                    :sort="browse.sort"
                    :term="searchQ ? search.trim() : ''"
                    :query="listQuery"
                    :params="listParams"
                    :link-to
                    :selected-id="selectedId"
                    :is-desktop="isDesktop"
                    :add-to="addTo"
                    :can-write
                    :grid-class="POSTER_GRID"
                    @change="changeBrowse"
                />
                <div v-else class="flex flex-col gap-8">
                    <Section title="Now">
                        <template #actions><span class="text-sm text-fg-muted">{{ inProgress.length }} in progress</span></template>
                        <ErrorState v-if="nowQuery.isError.value && !nowQuery.data.value" compact title="Couldn't load what you're on" @retry="nowQuery.refetch()" />
                        <p v-else-if="!inProgress.length" class="m-0 text-sm text-fg-muted">Nothing in progress.{{ canWrite ? " Start something from Up next." : "" }}</p>
                        <div v-else :class="POSTER_GRID">
                            <NowCard
                                v-for="item in inProgress"
                                :key="item.ID"
                                :item
                                :to="linkTo(item)"
                                :selected="selectedId === item.ID"
                                :next="nextInType(planned, item.type)"
                                :can-write
                                @step="actions.setProgress(item, $event)"
                                @finish="actions.finish(item)"
                                @show-next="showNext"
                            />
                        </div>
                    </Section>

                    <section id="media-up-next" aria-labelledby="media-up-next-title" class="flex scroll-mt-4 flex-col gap-3">
                        <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
                            <h2 id="media-up-next-title" class="m-0 text-base font-semibold text-fg">Up next</h2>
                            <div role="group" aria-label="Type" class="-mx-4 flex gap-1 overflow-x-auto px-4 max-lg:order-last max-lg:w-full lg:mx-0 lg:min-w-0 lg:flex-1 lg:px-0">
                                <Button
                                    v-for="chip in chips"
                                    :key="chip.value"
                                    size="sm"
                                    :variant="activeType === chip.value ? 'secondary' : 'ghost'"
                                    :aria-pressed="activeType === chip.value"
                                    @click="upNextType = chip.value"
                                >
                                    {{ chip.label }} <span class="text-xs text-fg-subtle tabular-nums">{{ chip.count }}</span>
                                </Button>
                            </div>
                            <router-link :to="{ name: 'media', query: { view: 'planned' } }" class="ml-auto shrink-0 text-sm">All {{ queue.length }}</router-link>
                        </div>
                        <p class="sr-only" aria-live="polite">{{ announcement }}</p>
                        <ErrorState v-if="plannedQuery.isError.value && !plannedQuery.data.value" compact title="Couldn't load your queue" @retry="plannedQuery.refetch()" />
                        <p v-else-if="!shelf.length" class="m-0 text-sm text-fg-muted">Nothing planned.{{ canWrite ? " Find something above and add it to Want to." : "" }}</p>
                        <Sortable v-else @reorder="onDragReorder">
                            <TransitionGroup
                                :key="activeType"
                                tag="div"
                                :move-class="movingId !== null ? 'transition-transform duration-250 ease-out' : ''"
                                :class="POSTER_GRID"
                            >
                                <SortableItem v-for="(item, index) in shelf" v-slot="{ dragging }" :id="item.ID" :key="item.ID" :index :disabled="!canWrite" variant="plain">
                                    <MediaCard
                                        :item
                                        :to="linkTo(item)"
                                        :rank="index + 1"
                                        :subtitle="activeType ? item.creator || ' ' : MEDIA_TYPE_LABELS[item.type]"
                                        :selected="selectedId === item.ID"
                                        :lifted="dragging"
                                        actions-on-hover
                                        class="outline-offset-4 transition-[outline-color] duration-250"
                                        :class="movingId === item.ID ? 'outline-2 outline-accent' : 'outline-0 outline-transparent'"
                                    >
                                        <template v-if="isDesktop && canWrite" #actions>
                                            <div class="flex items-center rounded-control border border-line bg-surface shadow-sm">
                                                <span title="Drag to reorder" class="flex size-control-sm cursor-grab items-center justify-center text-fg-muted">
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
                        <p v-if="shelf.length > 1 && canWrite" class="m-0 text-xs text-fg-subtle">{{ upNextHint }}</p>
                    </section>

                    <Section title="Recently finished">
                        <template #actions>
                            <router-link :to="{ name: 'media', query: { view: 'completed' } }" class="text-sm">
                                All {{ stats?.by_status.completed ?? 0 }}
                            </router-link>
                        </template>
                        <ErrorState v-if="doneQuery.isError.value && !doneQuery.data.value" compact title="Couldn't load what you finished" @retry="doneQuery.refetch()" />
                        <p v-else-if="!finished.length" class="m-0 text-sm text-fg-muted">Nothing finished yet.</p>
                        <div v-else :class="POSTER_GRID">
                            <MediaCard
                                v-for="item in finished"
                                :key="item.ID"
                                :item
                                :to="linkTo(item)"
                                :subtitle="shortDate(item.finished_at, now) || ' '"
                                :selected="selectedId === item.ID"
                            />
                        </div>
                    </Section>
                </div>

                <LibraryBar v-if="stats && !browsing" :stats class="sticky bottom-above-tabbar z-10 lg:bottom-4 lg:mt-auto" />
            </div>

            <aside class="flex min-w-0 flex-col gap-4" aria-label="Details">
                <DetailPanel v-if="selectedId !== null" :id="selectedId" :key="selectedId" :planned :can-write @close="close" />
                <template v-else>
                    <FavouritesCard :link-to="linkTo" :by-type="stats?.by_type ?? {}" />
                    <YearCard v-if="stats" :stats />
                </template>
            </aside>
        </div>
        <template v-if="canWrite">
            <AddMediaOverlay />
            <PlaceOverlay ranking-link />
        </template>
    </Page>
</template>
