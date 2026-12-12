<script setup lang="ts">
import { ref } from "vue";
import type { SetSide } from "~/api/workout/types";
import { Button, SegmentedControl } from "~/shared/ui";

// Unilateral, asked on entering the exercise: which side first? Nothing can be logged until it's
// answered. ✕ / Esc backs out to the exercise list. Preselected with the recommended side (the weaker
// one in last session), so usually one tap. Every later side follows by alternating.
const props = defineProps<{
    side: SetSide;
    recommended?: SetSide | null;
    /** Shown instead when there is no recommendation: the side last session started with. */
    lastTime?: SetSide | null;
    onResolve?: (side: SetSide) => void;
}>();

const picked = ref<SetSide>(props.side);
const hint = (side: SetSide) =>
    props.recommended === side ? "Recommended" : !props.recommended && props.lastTime === side ? "Last time" : "";
const options: { label: string; value: SetSide }[] = [
    { label: "Left", value: "left" },
    { label: "Right", value: "right" },
];
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-4">
        <div class="flex flex-col gap-1">
            <!-- The hint sits above the recommended half, outside the button text. -->
            <div class="grid grid-cols-2 gap-0.5 px-1 text-left text-xs font-semibold tracking-wide uppercase text-fg-muted">
                <span>{{ hint("left") }}</span>
                <span>{{ hint("right") }}</span>
            </div>
            <SegmentedControl v-model="picked" :options="options" label="First side" />
        </div>
        <Button variant="primary" size="lg" block @click="onResolve?.(picked)">Confirm</Button>
    </div>
</template>
