<script setup lang="ts">
import { computed, ref } from "vue";
import type { RouteLocationRaw } from "vue-router";
import { MEDIA_TYPES, type MediaItem, type MediaType } from "~/api/media/types";
import { useMediaList } from "~/api/media/queries";
import { Card, CoverImage, ErrorState, Select, SkeletonList, useDelayedFlag } from "~/shared/ui";
import { MEDIA_TYPE_PLURALS } from "./labels";
import StarRating from "./StarRating.vue";

const props = defineProps<{ linkTo: (item: MediaItem) => RouteLocationRaw; byType: Partial<Record<MediaType, number>> }>();

const SHOWN = 8;
const type = ref<MediaType | "">("");
const typeOptions = computed(() => [
    { label: "All types", value: "" as const },
    ...MEDIA_TYPES.filter((t) => (props.byType[t] ?? 0) > 0).map((t) => ({ label: MEDIA_TYPE_PLURALS[t], value: t })),
]);
const query = useMediaList(() => ({ favorite: true, type: type.value || undefined, sort: "rating" }));
const items = computed(() => (query.data.value ?? []).slice(0, SHOWN));
const showSkeleton = useDelayedFlag(() => query.isPending.value);
</script>

<template>
    <Card as="section" aria-labelledby="media-favourites" class="flex flex-col gap-3">
        <div class="flex items-center justify-between gap-2">
            <h2 id="media-favourites" class="m-0 text-base font-semibold text-fg">Favourites</h2>
            <div class="w-36"><Select v-model="type" :options="typeOptions" aria-label="Favourites type" /></div>
        </div>
        <ErrorState v-if="query.isError.value && !query.data.value" compact title="Couldn't load favourites" @retry="query.refetch()" />
        <template v-else-if="query.isPending.value"><SkeletonList v-if="showSkeleton" :rows="4" /></template>
        <p v-else-if="!items.length" class="m-0 text-sm text-fg-muted">No favourites yet. Mark one with the heart on its page.</p>
        <ol v-else class="m-0 flex list-none flex-col p-0">
            <li v-for="(item, i) in items" :key="item.ID">
                <router-link :to="linkTo(item)" class="flex items-center gap-3 rounded-control py-1.5 text-fg no-underline hover:bg-surface-2">
                    <span class="w-5 text-right text-sm text-fg-subtle tabular-nums">{{ i + 1 }}</span>
                    <span class="block h-9 w-6 shrink-0 overflow-hidden rounded-sm bg-surface-3"><CoverImage :src="item.cover_url" /></span>
                    <span class="min-w-0 flex-1 truncate text-sm">{{ item.title }}</span>
                    <StarRating v-if="item.rating != null" :model-value="item.rating" readonly size="sm" />
                </router-link>
            </li>
        </ol>
    </Card>
</template>
