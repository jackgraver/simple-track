<script setup lang="ts">
import type { SavedMeal } from "~/types/diet";
import { formatNum } from "../logmealItemFormat";
import { formatKcal } from "../domain/mealCard";

defineProps<{ item: SavedMeal }>();
</script>

<template>
    <ul class="m-0 flex list-none flex-col gap-1 p-0 text-sm">
        <li
            v-for="(it, i) in item.items ?? []"
            :key="i"
            class="flex items-baseline justify-between gap-3"
        >
            <span class="min-w-0 truncate text-fg">{{ it.food?.name ?? "Unknown food" }}</span>
            <span class="shrink-0 text-fg-muted tabular-nums">
                {{ formatNum((it.food?.serving_amount || 1) * it.amount) }} {{ it.food?.serving_type }}
                · {{ formatKcal(it.amount * (it.food?.calories ?? 0)) }} kcal
            </span>
        </li>
        <li v-if="!(item.items ?? []).length" class="text-fg-muted">No items</li>
    </ul>
</template>
