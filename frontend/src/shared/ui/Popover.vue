<script setup lang="ts">
// A small floating panel anchored to its trigger (not a modal). The trigger is a bare button with
// no fill of its own: the slot content is the whole visible control, so it sets its own hover state.
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from "reka-ui";

withDefaults(
    defineProps<{
        triggerLabel: string;
        side?: "top" | "right" | "bottom" | "left";
        align?: "start" | "center" | "end";
    }>(),
    { side: "bottom", align: "start" },
);
const open = defineModel<boolean>("open", { default: false });
</script>

<template>
    <PopoverRoot v-model:open="open">
        <PopoverTrigger
            :aria-label="triggerLabel"
            class="inline-flex cursor-pointer rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
            <slot name="trigger" />
        </PopoverTrigger>
        <PopoverPortal>
            <PopoverContent
                :side="side"
                :align="align"
                :side-offset="8"
                :collision-padding="8"
                class="z-popover rounded-card border border-line bg-surface p-3 shadow-raised"
            >
                <slot />
            </PopoverContent>
        </PopoverPortal>
    </PopoverRoot>
</template>
