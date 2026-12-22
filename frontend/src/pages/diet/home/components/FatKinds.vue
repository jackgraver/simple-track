<script setup lang="ts">
import { type FatTotals, formatFatGrams } from "~/utils/fatBreakdown";

defineProps<{ totals: FatTotals }>();
</script>

<template>
    <div v-if="totals.kinds.length" class="flex flex-col gap-0.5 text-xs text-fg-muted">
        <dl class="m-0 flex flex-col gap-0.5" aria-label="Fat eaten by kind">
            <div v-for="k in totals.kinds" :key="k.key" class="flex justify-between gap-2">
                <dt>{{ k.label }}</dt>
                <dd class="m-0 whitespace-nowrap tabular-nums">
                    <template v-if="k.partial"><span aria-hidden="true">≥ </span><span class="sr-only">at least </span></template>{{ formatFatGrams(k.grams) }} g
                </dd>
            </div>
        </dl>
        <p v-if="totals.foodsMissingData" class="m-0">
            {{ totals.foodsMissingData }} {{ totals.foodsMissingData === 1 ? "food" : "foods" }} missing data
        </p>
    </div>
</template>
