<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from "vue";
import { Check, Loader2 } from "lucide-vue-next";
import { reduceMotion } from "../motion";
import type { ButtonPhase } from "../useButtonPhase";

// The button is as wide as its content, so sliding the icon open and easing the label's box to its
// new width is what resizes the button smoothly.
const props = defineProps<{ phase: ButtonPhase; doneLabel?: string; compactLabel?: boolean }>();
defineSlots<{ default?: () => unknown; "icon-left"?: () => unknown }>();

const RESIZE = { duration: 150, easing: "cubic-bezier(0, 0, 0.2, 1)" };

const confirming = computed(() => props.phase === "done" && !!props.doneLabel);
const labelBox = useTemplateRef("labelBox");
let resize: Animation | undefined;

// Layout width: getBoundingClientRect would include the scale of a dialog that is still opening.
const widthOf = (el: HTMLElement) => parseFloat(getComputedStyle(el).width);

watch(confirming, async () => {
    const el = labelBox.value;
    if (!el || reduceMotion()) return;
    const from = widthOf(el);
    await nextTick();
    resize?.cancel();
    const to = widthOf(el);
    if (from !== to) resize = el.animate({ width: [`${from}px`, `${to}px`] }, RESIZE);
});

// The outgoing icon or label fades where it is, out of the layout and the accessible name.
const swap = {
    // Not the spinner's endless animation, or it would linger, invisible.
    type: "transition" as const,
    enterActiveClass: "transition-opacity delay-75 duration-100 ease-out motion-reduce:delay-0",
    enterFromClass: "opacity-0",
    leaveActiveClass: "absolute left-0 transition-opacity duration-100 ease-out",
    leaveToClass: "opacity-0",
    onBeforeLeave: (el: Element) => el.setAttribute("aria-hidden", "true"),
};
</script>

<template>
    <Transition
        enter-active-class="transition-[margin,opacity] duration-150 ease-out"
        enter-from-class="-ml-6 opacity-0"
        leave-active-class="transition-[margin,opacity] duration-150 ease-out"
        leave-to-class="-ml-6 opacity-0"
    >
        <span v-if="phase !== 'idle' || $slots['icon-left']" class="relative inline-flex shrink-0">
            <Transition v-bind="swap">
                <Loader2 v-if="phase === 'pending'" aria-hidden="true" class="size-4 animate-spin" />
                <Check v-else-if="phase === 'done'" aria-hidden="true" class="size-4 text-success" />
                <span v-else class="inline-flex"><slot name="icon-left" /></span>
            </Transition>
        </span>
    </Transition>
    <span ref="labelBox" class="relative inline-flex items-center" :class="compactLabel ? 'max-sm:sr-only' : ''">
        <Transition v-bind="swap">
            <span v-if="confirming" key="done">{{ doneLabel }}</span>
            <span v-else key="idle" class="inline-flex items-center gap-2"><slot /></span>
        </Transition>
    </span>
</template>
