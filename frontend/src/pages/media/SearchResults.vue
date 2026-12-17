<script setup lang="ts">
import { computed } from "vue";
import type { UseQueryReturnType } from "@tanstack/vue-query";
import type { RouteLocationRaw } from "vue-router";
import { Plus } from "lucide-vue-next";
import type { MediaItem } from "~/api/media/types";
import { Button, EmptyState, ErrorState } from "~/shared/ui";
import MediaCard from "./MediaCard.vue";

const props = defineProps<{
    query: UseQueryReturnType<MediaItem[], Error>;
    /** What was typed, as shown back. */
    term: string;
    linkTo: (item: MediaItem) => RouteLocationRaw;
    selectedId: number | null;
    addTo: RouteLocationRaw;
    gridClass: string;
}>();

const items = computed(() => props.query.data.value ?? []);
const count = computed(() => (items.value.length === 1 ? "1 match" : `${items.value.length} matches`));
</script>

<template>
    <section aria-label="Search results" class="flex flex-col gap-3">
        <ErrorState v-if="query.isError.value && !query.data.value" :error="query.error.value" title="Couldn't search your list" @retry="query.refetch()" />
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
