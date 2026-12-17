<script setup lang="ts">
import { computed } from "vue";
import type { RouteLocationRaw } from "vue-router";
import { Heart } from "lucide-vue-next";
import type { MediaItem } from "~/api/media/types";
import { Badge, CoverImage, ProgressBar } from "~/shared/ui";
import { progressInfo } from "./domain/dashboard";
import { MEDIA_TYPE_ICONS } from "./mediaTypeIcons";
import StarRating from "./StarRating.vue";

const props = defineProps<{
    item: MediaItem;
    /** Where the card goes; the item's page by default. */
    to?: RouteLocationRaw;
    rank?: number;
    /** Replaces the creator · year line. */
    subtitle?: string;
    showProgress?: boolean;
    selected?: boolean;
    sortable?: boolean;
    lifted?: boolean;
    /** Show the actions slot only on hover or focus (a pointer is there to drag anyway). */
    actionsOnHover?: boolean;
}>();

const byline = computed(() => props.subtitle ?? ([props.item.creator, props.item.release_year].filter(Boolean).join(" · ") || " "));
const progress = computed(() => (props.showProgress ? progressInfo(props.item) : null));
</script>

<template>
    <div :data-media-id="item.ID" class="group/card relative flex flex-col rounded-card">
        <router-link
            :to="to ?? { name: 'media-detail', params: { id: item.ID } }"
            :draggable="sortable ? 'false' : undefined"
            :aria-current="selected ? 'true' : undefined"
            class="group flex flex-col gap-2 no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
            <div
                class="relative aspect-[2/3] overflow-hidden rounded-card border bg-surface-2"
                :class="[selected ? 'border-accent ring-2 ring-accent' : 'border-line', { 'shadow-overlay': lifted }]"
            >
                <CoverImage :src="item.cover_url" :alt="item.title" class="transition group-hover:scale-[1.02]">
                    <template #fallback>
                        <span class="flex h-full items-center justify-center text-fg-subtle">
                            <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-10" stroke-width="1.5" />
                        </span>
                    </template>
                </CoverImage>
                <span v-if="item.favorite" class="absolute top-1.5 right-1.5 text-danger">
                    <Heart aria-hidden="true" class="size-4 fill-current" />
                    <span class="sr-only">Favourite</span>
                </span>
                <Badge v-if="rank" tone="accent" size="md" class="absolute bottom-1.5 left-1.5 tabular-nums">
                    <span class="sr-only">Rank </span>#{{ rank }}
                </Badge>
            </div>
            <div class="min-w-0">
                <p class="m-0 truncate text-sm font-medium text-fg">{{ item.title }}</p>
                <p class="m-0 truncate text-xs text-fg-muted">{{ byline }}</p>
                <StarRating v-if="item.rating != null" :model-value="item.rating" readonly size="sm" />
                <ProgressBar
                    v-if="progress?.percent != null"
                    :value="progress.percent"
                    :max="100"
                    :label="`${item.title} progress`"
                    class="mt-1.5"
                />
            </div>
        </router-link>
        <div v-if="$slots.footer" class="mt-2"><slot name="footer" /></div>
        <!-- Siblings of the link, not inside it: no buttons inside a link. -->
        <div v-if="$slots.actions" class="pointer-events-none absolute inset-x-0 top-0 flex aspect-[2/3] items-end justify-end p-1.5">
            <div
                class="pointer-events-auto transition-opacity duration-150"
                :class="actionsOnHover ? 'opacity-0 group-hover/card:opacity-100 focus-within:opacity-100' : ''"
            >
                <slot name="actions" />
            </div>
        </div>
    </div>
</template>
