<script setup lang="ts">
import { computed } from "vue";
import { useMacroBarAnimation } from "../../components/macrobar/useMacroBarAnimation";
import type { Projection } from "../domain/dietToday";

export type BarColour = "calories" | "protein" | "carbs" | "fat" | "fiber" | "water";

const props = withDefaults(
    defineProps<{ projection: Projection; colour: BarColour; label: string; valueText: string; size?: "sm" | "md" }>(),
    { size: "sm" },
);

const fills: Record<BarColour, string> = {
    calories: "bg-macro-calories",
    protein: "bg-macro-protein",
    carbs: "bg-macro-carbs",
    fat: "bg-macro-fat",
    fiber: "bg-macro-fiber",
    water: "bg-macro-water",
};

const eatenFill = computed(() => (props.projection.over ? "bg-warn-fill" : fills[props.colour]));
const plannedFill = computed(() => (props.projection.projectedOver ? "bg-warn-fill" : fills[props.colour]));

const { displayTotal: eatenWidth } = useMacroBarAnimation(() => props.projection.eatenWidth);
const { displayTotal: plannedWidth } = useMacroBarAnimation(() => props.projection.plannedWidth);
</script>

<template>
    <div
        role="progressbar"
        :aria-label="label"
        aria-valuemin="0"
        :aria-valuemax="Math.round(projection.target)"
        :aria-valuenow="Math.round(projection.eaten)"
        :aria-valuetext="valueText"
        class="flex w-full overflow-hidden rounded-full bg-surface-3"
        :class="size === 'md' ? 'h-2' : 'h-1.5'"
    >
        <div class="h-full shrink-0" :class="eatenFill" :style="{ width: `${eatenWidth}%` }"></div>
        <div class="h-full shrink-0 bg-stripes opacity-70" :class="plannedFill" :style="{ width: `${plannedWidth}%` }"></div>
    </div>
</template>
