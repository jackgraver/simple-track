<script setup lang="ts">
// Follow-up content appearing in place: a 4px fade-up, never a layout animation. `swap` fades the
// old child out before the new one comes in, for replacing a card's content with a form.
import { useIsDesktop } from "./useIsDesktop";

defineProps<{ swap?: boolean }>();

const isDesktop = useIsDesktop();
const TABBABLE = ["input", "select", "textarea", "button", "a[href]"].map((s) => `${s}:not(:disabled, [tabindex="-1"])`).join(", ");

// A swap removes the control that started it, which drops focus to the page. On desktop it moves to
// the new content; on a phone that would raise the keyboard over what was just opened.
let focusLeft = false;
function onLeave(el: Element) {
    const active = document.activeElement;
    focusLeft = !active || active === document.body || el.contains(active);
}
function onEnter(el: Element) {
    if (focusLeft && isDesktop.value && document.activeElement === document.body) {
        el.querySelector<HTMLElement>(TABBABLE)?.focus({ preventScroll: true });
    }
    focusLeft = false;
}
</script>

<template>
    <Transition
        :mode="swap ? 'out-in' : undefined"
        :enter-active-class="swap ? 'transition duration-150 ease-out motion-reduce:transition-none' : 'transition duration-250 ease-out motion-reduce:transition-none'"
        enter-from-class="-translate-y-1 opacity-0"
        :leave-active-class="swap ? 'transition-opacity duration-100 ease-out motion-reduce:transition-none' : undefined"
        :leave-to-class="swap ? 'opacity-0' : undefined"
        @before-leave="(el) => swap && onLeave(el)"
        @enter="(el) => swap && onEnter(el)"
    >
        <slot />
    </Transition>
</template>
