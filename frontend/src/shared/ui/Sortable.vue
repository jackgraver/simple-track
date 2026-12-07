<script setup lang="ts">
import { AutoScroller, Cursor, Feedback, PointerActivationConstraints, PointerSensor, PreventSelection } from "@dnd-kit/dom";
import type { DragEndEvent, Draggable } from "@dnd-kit/dom";
import { DragDropProvider } from "@dnd-kit/vue";
import { isSortable } from "@dnd-kit/vue/sortable";
import { reduceMotion, reorder as tuning } from "./motion";

const emit = defineEmits<{ reorder: [from: number, to: number] }>();

// dnd-kit's default refuses any drag that starts inside a link or button, but a sortable card or row
// usually is one. Only menu triggers (they open on pointerdown) and form fields keep the pointer.
const CONTROLS = 'input, select, textarea, [aria-haspopup], [contenteditable]:not([contenteditable="false"])';

// No KeyboardSensor or Accessibility plugin: they would turn each item into a role="button" around
// the card's own link. Keyboard and screen-reader users reorder through the page's menu instead.
const sensors = [
    PointerSensor.configure({
        activationConstraints: (event: PointerEvent) =>
            event.pointerType === "mouse"
                ? [new PointerActivationConstraints.Distance({ value: 5 })]
                : [new PointerActivationConstraints.Delay({ value: tuning.longPress, tolerance: 5 })],
        preventActivation: (event: PointerEvent, source: Draggable) =>
            event.target instanceof Element && event.target !== source.element && event.target.closest(CONTROLS) !== null,
    }),
];
const plugins = [
    AutoScroller,
    Cursor,
    PreventSelection,
    Feedback.configure({
        dropAnimation: reduceMotion() ? null : { duration: tuning.duration * 1000, easing: "cubic-bezier(0.25, 1, 0.5, 1)" },
    }),
];

// dnd-kit has already moved the element in the DOM by now, so the parent must apply the move to its
// list straight away (an optimistic update) for Vue to stay in step with it.
function onDragEnd(event: DragEndEvent) {
    const { source } = event.operation;
    if (event.canceled || !isSortable(source)) return;
    if (source.initialIndex !== source.index) emit("reorder", source.initialIndex, source.index);
}
</script>

<template>
    <DragDropProvider :sensors :plugins @drag-end="onDragEnd">
        <slot />
    </DragDropProvider>
</template>
