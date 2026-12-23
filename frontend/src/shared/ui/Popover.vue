<script setup lang="ts">
// A small floating panel anchored to its trigger (not a modal). The trigger is a bare button with
// no fill of its own: the slot content is the whole visible control, so it sets its own hover state.
//
// With `reference` instead of a trigger, one panel serves a set of elements (a list's peek): the caller
// opens it through `v-model:open` and points `reference` at the element it belongs to. Moving
// `reference` while open slides the panel across rather than closing and reopening it, and presses on
// elements matching `keepOpenOn` (the set's own buttons) don't count as clicking outside.
import { PopoverAnchor, PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from "reka-ui";
import { onBeforeUnmount, ref, watch } from "vue";
import { reduceMotion } from "./motion";

const props = withDefaults(
    defineProps<{
        triggerLabel?: string;
        /** The panel's accessible name; defaults to `triggerLabel`. */
        label?: string;
        side?: "top" | "right" | "bottom" | "left";
        align?: "start" | "center" | "end";
        reference?: HTMLElement | null;
        keepOpenOn?: string;
        /** Leave focus where it is when the panel opens and closes, for panels that open on hover. */
        keepFocus?: boolean;
    }>(),
    { side: "bottom", align: "start", reference: undefined, keepOpenOn: undefined },
);
const open = defineModel<boolean>("open", { default: false });

const sliding = ref(false);
let timer: ReturnType<typeof setTimeout> | undefined;
watch(
    () => props.reference,
    (next, prev) => {
        if (!open.value || !next || !prev || next === prev || reduceMotion()) return;
        sliding.value = true;
        clearTimeout(timer);
        timer = setTimeout(() => (sliding.value = false), 250);
    },
);
onBeforeUnmount(() => clearTimeout(timer));

function onAutoFocus(event: Event) {
    if (props.keepFocus) event.preventDefault();
}

function onOutside(event: Event) {
    const target = event.target;
    if (props.keepOpenOn && target instanceof Element && target.closest(props.keepOpenOn)) event.preventDefault();
}
</script>

<template>
    <PopoverRoot v-model:open="open">
        <PopoverAnchor v-if="reference !== undefined" :reference="reference ?? undefined" as-child />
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
                :data-slide="sliding || undefined"
                class="z-popover rounded-card border border-line bg-surface p-3 shadow-raised"
                @open-auto-focus="onAutoFocus"
                @close-auto-focus="onAutoFocus"
                @pointer-down-outside="onOutside"
                @focus-outside="onOutside"
            >
                <slot />
            </PopoverContent>
        </PopoverPortal>
    </PopoverRoot>
</template>
