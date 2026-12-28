import { nextTick, ref } from "vue";

const CLEAR_MS = 3000;

export const announcement = ref("");
let clearTimer: ReturnType<typeof setTimeout> | undefined;

/** Read `text` out to screen readers, through the one `Announcer` in App.vue. */
export function announce(text: string) {
    clearTimeout(clearTimer);
    // Emptied first, so the same text twice in a row is a change and is read again.
    announcement.value = "";
    void nextTick(() => (announcement.value = text));
    clearTimer = setTimeout(() => (announcement.value = ""), CLEAR_MS);
}
