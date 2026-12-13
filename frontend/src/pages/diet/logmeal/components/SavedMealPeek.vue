<script setup lang="ts">
import type { Food } from "~/api/diet/types";
import MacroValues from "./MacroValues.vue";
import { itemLabel } from "../logmealItemFormat";
import { formatKcal, itemMacros } from "../domain/mealCard";

defineProps<{ item: { items?: { amount: number; food?: Food }[] } }>();
</script>

<template>
    <ul class="m-0 flex list-none flex-col gap-2 p-0 text-sm">
        <li v-for="(it, i) in item.items ?? []" :key="i" class="flex min-w-0 flex-col">
            <span class="truncate font-medium text-fg">{{ itemLabel(it) }}</span>
            <span class="flex flex-wrap items-baseline gap-x-3 gap-y-0.5 text-fg-muted tabular-nums">
                <span><span class="font-medium text-fg">{{ formatKcal(itemMacros(it).calories) }}</span> kcal</span>
                <MacroValues :macros="itemMacros(it)" />
            </span>
        </li>
        <li v-if="!(item.items ?? []).length" class="text-fg-muted">No items</li>
    </ul>
</template>
