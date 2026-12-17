<script setup lang="ts">
import { computed } from "vue";
import type { RouteLocationRaw } from "vue-router";
import { Plus } from "lucide-vue-next";
import type { MediaItem } from "~/api/media/types";
import { useMediaList } from "~/api/media/queries";
import { Button, EmptyState, ErrorState, Skeleton, useDelayedFlag } from "~/shared/ui";
import MediaCard from "./MediaCard.vue";
import { libraryParams } from "./listState";

const props = defineProps<{
    /** The settled search the list is fetched for. */
    q: string;
    /** What was typed, as shown back. */
    term: string;
    linkTo: (item: MediaItem) => RouteLocationRaw;
    selectedId: number | null;
    addTo: RouteLocationRaw;
    gridClass: string;
}>();

const query = useMediaList(() => libraryParams({ view: "all", type: "", sort: "updated" }, props.q));
const items = computed(() => query.data.value ?? []);
const showSkeleton = useDelayedFlag(() => query.isPending.value);
const count = computed(() => (items.value.length === 1 ? "1 match" : `${items.value.length} matches`));
</script>

<template>
    <section aria-label="Search results" class="flex flex-col gap-3">
        <ErrorState v-if="query.isError.value && !query.data.value" :error="query.error.value" title="Couldn't search your list" @retry="query.refetch()" />
        <div v-else-if="query.isPending.value" :class="gridClass">
            <template v-if="showSkeleton">
                <Skeleton v-for="n in 6" :key="n" shape="block" height="12rem" />
            </template>
        </div>
        <EmptyState v-else-if="!items.length" :title="`Nothing on your list matches “${term}”`" description="Look it up and add it instead.">
            <template #action>
                <Button variant="primary" :to="addTo">Add “{{ term }}”</Button>
            </template>
        </EmptyState>
        <template v-else>
            <p class="m-0 text-sm text-fg-muted" aria-live="polite">{{ count }} on your list</p>
            <div :class="[gridClass, query.isPlaceholderData.value ? 'opacity-60' : '']">
                <MediaCard
                    v-for="item in items"
                    :key="item.ID"
                    :item
                    :to="linkTo(item)"
                    :show-progress="item.status === 'in_progress'"
                    :selected="selectedId === item.ID"
                />
                <router-link
                    :to="addTo"
                    class="flex aspect-[2/3] flex-col items-center justify-center gap-2 rounded-card border border-dashed border-line px-3 text-center text-sm text-fg-muted no-underline hover:bg-surface-2 hover:text-fg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                >
                    <Plus aria-hidden="true" class="size-5" />
                    <span class="line-clamp-3">Add “{{ term }}”</span>
                </router-link>
            </div>
        </template>
    </section>
</template>
