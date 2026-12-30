<script setup lang="ts">
import { computed } from "vue";
import { Coffee, Fish, Hamburger, Pizza, Soup, Utensils } from "lucide-vue-next";
import type { CoverFit } from "~/api/restaurants/types";
import { CoverImage } from "~/shared/ui";

// Fills its box with a restaurant's picture, or a tinted cuisine icon when there's none.
const props = defineProps<{ src?: string; fit?: CoverFit; background?: string; cuisine?: string }>();

const TILES = [
    { match: /japan|sushi|seafood|fish/i, icon: Fish, tint: "bg-info-soft text-info" },
    { match: /ital|pizza/i, icon: Pizza, tint: "bg-danger-soft text-danger" },
    { match: /burger|americ|diner/i, icon: Hamburger, tint: "bg-warn-soft text-warn" },
    { match: /viet|thai|chin|korea|ramen|noodle|\bpho\b/i, icon: Soup, tint: "bg-success-soft text-success" },
    { match: /caf[eé]|coffee|baker|brunch/i, icon: Coffee, tint: "bg-warn-soft text-warn" },
];
const tile = computed(() => TILES.find((t) => t.match.test(props.cuisine ?? "")) ?? { icon: Utensils, tint: "bg-surface-2 text-fg-muted" });
</script>

<template>
    <span v-if="src && fit === 'contain'" class="flex h-full w-full items-center justify-center p-[10%]" :style="{ background }">
        <img :src="src" alt="" draggable="false" class="h-full w-full object-contain" />
    </span>
    <CoverImage v-else :src="src">
        <template #fallback>
            <span class="flex h-full w-full items-center justify-center" :class="tile.tint">
                <component :is="tile.icon" aria-hidden="true" class="size-1/3" stroke-width="1.5" />
            </span>
        </template>
    </CoverImage>
</template>
