<script setup lang="ts">
import { computed } from "vue";
import type { RouteLocationRaw } from "vue-router";
import { Heart } from "lucide-vue-next";
import type { MediaItem } from "~/api/media/types";
import { Badge, CoverCard, CoverImage, ProgressBar } from "~/shared/ui";
import { progressInfo } from "./domain/dashboard";
import { MEDIA_TYPE_ICONS } from "./mediaTypeIcons";

const props = defineProps<{
    item: MediaItem;
    /** Where the card goes; the item's page by default. */
    to?: RouteLocationRaw;
    rank?: number;
    /** Replaces the creator · year line. */
    subtitle?: string;
    showProgress?: boolean;
    selected?: boolean;
    lifted?: boolean;
    /** Show the actions slot only on hover or focus (a pointer is there to drag anyway). */
    actionsOnHover?: boolean;
}>();

const byline = computed(() => props.subtitle ?? [props.item.creator, props.item.release_year].filter(Boolean).join(" · "));
const progress = computed(() => (props.showProgress ? progressInfo(props.item) : null));
</script>

<template>
    <CoverCard
        :data-media-id="item.ID"
        :title="item.title"
        :subtitle="byline"
        :to="to ?? { name: 'media-detail', params: { id: item.ID } }"
        :selected
        :lifted
        :actions-on-hover
        actions-at="bottom"
    >
        <template #cover>
            <CoverImage :src="item.cover_url" :alt="item.title">
                <template #fallback>
                    <span class="flex h-full items-center justify-center text-fg-subtle">
                        <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-10" stroke-width="1.5" />
                    </span>
                </template>
            </CoverImage>
        </template>
        <template #badges>
            <span v-if="item.favorite" class="absolute top-1.5 right-1.5 text-danger">
                <Heart aria-hidden="true" class="size-4 fill-current" />
                <span class="sr-only">Favourite</span>
            </span>
            <Badge v-if="rank" tone="accent" size="md" class="absolute bottom-1.5 left-1.5 tabular-nums">
                <span class="sr-only">Rank </span>#{{ rank }}
            </Badge>
        </template>
        <template #details>
            <ProgressBar v-if="progress?.percent != null" :value="progress.percent" :max="100" :label="`${item.title} progress`" class="mt-1.5" />
        </template>
        <template v-if="$slots.footer" #footer><slot name="footer" /></template>
        <template v-if="$slots.actions" #actions><slot name="actions" /></template>
    </CoverCard>
</template>
