<script setup lang="ts">
import { Star } from "lucide-vue-next";
import { coverUrl } from "~/api/restaurants/cover";
import type { Restaurant } from "~/api/restaurants/types";
import RestaurantCover from "./RestaurantCover.vue";
import { placeLine, ratingNumber } from "./domain/rating";

defineProps<{ restaurant: Restaurant; rank?: number; lifted?: boolean }>();
</script>

<template>
    <div class="relative">
        <router-link
            :to="{ name: 'diet-restaurant', params: { id: restaurant.ID } }"
            draggable="false"
            class="group flex flex-col gap-2 rounded-card no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
            <div class="relative aspect-square overflow-hidden rounded-card border border-line bg-surface-2" :class="{ 'shadow-overlay': lifted }">
                <RestaurantCover
                    v-bind="restaurant.cover"
                    :src="restaurant.cover ? coverUrl(restaurant.ID, restaurant.cover) : undefined"
                    :cuisine="restaurant.cuisine"
                    class="transition group-hover:scale-[1.02]"
                />
                <!-- Solid, not tinted, to stay readable on any picture. -->
                <span
                    v-if="rank || restaurant.rating != null"
                    class="absolute bottom-1.5 left-1.5 flex items-center gap-1 rounded-control bg-surface px-2 py-1 text-sm font-semibold text-fg tabular-nums shadow-sm"
                >
                    <template v-if="rank"><span class="sr-only">Rank </span>#{{ rank }}</template>
                    <template v-else>
                        <Star aria-hidden="true" class="size-3.5 fill-current text-warn" />
                        <span class="sr-only">Rated </span>{{ ratingNumber(restaurant.rating) }}
                    </template>
                </span>
            </div>
            <div class="min-w-0">
                <p class="m-0 truncate text-sm font-medium text-fg">{{ restaurant.name }}</p>
                <p class="m-0 truncate text-xs text-fg-muted">{{ placeLine(restaurant) || " " }}</p>
            </div>
        </router-link>
        <!-- A sibling of the link: no buttons inside a link. -->
        <div v-if="$slots.actions" class="absolute top-1.5 right-1.5 rounded-control border border-line bg-surface shadow-sm"><slot name="actions" /></div>
    </div>
</template>
