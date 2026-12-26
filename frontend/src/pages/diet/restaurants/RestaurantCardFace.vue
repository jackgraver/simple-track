<script setup lang="ts">
import { Star } from "lucide-vue-next";
import type { RouteLocationRaw } from "vue-router";
import type { CoverFit, Restaurant } from "~/api/restaurants/types";
import { CoverCard } from "~/shared/ui";
import RestaurantCover from "./RestaurantCover.vue";
import { placeLine, ratingNumber } from "./domain/rating";

// How a restaurant looks in the list, shared by its card and the preview while adding one.
defineProps<{
    restaurant: Pick<Restaurant, "name" | "cuisine" | "location">;
    to?: RouteLocationRaw;
    cover?: { src: string; fit: CoverFit; background: string };
    /** Shown instead of the rating. */
    rank?: number;
    rating?: number | null;
    lifted?: boolean;
}>();
</script>

<template>
    <CoverCard :title="restaurant.name" :subtitle="placeLine(restaurant)" :to aspect="square" :lifted>
        <template #cover>
            <RestaurantCover :src="cover?.src" :fit="cover?.fit" :background="cover?.background" :cuisine="restaurant.cuisine" />
        </template>
        <template #badges>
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
        </template>
        <template v-if="$slots.actions" #actions><slot name="actions" /></template>
    </CoverCard>
</template>
