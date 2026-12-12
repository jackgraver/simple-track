<script setup lang="ts">
import { computed } from "vue";
import { Heart } from "lucide-vue-next";
import type { MediaItem } from "~/api/media/types";
import { MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS } from "./labels";
import { Badge, CoverImage } from "~/shared/ui";
import { MEDIA_TYPE_ICONS } from "./mediaTypeIcons";
import StarRating from "./StarRating.vue";

const props = defineProps<{
    item: MediaItem;
    rank?: number;
    showStatus?: boolean;
    sortable?: boolean;
    lifted?: boolean;
}>();

const progress = computed(() => {
    const { progress, length } = props.item;
    if (progress == null) return "";
    return length ? `${progress}/${length}` : `${progress}`;
});
const byline = computed(() => [props.item.creator, props.item.release_year].filter(Boolean).join(" · ") || " ");
</script>

<template>
    <div :data-media-id="item.ID" class="relative flex flex-col rounded-card">
        <router-link
            :to="{ name: 'media-detail', params: { id: item.ID } }"
            :draggable="sortable ? 'false' : undefined"
            class="group flex flex-col gap-2 no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
            <div class="relative aspect-[2/3] overflow-hidden rounded-card border border-line bg-surface-2" :class="{ 'shadow-overlay': lifted }">
                <CoverImage :src="item.cover_url" :alt="item.title" class="transition group-hover:scale-[1.02]">
                    <template #fallback>
                        <span class="flex h-full items-center justify-center text-fg-subtle">
                            <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-10" stroke-width="1.5" />
                        </span>
                    </template>
                </CoverImage>
                <Badge class="absolute top-1.5 left-1.5 uppercase">{{ MEDIA_TYPE_LABELS[item.type] }}</Badge>
                <span v-if="item.favorite" class="absolute top-1.5 right-1.5 text-danger">
                    <Heart aria-hidden="true" class="size-4 fill-current" />
                    <span class="sr-only">Favourite</span>
                </span>
                <Badge v-if="rank" tone="accent" size="md" class="absolute bottom-1.5 left-1.5 tabular-nums">
                    <span class="sr-only">Rank </span>#{{ rank }}
                </Badge>
                <Badge v-else-if="showStatus && item.status !== 'completed'" class="absolute bottom-1.5 left-1.5">
                    {{ MEDIA_STATUS_LABELS[item.status] }}<template v-if="progress"> · {{ progress }}</template>
                </Badge>
            </div>
            <div class="min-w-0">
                <p class="m-0 truncate text-sm font-medium text-fg">{{ item.title }}</p>
                <p class="m-0 truncate text-xs text-fg-muted">{{ byline }}</p>
                <StarRating v-if="item.rating != null" :model-value="item.rating" readonly size="sm" />
            </div>
        </router-link>
        <!-- A sibling of the link, not inside it: no buttons inside a link. -->
        <div v-if="$slots.actions" class="pointer-events-none absolute inset-x-0 top-0 flex aspect-[2/3] items-end justify-end p-1.5">
            <div class="pointer-events-auto"><slot name="actions" /></div>
        </div>
    </div>
</template>
