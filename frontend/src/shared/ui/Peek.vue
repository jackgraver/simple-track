<script setup lang="ts">
// Details about a small visual (a bar), shown on mouse hover, and on tap or keyboard through a button
// laid over it. `hoverOnly` drops that button, for use inside a row that is itself a button; the
// label is then read out as text.
import { ref, useId } from "vue";
import Popover from "./Popover.vue";

defineProps<{ label: string; hoverOnly?: boolean }>();

const id = useId();
const el = ref<HTMLElement | null>(null);
const open = ref(false);

function onHover(e: PointerEvent, over: boolean) {
    if (e.pointerType === "mouse") open.value = over;
}

function onClick(e: MouseEvent) {
    const byMouse = e instanceof PointerEvent && e.pointerType === "mouse";
    open.value = byMouse || !open.value;
}
</script>

<template>
    <span ref="el" :data-peek="id" class="relative block" @pointerenter="onHover($event, true)" @pointerleave="onHover($event, false)">
        <slot :open="open" />
        <span v-if="hoverOnly" class="sr-only">{{ label }}</span>
        <button
            v-else
            type="button"
            :aria-label="label"
            :aria-expanded="open"
            class="absolute inset-x-0 -top-7 -bottom-3 cursor-pointer rounded-control focus-visible:outline-2 focus-visible:outline-accent"
            @click="onClick"
        ></button>
        <Popover v-model:open="open" :reference="el" :label="label" :keep-open-on="`[data-peek='${id}']`" keep-focus>
            <slot name="panel" />
        </Popover>
    </span>
</template>
