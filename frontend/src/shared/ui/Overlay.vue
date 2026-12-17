<script setup lang="ts">
// One overlay: a bottom sheet below `lg`, a centred dialog from `lg`. Reka Dialog supplies the focus trap
// and restore, Esc, scroll lock and ARIA; the look, the sheet and swipe-to-close are ours.
import { DialogContent, DialogDescription, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from "reka-ui";
import { X } from "lucide-vue-next";
import { motion, useTransform } from "motion-v";
import { computed, watch } from "vue";
import IconButton from "./IconButton.vue";
import { sheet as sheetTuning } from "./motion";
import { createSlideOver, slideOffset } from "./slideOver";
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

const clamp = (p: number) => Math.min(1, Math.max(0, p));
const sheetY = useTransform(panel.progress, (p) => slideOffset(panel, "bottom", p));
const sheetOpacity = useTransform(panel.progress, (p) => (panel.fading.value ? clamp(p) : 1));
const scrimOpacity = useTransform(panel.progress, clamp);

// Drag the handle or header down to close. A pointer handler: Reka has no sheet gesture.
let pointer: number | null = null;
let dragging = false;
let startY = 0;
let startShown = 0;
let lastY = 0;
let lastT = 0;
let velocity = 0; // px per s, positive = downwards
// Capture the pointer only once it moves, so a plain tap on the ✕ still clicks.
function onDown(e: PointerEvent) {
    if (!sheet.value || !props.dismissible || pointer !== null) return;
    const content = (e.currentTarget as HTMLElement).closest<HTMLElement>('[role="dialog"]');
    if (!content) return;
    pointer = e.pointerId;
    height = content.offsetHeight;
    startShown = panel.progress.get() * height;
    startY = lastY = e.clientY;
    lastT = e.timeStamp;
    velocity = 0;
}
function onMove(e: PointerEvent) {
    if (e.pointerId !== pointer) return;
    if (!dragging && Math.abs(e.clientY - startY) > 4) {
        dragging = true;
        (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    }
    if (!dragging) return;
    velocity = ((e.clientY - lastY) / Math.max(1, e.timeStamp - lastT)) * 1000;
    lastY = e.clientY;
    lastT = e.timeStamp;
    panel.follow(startShown - (e.clientY - startY));
}
function onUp(e: PointerEvent) {
    if (e.pointerId !== pointer) return;
    pointer = null;
    if (!dragging) return;
    dragging = false;
    // A finger that rested before lifting is not a fling: ignore the last move's speed.
    const v = e.timeStamp - lastT < 80 ? velocity : 0;
    const close =
        Math.abs(v) > sheetTuning.flingVelocity ? v > 0 : panel.progress.get() < 1 - sheetTuning.closeShare;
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
                    class="fixed z-overlay flex flex-col overflow-hidden border border-line bg-surface text-fg shadow-overlay outline-none"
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
                    :style="sheet ? { y: sheetY, opacity: sheetOpacity } : undefined"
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
                    <div v-if="$slots.default" class="min-h-0 flex-1 overflow-y-auto p-4 text-left lg:p-5"><slot /></div>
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
