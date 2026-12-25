<script setup lang="ts">
// A panel that slides in from the left edge (mobile navigation). Reka Dialog supplies the focus trap
// and restore, Esc, scroll lock and ARIA; the look and motion are ours. State and motion live in a
// SlideOver (slideOver.ts) the caller creates, so a gesture elsewhere on the screen can drive it.
import { DialogContent, DialogDescription, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from "reka-ui";
import { motion } from "motion-v";
import { useSlideStyles, type SlideOver } from "./slideOver";

const props = defineProps<{ title: string; panel: SlideOver }>();

const { offset, opacity, scrimOpacity } = useSlideStyles(props.panel, "left");
</script>

<template>
    <!-- Reka sees the dialog as open until the panel has slid out, so it stays mounted meanwhile. -->
    <DialogRoot :open="panel.present.value" @update:open="(v) => !v && panel.settle(false)">
        <DialogPortal>
            <DialogOverlay as-child>
                <motion.div
                    class="fixed inset-0 z-overlay bg-overlay will-change-[opacity]"
                    :class="!panel.open.value && 'pointer-events-none'"
                    :style="{ opacity: scrimOpacity }"
                />
            </DialogOverlay>
            <DialogContent as-child>
                <motion.div
                    class="fixed inset-y-0 left-0 z-overlay flex will-change-transform w-72 max-w-[85vw] flex-col overflow-hidden border-r border-line bg-surface pt-safe pb-safe text-fg shadow-overlay outline-none"
                    :class="!panel.open.value && 'pointer-events-none'"
                    :style="{ x: offset, opacity }"
                >
                    <DialogTitle class="sr-only">{{ title }}</DialogTitle>
                    <DialogDescription class="sr-only">{{ title }}</DialogDescription>
                    <slot />
                </motion.div>
            </DialogContent>
        </DialogPortal>
    </DialogRoot>
</template>
