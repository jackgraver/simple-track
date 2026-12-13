<script setup lang="ts">
// A small floating panel anchored to its trigger (not a modal). The trigger is a bare button with
// no fill of its own: the slot content is the whole visible control, so it sets its own hover state.
// With an `anchor` slot instead of `trigger`, the panel sits by that content and the caller opens it
// through `v-model:open` (for a trigger that must stay a plain button, e.g. a draggable card).
import { PopoverAnchor, PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from "reka-ui";

withDefaults(
    defineProps<{
        triggerLabel?: string;
        /** The panel's accessible name; defaults to `triggerLabel`. */
        label?: string;
        side?: "top" | "right" | "bottom" | "left";
        align?: "start" | "center" | "end";
    }>(),
    { side: "bottom", align: "start" },
);
const open = defineModel<boolean>("open", { default: false });
</script>

<template>
    <PopoverRoot v-model:open="open">
        <PopoverAnchor v-if="$slots.anchor" as-child>
            <slot name="anchor" />
        </PopoverAnchor>
        <PopoverTrigger
            v-else
            :aria-label="triggerLabel"
            class="inline-flex cursor-pointer rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
            <slot name="trigger" />
        </PopoverTrigger>
        <PopoverPortal>
            <PopoverContent
                :side="side"
                :align="align"
                :aria-label="label ?? triggerLabel"
                :side-offset="8"
                :collision-padding="8"
                class="z-popover rounded-card border border-line bg-surface p-3 shadow-raised"
            >
                <slot />
            </PopoverContent>
        </PopoverPortal>
    </PopoverRoot>
</template>
