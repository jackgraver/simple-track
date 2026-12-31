<script setup lang="ts">
// One overlay: a bottom sheet below `lg`, a centred dialog from `lg`. Reka Dialog supplies the focus trap
// and restore, Esc, scroll lock and ARIA; the look, the sheet and swipe-to-close are ours.
import { DialogContent, DialogDescription, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from "reka-ui";
import { X } from "lucide-vue-next";
import { motion } from "motion-v";
import { computed, watch } from "vue";
import IconButton from "./IconButton.vue";
import { sheet as sheetTuning } from "./motion";
import { createSlideOver, useSlideStyles } from "./slideOver";
import { createVelocityTracker, swipeCommits } from "./swipe";
import { useIsDesktop } from "./useIsDesktop";

const open = defineModel<boolean>("open", { required: true });
const props = withDefaults(
    defineProps<{
        title: string;
        description?: string;
        presentation?: "auto" | "dialog" | "sheet";
        size?: "sm" | "md" | "lg";
        dismissible?: boolean;
        /** Where the footer buttons sit on desktop: right-aligned (default) or centred. */
        buttonAlign?: "end" | "center";
        /** Sheet only: a fixed 90dvh instead of fitting the content, for content that grows (search results). */
        tall?: boolean;
        /** Names the body being shown. Changing it while open slides the new body in and eases the height. */
        page?: string | number;
    }>(),
    { presentation: "auto", size: "md", dismissible: true, buttonAlign: "end" },
);

const isDesktop = useIsDesktop();
const sheet = computed(() => (props.presentation === "auto" ? !isDesktop.value : props.presentation === "sheet"));

const width = { sm: "w-96", md: "w-lg", lg: "w-2xl" } as const;

function guard(e: Event) {
    if (!props.dismissible) e.preventDefault();
}

// Opening focuses the first tabbable element unless the content marks one with `data-autofocus`.
function focusMarked(e: Event) {
    const marked = (e.target as HTMLElement | null)?.querySelector<HTMLElement>("[data-autofocus]");
    if (!marked) return;
    e.preventDefault();
    (marked.matches("input, textarea, select, button") ? marked : (marked.querySelector<HTMLElement>("input, textarea") ?? marked)).focus();
}

// The sheet stays mounted while it slides out; a dialog opens and closes at once.
let height = 0;
const panel = createSlideOver(() => height, sheetTuning);
watch(open, (v) => (panel.open.value = v), { immediate: true });
watch(panel.open, (v) => (open.value = v));
const mounted = computed(() => (sheet.value ? panel.present.value : open.value));

const { offset, opacity, scrimOpacity } = useSlideStyles(panel, "bottom");

// One body replacing another: the old one slides out where it was, the new one slides in.
let left = { height: 0, focused: false };
const dialogOf = (el: Element) => el.closest<HTMLElement>('[role="dialog"]');

function onPageLeave(el: Element) {
    const page = el as HTMLElement;
    left = { height: dialogOf(page)?.offsetHeight ?? 0, focused: page.contains(document.activeElement) };
    page.style.height = `${page.offsetHeight}px`;
    page.inert = true;
}

function onPageEnter(el: Element) {
    const dialog = dialogOf(el);
    if (!dialog) return;
    // Unless the new body took the focus itself.
    if (left.focused && !el.contains(document.activeElement)) dialog.focus({ preventScroll: true });
    dialog.style.height = "";
    const height = dialog.offsetHeight;
    if (height === left.height || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    dialog.style.height = `${left.height}px`;
    void dialog.offsetHeight;
    dialog.style.height = `${height}px`;
}

function onHeightSettled(e: TransitionEvent) {
    if (e.target === e.currentTarget && e.propertyName === "height") (e.currentTarget as HTMLElement).style.height = "";
}

// Drag the handle or header down to close. A pointer handler: Reka has no sheet gesture.
let pointer: number | null = null;
let dragging = false;
let startY = 0;
let startShown = 0;
const tracker = createVelocityTracker(); // positive = downwards
// Capture the pointer only once it moves, so a plain tap on the ✕ still clicks.
function onDown(e: PointerEvent) {
    if (!sheet.value || !props.dismissible || pointer !== null) return;
    const content = (e.currentTarget as HTMLElement).closest<HTMLElement>('[role="dialog"]');
    if (!content) return;
    pointer = e.pointerId;
    height = content.offsetHeight;
    startShown = panel.progress.get() * height;
    startY = e.clientY;
    tracker.start(e.clientY, e.timeStamp);
}
function onMove(e: PointerEvent) {
    if (e.pointerId !== pointer) return;
    if (!dragging && Math.abs(e.clientY - startY) > 4) {
        dragging = true;
        (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    }
    if (!dragging) return;
    tracker.move(e.clientY, e.timeStamp);
    panel.follow(startShown - (e.clientY - startY));
}
function onUp(e: PointerEvent) {
    if (e.pointerId !== pointer) return;
    pointer = null;
    if (!dragging) return;
    dragging = false;
    const v = tracker.release(e.timeStamp);
    const close = swipeCommits(1 - panel.progress.get(), 1, v, sheetTuning.flingVelocity, sheetTuning.closeShare);
    panel.settle(!close, -v);
}
</script>

<template>
    <DialogRoot :open="mounted" @update:open="(v) => (open = v)">
        <DialogPortal>
            <DialogOverlay as-child>
                <motion.div
                    class="fixed inset-0 z-overlay bg-overlay"
                    :class="sheet && ['will-change-[opacity]', !open && 'pointer-events-none']"
                    :style="sheet ? { opacity: scrimOpacity } : undefined"
                />
            </DialogOverlay>
            <DialogContent
                as-child
                @escape-key-down="guard"
                @pointer-down-outside="guard"
                @interact-outside="guard"
                @open-auto-focus="focusMarked"
            >
                <motion.div
                    class="fixed z-overlay flex flex-col overflow-hidden border border-line bg-surface text-fg shadow-overlay transition-[height] duration-250 ease-out outline-none motion-reduce:transition-none"
                    :class="
                        sheet
                            ? [
                                  'inset-x-0 bottom-0 rounded-t-dialog border-b-0 pb-safe will-change-transform',
                                  tall ? 'h-[90dvh]' : 'max-h-[90dvh]',
                                  !open && 'pointer-events-none',
                              ]
                            : [
                                  'top-1/2 left-1/2 max-h-[80vh] max-w-[90vw] -translate-x-1/2 -translate-y-1/2 rounded-dialog lg:top-[10vh] lg:translate-y-0',
                                  width[size],
                              ]
                    "
                    :style="sheet ? { y: offset, opacity } : undefined"
                    @transitionend="onHeightSettled"
                >
                    <div
                        v-if="sheet && dismissible"
                        class="flex shrink-0 touch-none justify-center pt-2"
                        @pointerdown="onDown"
                        @pointermove="onMove"
                        @pointerup="onUp"
                        @pointercancel="onUp"
                    >
                        <span aria-hidden="true" class="h-1 w-10 rounded-full bg-line-strong"></span>
                    </div>
                    <header
                        class="flex shrink-0 items-center justify-between gap-3 px-4 py-2 lg:px-5"
                        :class="[sheet && dismissible && 'touch-none', (description || $slots.default) && 'border-b border-line']"
                        @pointerdown="onDown"
                        @pointermove="onMove"
                        @pointerup="onUp"
                        @pointercancel="onUp"
                    >
                        <DialogTitle class="m-0 min-w-0 flex-1 truncate text-base font-semibold">{{ title }}</DialogTitle>
                        <IconButton v-if="dismissible" label="Close" size="sm" @click="open = false"><X /></IconButton>
                    </header>
                    <DialogDescription v-if="!description" class="sr-only">{{ title }}</DialogDescription>
                    <DialogDescription
                        v-else
                        class="m-0 px-4 pt-4 text-sm text-fg-muted lg:px-5"
                        :class="$slots.default ? '' : 'pb-4'"
                    >
                        {{ description }}
                    </DialogDescription>
                    <div v-if="$slots.default" class="relative flex min-h-0 flex-1 flex-col overflow-clip">
                        <Transition
                            enter-active-class="transition duration-250 ease-out motion-reduce:transform-none"
                            leave-active-class="absolute inset-x-0 top-0 transition duration-250 ease-out motion-reduce:transform-none"
                            enter-from-class="translate-x-full opacity-0"
                            leave-to-class="-translate-x-full opacity-0"
                            @before-leave="onPageLeave"
                            @enter="onPageEnter"
                        >
                            <div :key="page" class="min-h-0 flex-1 overflow-y-auto p-4 text-left lg:p-5"><slot /></div>
                        </Transition>
                    </div>
                    <footer
                        v-if="$slots.footer"
                        class="flex shrink-0 flex-col-reverse gap-2 border-t border-line px-4 py-3 lg:flex-row lg:px-5"
                        :class="buttonAlign === 'center' ? 'lg:justify-center' : 'lg:justify-end'"
                    >
                        <slot name="footer" />
                    </footer>
                </motion.div>
            </DialogContent>
        </DialogPortal>
    </DialogRoot>
</template>
