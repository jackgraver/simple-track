<script setup lang="ts">
import { coverUrl } from "~/api/restaurants/cover";
import type { Restaurant } from "~/api/restaurants/types";
import RestaurantCardFace from "./RestaurantCardFace.vue";

defineProps<{ restaurant: Restaurant; rank?: number; lifted?: boolean }>();
</script>

<template>
    <div class="relative">
        <router-link
            :to="{ name: 'diet-restaurant', params: { id: restaurant.ID } }"
            draggable="false"
            class="group block rounded-card no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
            <RestaurantCardFace :restaurant :cover="restaurant.cover ? { ...restaurant.cover, src: coverUrl(restaurant.ID, restaurant.cover) } : undefined" :rank :rating="restaurant.rating" :lifted />
        </router-link>
        <!-- A sibling of the link: no buttons inside a link. -->
        <div v-if="$slots.actions" class="absolute top-1.5 right-1.5 rounded-control border border-line bg-surface shadow-sm"><slot name="actions" /></div>
    </div>
</template>
