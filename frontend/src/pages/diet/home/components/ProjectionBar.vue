<script setup lang="ts">
import { computed } from "vue";
import { useMacroBarAnimation } from "../../components/macrobar/useMacroBarAnimation";
import type { FatPart } from "~/utils/fatBreakdown";
import FatSegments from "../../components/fat/FatSegments.vue";
import type { Projection } from "../domain/dietToday";

export type BarColour = "calories" | "protein" | "carbs" | "fat" | "fiber" | "water";

const props = withDefaults(
    defineProps<{ projection: Projection; colour: BarColour; label: string; valueText: string; size?: "sm" | "md"; split?: FatPart[] | null; showSplit?: boolean }>(),
    { size: "sm", split: null },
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
        class="relative w-full overflow-hidden rounded-full bg-surface-3"
        :class="size === 'md' ? 'h-2' : 'h-1.5'"
    >
        <!-- Starts at the track's left edge so the stripes stay put while the eaten fill grows over them. -->
        <div
            class="absolute inset-y-0 left-0 bg-stripes opacity-70"
            :class="plannedFill"
            :style="{ width: `${eatenWidth + plannedWidth}%` }"
        ></div>
        <div class="absolute inset-y-0 left-0" :class="eatenFill" :style="{ width: `${eatenWidth}%` }">
            <FatSegments v-if="split" :split="split" class="transition-opacity duration-150" :class="showSplit ? 'opacity-100' : 'opacity-0'" />
        </div>
    </div>
</template>
