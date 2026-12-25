<script setup lang="ts">
import { coverUrl } from "~/api/restaurants/cover";
import type { Restaurant } from "~/api/restaurants/types";
import RestaurantCardFace from "./RestaurantCardFace.vue";

defineProps<{ restaurant: Restaurant; rank?: number; lifted?: boolean }>();
</script>

<template>
    <RestaurantCardFace
        :restaurant
        :to="{ name: 'diet-restaurant', params: { id: restaurant.ID } }"
        :cover="restaurant.cover ? { ...restaurant.cover, src: coverUrl(restaurant.ID, restaurant.cover) } : undefined"
        :rank
        :rating="restaurant.rating"
        :lifted
    >
        <template v-if="$slots.actions" #actions>
            <div class="rounded-control border border-line bg-surface shadow-sm"><slot name="actions" /></div>
        </template>
    </RestaurantCardFace>
</template>
