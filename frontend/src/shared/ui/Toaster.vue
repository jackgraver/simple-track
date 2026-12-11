<script setup lang="ts">
// Reka Toast gives the live region, pause on hover/focus, swipe to dismiss and the F8 hotkey;
// the look is ours. `toast.push` (composables/toast/useToast.ts) is the API; ToastContainer feeds this.
// Mobile: top of the screen (under the notch), swipe up to dismiss. Desktop: bottom-right, swipe right.
// The swipe is ours (toastSwipe.ts), as with the nav drawer: Reka's goes by distance only.
// Toasts share one grid cell, so a replaced toast sinks away behind the new one (a short z-axis stack).
import { ToastAction, ToastClose, ToastDescription, ToastProvider, ToastRoot, ToastViewport } from "reka-ui";
import { AlertCircle, CheckCircle2, Info, X } from "lucide-vue-next";
import { motion } from "motion-v";
import { watch } from "vue";
import { createToastSwipe, type ToastSwipe } from "./toastSwipe";
import type { ToastItem } from "./toastTypes";
import { useIsDesktop } from "./useIsDesktop";

const props = defineProps<{ toasts: ToastItem[] }>();
const emit = defineEmits<{ (e: "dismiss", id: number): void; (e: "action", id: number): void }>();

const icons = { success: CheckCircle2, error: AlertCircle, info: Info };
const iconTone = { success: "text-success", error: "text-danger", info: "text-info" } as const;

const isDesktop = useIsDesktop();

const swipes = new Map<number, ToastSwipe>();
function swipeOf(id: number): ToastSwipe {
    let s = swipes.get(id);
    if (!s) swipes.set(id, (s = createToastSwipe(() => emit("dismiss", id))));
    return s;
}
watch(
    () => props.toasts.map((t) => t.id),
    (ids) => {
        for (const id of swipes.keys()) if (!ids.includes(id)) swipes.delete(id);
    },
);

function onOpen(t: ToastItem, open: boolean) {
    if (!open) emit("dismiss", t.id);
}
</script>

<template>
    <ToastProvider disable-swipe label="Notifications">
        <ToastRoot
            v-for="t in toasts"
            :key="t.id"
            as-child
            :open="t.open"
            :duration="t.duration"
            :type="t.tone === 'error' ? 'foreground' : 'background'"
            @update:open="(o: boolean) => onOpen(t, o)"
        >
            <motion.li
                class="pointer-events-auto col-start-1 row-start-1 flex touch-none items-center gap-3 rounded-card border border-line bg-surface p-3 text-sm text-fg shadow-overlay [--toast-enter-y:-0.5rem] [--toast-exit-scale:0.95] [--toast-exit-y:0.5rem] data-[state=open]:animate-toast-in lg:[--toast-enter-y:0.5rem] lg:[--toast-exit-scale:1] lg:[--toast-exit-y:0rem]"
                :class="!swipeOf(t.id).swiped.value && 'data-[state=closed]:animate-toast-out'"
                :style="{ x: swipeOf(t.id).x, y: swipeOf(t.id).y }"
                @pointerdown="(e: PointerEvent) => swipeOf(t.id).onDown(e, isDesktop)"
                @pointermove="swipeOf(t.id).onMove"
                @pointerup="swipeOf(t.id).onUp"
                @pointercancel="swipeOf(t.id).onUp"
            >
            <component :is="icons[t.tone]" aria-hidden="true" class="size-5 shrink-0" :class="iconTone[t.tone]" />
            <ToastDescription class="m-0 min-w-0 flex-1">{{ t.message }}</ToastDescription>
            <ToastAction v-if="t.action" as-child :alt-text="`${t.action.label}: ${t.message}`">
                <button
                    type="button"
                    class="min-h-touch shrink-0 cursor-pointer rounded-control px-3 py-0 text-sm font-medium text-accent hover:bg-surface-3 focus-visible:outline-2 focus-visible:outline-accent lg:min-h-control-sm"
                    @click="emit('action', t.id)"
                >
                    {{ t.action.label }}
                </button>
            </ToastAction>
            <ToastClose as-child>
                <button
                    type="button"
                    aria-label="Dismiss"
                    class="flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-control text-fg-subtle hover:bg-surface-3 hover:text-fg focus-visible:outline-2 focus-visible:outline-accent"
                >
                    <X aria-hidden="true" class="size-4" />
                </button>
            </ToastClose>
            </motion.li>
        </ToastRoot>
        <ToastViewport
            class="pointer-events-none fixed inset-x-4 top-3 z-toast m-0 grid list-none p-0 pt-safe outline-none lg:inset-x-auto lg:top-auto lg:right-4 lg:bottom-4 lg:w-96 lg:pt-0"
        />
    </ToastProvider>
</template>
