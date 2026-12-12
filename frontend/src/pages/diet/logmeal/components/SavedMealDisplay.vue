<script setup lang="ts">
import { computed } from "vue";
import type { SavedMeal } from "~/api/diet/types";
import SimpleMacros from "~/shared/SimpleMacros.vue";
import { itemsMacros } from "../domain/mealCard";

const props = defineProps<{ item: SavedMeal }>();

const totals = computed(() => itemsMacros(props.item.items ?? []));
const count = computed(() => props.item.items?.length ?? 0);
</script>

<template>
    <!-- Same row shape as FoodDisplay so the two pickers read alike. -->
    <div class="flex min-w-0 flex-col items-start gap-1 whitespace-normal text-fg">
        <h3 class="m-0 flex items-baseline gap-2 text-base font-semibold">
            {{ item.name }}
            <span class="text-sm font-normal text-fg-muted">{{ count }} {{ count === 1 ? "item" : "items" }}</span>
        </h3>
        <SimpleMacros
            class="flex-wrap gap-x-3"
            :calories="totals.calories"
            :protein="totals.protein"
            :fat="totals.fat"
            :carbs="totals.carbs"
            :fiber="totals.fiber"
        />
    </div>
</template>
