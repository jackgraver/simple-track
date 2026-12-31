<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from "vue";

const props = defineProps<{
    open: boolean;
    /** While opening, scroll the nearest scroll container along so the growing content stays in view. */
    follow?: boolean;
}>();
const emit = defineEmits<{ (e: "opened"): void }>();

const root = ref<HTMLElement | null>(null);
const mounted = ref(props.open);
const reduced = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

function scrollParent(el: HTMLElement): HTMLElement | null {
    for (let p = el.parentElement; p; p = p.parentElement) {
        const { overflowY } = getComputedStyle(p);
        if ((overflowY === "auto" || overflowY === "scroll") && p.scrollHeight > p.clientHeight) return p;
    }
    return null;
}

/** Scrolls by how far the bottom overflows, but never past the content's own top (allowing for its scroll margins). */
function keepInView() {
    const el = root.value;
    const scroller = el && scrollParent(el);
    if (!el || !scroller) return;
    const box = el.getBoundingClientRect();
    const view = scroller.getBoundingClientRect();
    const style = getComputedStyle(el);
    const above = parseFloat(style.scrollMarginTop) || 0;
    const below = parseFloat(style.scrollMarginBottom) || 0;
    const by = Math.min(box.bottom + below - view.bottom, box.top - above - view.top);
    if (by > 0) scroller.scrollTop += by;
}

let frame = 0;
function stopFollowing() {
    cancelAnimationFrame(frame);
    frame = 0;
}
function startFollowing() {
    stopFollowing();
    const tick = () => {
        keepInView();
        frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
}
onBeforeUnmount(stopFollowing);

function settled() {
    stopFollowing();
    if (props.follow) keepInView();
    emit("opened");
}

watch(
    () => props.open,
    (open) => {
        if (!open) return stopFollowing();
        mounted.value = true;
        if (reduced()) return void nextTick(settled);
        if (props.follow) startFollowing();
    },
);

function onTransitionEnd(e: TransitionEvent) {
    if (props.open && e.target === e.currentTarget && e.propertyName === "grid-template-rows") settled();
}
</script>

<template>
    <div
        ref="root"
        class="grid transition-[grid-template-rows,opacity] duration-250 ease-out motion-reduce:transition-none"
        :class="open ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
        :inert="!open || undefined"
        @transitionend="onTransitionEnd"
    >
        <div class="min-h-0 overflow-hidden">
            <slot v-if="mounted" />
        </div>
    </div>
</template>
