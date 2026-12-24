<script setup lang="ts">
import { computed } from "vue";
import type { Restaurant } from "~/api/restaurants/types";
import { Button } from "~/shared/ui";
import StarRating from "./StarRating.vue";
import { halfStar, ratingNumber, ratingSource } from "./domain/rating";

// Shows the dishes' score, muted, until you tap your own.
const props = defineProps<{ restaurant: Restaurant }>();
const override = defineModel<number | null>({ required: true });

const own = computed(() => override.value != null);
const shown = computed(() => halfStar(props.restaurant.rating));

function pick(value: number | null) {
    // Tapping the current star clears: on a dish score that means "yes, exactly this".
    override.value = value ?? (own.value ? null : shown.value);
}
</script>

<template>
    <div class="flex flex-col gap-1">
        <div class="flex items-center gap-2">
            <StarRating :model-value="shown" size="md" label="Your rating" :class="{ 'opacity-60': !own && shown != null }" @update:model-value="pick" />
            <span v-if="restaurant.rating != null" class="text-2xl font-semibold text-fg tabular-nums">{{ ratingNumber(restaurant.rating) }}</span>
        </div>
        <div class="flex min-h-control-sm items-center gap-1 text-sm text-fg-muted">
            {{ ratingSource(restaurant) }}
            <Button v-if="own" variant="ghost" size="sm" @click="override = null">
                {{ restaurant.derived_rating == null ? "Clear" : `Use dishes (${ratingNumber(restaurant.derived_rating)})` }}
            </Button>
        </div>
    </div>
</template>
