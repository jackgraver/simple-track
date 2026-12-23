<script setup lang="ts">
import { Star } from "lucide-vue-next";
import type { CoverFit, Restaurant } from "~/api/restaurants/types";
import RestaurantCover from "./RestaurantCover.vue";
import { placeLine, ratingNumber } from "./domain/rating";

// How a restaurant looks in the list, shared by its card and the preview while adding one.
defineProps<{
    restaurant: Pick<Restaurant, "name" | "cuisine" | "location">;
    cover?: { src: string; fit: CoverFit; background: string };
    /** Shown instead of the rating. */
    rank?: number;
    rating?: number | null;
    lifted?: boolean;
}>();
</script>

<template>
    <div class="flex flex-col gap-2">
        <div class="relative aspect-square overflow-hidden rounded-card border border-line bg-surface-2" :class="{ 'shadow-overlay': lifted }">
            <RestaurantCover :src="cover?.src" :fit="cover?.fit" :background="cover?.background" :cuisine="restaurant.cuisine" class="transition group-hover:scale-[1.02]" />
            <!-- Solid, not tinted, to stay readable on any picture. -->
            <span
                class="absolute bottom-1.5 left-1.5 flex items-center gap-1 rounded-control bg-surface px-2 py-1 text-sm font-semibold text-fg tabular-nums shadow-sm"
            >
                <template v-if="rank"><span class="sr-only">Rank </span>#{{ rank }}</template>
                <template v-else>
                    <Star aria-hidden="true" class="size-3.5 fill-current text-warn" />
                    <template v-if="rating != null"><span class="sr-only">Rated </span>{{ ratingNumber(rating) }}</template>
                    <template v-else><span class="sr-only">Not rated</span><span aria-hidden="true">–</span></template>
                </template>
            </span>
        </div>
        <div class="min-w-0">
            <p class="m-0 truncate text-sm font-medium text-fg">{{ restaurant.name }}</p>
            <p class="m-0 truncate text-xs text-fg-muted">{{ placeLine(restaurant) || "\u00a0" }}</p>
        </div>
    </div>
</template>
