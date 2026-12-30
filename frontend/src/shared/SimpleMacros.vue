<script setup lang="ts">
const props = withDefaults(
    defineProps<{
        calories: number;
        protein: number;
        carbs: number;
        fat: number;
        fiber: number;
        fontSize?: string;
        decimals?: "two" | "none";
        /** Macros to light up, e.g. the ones a search filters by. */
        highlight?: readonly string[];
    }>(),
    { decimals: "two" },
);

function round2(n: number) {
    return Math.round((n + Number.EPSILON) * 100) / 100;
}

function fmt(n: number) {
    return props.decimals === "none" ? Math.round(n) : round2(n);
}

const highlightClass = (macro: string) =>
    props.highlight?.includes(macro) ? "text-glow" : "";
</script>

<template>
    <div class="mt-1 flex gap-2.5 font-medium">
        <span class="text-sm text-macro-calories" :style="{ fontSize: props.fontSize }">{{ fmt(props.calories) }}C</span>
        <span class="text-sm text-macro-protein" :class="highlightClass('protein')" :style="{ fontSize: props.fontSize }">{{ fmt(props.protein) }}P</span>
        <span class="text-sm text-macro-carbs" :class="highlightClass('carbs')" :style="{ fontSize: props.fontSize }">{{ fmt(props.carbs) }}C</span>
        <slot name="fat" :text="`${fmt(props.fat)}F`">
            <span class="text-sm text-macro-fat" :class="highlightClass('fat')" :style="{ fontSize: props.fontSize }">{{ fmt(props.fat) }}F</span>
        </slot>
        <span class="text-sm text-macro-fiber" :class="highlightClass('fiber')" :style="{ fontSize: props.fontSize }">{{ fmt(props.fiber) }}Fi</span>
    </div>
</template>
