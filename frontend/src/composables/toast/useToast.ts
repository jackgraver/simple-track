import { ref } from "vue";

import type { ToastAction, ToastItem, ToastTone } from "~/shared/ui/toastTypes";

export type { ToastAction, ToastTone };
export type ToastOptions = { message: string; tone?: ToastTone; action?: ToastAction; duration?: number; priority?: boolean };

const EXIT_MS = 200; // let the exit animation finish before the toast leaves the list
const QUEUED_MAX_AGE_MS = 2000; // a waiting toast older than this is about something long past, so it is dropped

const toasts = ref<ToastItem[]>([]);
let idCounter = 0;
// A normal-priority toast that arrived while a high-priority one was open. Shown once that one closes.
let queued: ToastItem | null = null;
let queuedAt = 0;

/** High priority: not replaced by an unrelated normal-priority toast. Errors and action toasts are by default. */
const isHigh = (t: ToastItem) => t.priority === true;

export function useToast() {
    /**
     * `push("Saved", "success")` or `push({ message, tone, action: { label: "Undo", onClick }, duration })`.
     * Or `push("Couldn't save", "error", { action: { label: "Retry", onClick }, duration: 6000 })`.
     * Errors stay longer, and so do toasts with an action (time to hit Undo).
     * `priority: true` marks any toast as high priority (default: errors and toasts with an action).
     * One toast at a time: a new toast replaces the open one. The exception is a normal toast arriving
     * while a high-priority toast is open: it waits (only the latest) until that one closes, and is
     * dropped if it waited longer than QUEUED_MAX_AGE_MS.
     */
    function push(
        input: string | ToastOptions,
        type: ToastTone = "info",
        opts?: Pick<ToastOptions, "action" | "duration" | "priority">,
    ) {
        const o: ToastOptions = typeof input === "string" ? { message: input, tone: type, ...opts } : input;
        const tone = o.tone ?? "info";
        const duration = o.duration ?? (o.action ? 6000 : tone === "error" ? 5000 : 3000);
        const id = ++idCounter;
        const priority = o.priority ?? (tone === "error" || !!o.action);
        const item: ToastItem = { id, message: o.message, tone, action: o.action, duration, priority, open: true };
        if (!isHigh(item) && toasts.value.some((t) => t.open && isHigh(t))) {
            queued = item;
            queuedAt = Date.now();
        } else show(item);
        return id;
    }

    function show(item: ToastItem) {
        // Push first so dismissing the old ones doesn't release the queue.
        toasts.value.push(item);
        for (const old of toasts.value) if (old.open && old.id !== item.id) dismiss(old.id);
    }

    /** Close with the exit animation, then drop it. */
    function dismiss(id: number) {
        // Dismissing a toast that is still waiting just drops it.
        if (queued?.id === id) {
            queued = null;
            return;
        }
        const t = toasts.value.find((x) => x.id === id);
        if (!t || !t.open) return;
        t.open = false;
        setTimeout(() => remove(id), EXIT_MS);
        if (queued && !toasts.value.some((x) => x.open)) {
            const next = queued;
            queued = null;
            if (Date.now() - queuedAt <= QUEUED_MAX_AGE_MS) show(next);
        }
    }

    function remove(id: number) {
        toasts.value = toasts.value.filter((t) => t.id !== id);
    }

    return { toasts, push, dismiss, remove };
}

// Singleton instance (so it's global)
export const toast = useToast();
