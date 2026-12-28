import { onScopeDispose, readonly, ref, type Ref } from "vue";
import { announce } from "./announce";
import { confirmationDelay } from "./useButtonPhase";

const FLASH_MS = 1500;
const HOLD_MS = 650;

type Key = string | number;
const ONLY = "saved";

export type SavedFlash = {
    /** What was saved last, for a moment; null otherwise. */
    current: Readonly<Ref<Key | null>>;
    isSaved: (key?: Key) => boolean;
    /** Confirm next to the control that saved, and read `message` out. `key` tells several controls or rows apart. */
    flash: (message: string, key?: Key) => void;
    /**
     * Confirm, then resolve once it has been seen, for a view that closes after saving. False when the
     * view closed meanwhile: then don't close or navigate, that would hit whatever is open now.
     */
    hold: (message: string, key?: Key) => Promise<boolean>;
};

/** "Saved" feedback in place of a success toast: bind it to `Button done`, `ListRow saved` or `SavedNote`. */
export function useSavedFlash(): SavedFlash {
    const current = ref<Key | null>(null);
    let timer: ReturnType<typeof setTimeout> | undefined;
    let disposed = false;

    function flash(message: string, key: Key = ONLY) {
        announce(message);
        if (disposed) return;
        current.value = key;
        clearTimeout(timer);
        timer = setTimeout(() => (current.value = null), FLASH_MS);
    }

    async function hold(message: string, key?: Key) {
        flash(message, key);
        const delay = await confirmationDelay();
        await new Promise((resolve) => setTimeout(resolve, delay + HOLD_MS));
        return !disposed;
    }

    onScopeDispose(() => {
        disposed = true;
        clearTimeout(timer);
    });

    return { current: readonly(current), isSaved: (key = ONLY) => current.value === key, flash, hold };
}
