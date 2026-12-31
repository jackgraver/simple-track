<script setup lang="ts">
// The phone's version of a `MenuSub` panel: the menu slides sideways to the `#page` rows, under a row
// that slides back. Wrap the menu's rows in it, leaving out a sticky footer that belongs to both.
import { ref } from "vue";
import { ChevronLeft } from "lucide-vue-next";
import MenuAction from "./MenuAction.vue";

const props = defineProps<{
    /** Shows `#page` instead of the menu's own rows. */
    open: boolean;
    /** Names the page, on its back row. */
    label?: string;
}>();
const emit = defineEmits<{ back: [] }>();

const root = ref<HTMLElement | null>(null);
/** Where the menu was when it slid away, to return to. */
let left = { row: 0, scroll: 0 };
let from = { height: 0, scroll: 0, keyboard: false };

const menuOf = (el: Element) => el.closest<HTMLElement>("[role=menu]");
const rowsOf = (el: Element) => [...el.querySelectorAll<HTMLElement>("[role^=menuitem]")];

function onBeforeLeave(el: Element) {
    const active = document.activeElement;
    const scroll = menuOf(el)?.scrollTop ?? 0;
    from = { height: root.value?.offsetHeight ?? 0, scroll, keyboard: active?.matches(":focus-visible") ?? false };
    if (!props.open) return;
    left = { row: rowsOf(el).indexOf(active as HTMLElement), scroll };
    if (root.value) root.value.style.minWidth = `${root.value.offsetWidth}px`;
}

function onEnter(el: Element) {
    const box = root.value;
    const menu = menuOf(el);
    if (!box || !menu) return;
    // Like opening a menu: the keyboard lands on a row, a tap highlights nothing.
    const target = from.keyboard ? rowsOf(el)[props.open ? 0 : left.row] : undefined;
    (target ?? menu).focus({ preventScroll: true });

    const scroll = props.open ? 0 : left.scroll;
    menu.scrollTop = scroll;
    // Holds the page sliding out where it was, now that the menu has scrolled under it.
    box.style.setProperty("--menu-page-top", `${menu.scrollTop - from.scroll}px`);
    // A scrolled menu needs its full height at once to keep its place.
    if (scroll > 0) return;
    const height = box.offsetHeight;
    box.style.height = `${from.height}px`;
    void box.offsetHeight;
    box.style.height = `${height}px`;
}

function onAfterEnter() {
    if (!root.value) return;
    root.value.style.height = "";
    if (!props.open) root.value.style.minWidth = "";
}

function back(e: Event) {
    e.preventDefault();
    emit("back");
}
</script>

<template>
    <div ref="root" class="relative -mx-1 overflow-x-clip px-1 transition-[height] duration-250 ease-out">
        <Transition
            enter-active-class="transition duration-250 ease-out motion-reduce:transform-none"
            leave-active-class="absolute inset-x-1 top-(--menu-page-top) transition duration-250 ease-out motion-reduce:transform-none"
            :enter-from-class="open ? 'translate-x-full opacity-0' : '-translate-x-full opacity-0'"
            :leave-to-class="open ? '-translate-x-full opacity-0' : 'translate-x-full opacity-0'"
            @before-leave="onBeforeLeave"
            @enter="onEnter"
            @after-enter="onAfterEnter"
            @enter-cancelled="onAfterEnter"
        >
            <div v-if="open" role="group" :aria-label="label" @keydown.left="back">
                <div class="sticky -top-1 z-10 bg-surface">
                    <MenuAction :icon="ChevronLeft" :aria-label="`Back from ${label}`" @select="back">
                        <span class="font-medium">{{ label }}</span>
                    </MenuAction>
                </div>
                <slot name="page" />
            </div>
            <div v-else><slot /></div>
        </Transition>
    </div>
</template>
