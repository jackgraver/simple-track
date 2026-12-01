import {
    onScopeDispose,
    ref,
    toValue,
    watch,
    type MaybeRefOrGetter,
    type Ref,
} from "vue";

export interface PendingSaveOptions {
    /** Pending shorter than this never shows (the save feels instant). */
    delayMs?: number;
    /** Once shown, "saving" stays up at least this long, so a save that lands just past the delay doesn't blip. */
    minVisibleMs?: number;
    /** How long `justSaved` stays true; the caller fades the confirmation out when it clears. */
    savedMs?: number;
    /** True when the save ended in failure, so no "saved" confirmation is shown. */
    failed?: MaybeRefOrGetter<boolean>;
}

/**
 * Calm "saving" -> "saved" feedback for an optimistic row.
 *
 * `saving` is true only once `pending` has lasted `delayMs`, and then for at least `minVisibleMs`.
 * `justSaved` is true briefly after a save that was visibly saving finished OK. A fast save shows
 * neither, so there is nothing to flicker.
 */
export function usePendingSaveState(
    pending: MaybeRefOrGetter<boolean>,
    {
        delayMs = 300,
        minVisibleMs = 300,
        savedMs = 400,
        failed = false,
    }: PendingSaveOptions = {},
): { saving: Ref<boolean>; justSaved: Ref<boolean> } {
    const saving = ref(false);
    const justSaved = ref(false);
    let delayTimer: ReturnType<typeof setTimeout> | undefined;
    let holdTimer: ReturnType<typeof setTimeout> | undefined;
    let savedTimer: ReturnType<typeof setTimeout> | undefined;
    let shownAt = 0;

    const clearAll = () => {
        clearTimeout(delayTimer);
        clearTimeout(holdTimer);
        clearTimeout(savedTimer);
        delayTimer = holdTimer = savedTimer = undefined;
    };

    const finish = () => {
        holdTimer = undefined;
        saving.value = false;
        if (toValue(failed)) return;
        justSaved.value = true;
        savedTimer = setTimeout(() => {
            justSaved.value = false;
            savedTimer = undefined;
        }, savedMs);
    };

    watch(
        () => toValue(pending),
        (on) => {
            if (on) {
                // Re-pending mid-confirmation (or mid-hold) restarts cleanly.
                clearAll();
                justSaved.value = false;
                if (saving.value) return;
                delayTimer = setTimeout(() => {
                    delayTimer = undefined;
                    saving.value = true;
                    shownAt = Date.now();
                }, delayMs);
                return;
            }
            if (delayTimer !== undefined) {
                // Finished before it ever showed: nothing to confirm.
                clearTimeout(delayTimer);
                delayTimer = undefined;
                return;
            }
            if (!saving.value) return;
            const wait = Math.max(0, minVisibleMs - (Date.now() - shownAt));
            holdTimer = setTimeout(finish, wait);
        },
        { immediate: true },
    );
    onScopeDispose(clearAll);
    return { saving, justSaved };
}
