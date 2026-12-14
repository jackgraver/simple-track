<script setup lang="ts">
import type { Food } from "~/api/diet/types";
import { formatInt } from "~/pages/diet/home/domain/dietDay";
import MacroValues from "~/pages/diet/logmeal/components/MacroValues.vue";
import SavedMealPeek from "~/pages/diet/logmeal/components/SavedMealPeek.vue";
import type { Macros } from "~/pages/diet/home/domain/dietDay";

defineProps<{ meal: { name: string; items?: { amount: number; food?: Food }[] }; macros: Macros }>();
</script>

<template>
    <div class="flex w-72 max-w-full flex-col gap-3">
        <div class="flex flex-col gap-1">
            <h3 class="m-0 text-sm font-semibold text-fg">{{ meal.name }}</h3>
            <span class="flex flex-wrap items-baseline gap-x-3 text-sm tabular-nums">
                <span><span class="font-medium text-fg">{{ formatInt(macros.calories) }}</span> <span class="text-fg-muted">kcal</span></span>
                <MacroValues :macros="macros" />
            </span>
        </div>
        <div class="max-h-64 overflow-y-auto border-t border-line pt-3">
            <SavedMealPeek :item="meal" />
        </div>
        <div v-if="$slots.default" class="flex flex-wrap gap-2 border-t border-line pt-3">
            <slot />
        </div>
    </div>
</template>
