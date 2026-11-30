<script setup lang="ts">
import type { SavedMeal } from "~/types/diet";
import SimpleMacros from "~/shared/SimpleMacros.vue";
import { itemLabel } from "../logmealItemFormat";
import { itemMacros } from "../domain/mealCard";

defineProps<{ item: SavedMeal }>();
</script>

<template>
    <ul class="m-0 flex list-none flex-col gap-2 p-0 text-sm">
        <li v-for="(it, i) in item.items ?? []" :key="i" class="flex min-w-0 flex-col">
            <span class="truncate font-medium text-fg">{{ itemLabel(it) }}</span>
            <SimpleMacros
                class="flex-wrap gap-x-3"
                v-bind="itemMacros(it)"
            />
        </li>
        <li v-if="!(item.items ?? []).length" class="text-fg-muted">No items</li>
    </ul>
</template>
