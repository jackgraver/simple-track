import { nextTick, onScopeDispose, readonly, ref, toValue, watch, type MaybeRefOrGetter, type Ref } from "vue";

export type ButtonPhase = "idle" | "pending" | "done";

/** A save quicker than this goes straight from idle to done. */
export const PENDING_DELAY_MS = 200;
/** Once the spinner shows, it stays at least this long. */
export const PENDING_MIN_MS = 400;
/** `loading` can clear a moment before `done` is set (two requests, a cache update): don't show idle in between. */
const SETTLE_MS = 50;

let confirmationAt = 0;

/** Ms until the confirmation that was just set is on screen: a spinner that only just appeared finishes its minimum first. */
export async function confirmationDelay(): Promise<number> {
    await nextTick();
    return Math.max(0, confirmationAt - Date.now());
}

/** What a button shows, as opposed to what it is doing: `loading` and `done` smoothed so neither flashes. */
export function useButtonPhase(loading: MaybeRefOrGetter<boolean>, done: MaybeRefOrGetter<boolean>): Readonly<Ref<ButtonPhase>> {
    const target = (): ButtonPhase => (toValue(done) ? "done" : toValue(loading) ? "pending" : "idle");
    const phase = ref<ButtonPhase>(target());
    let pendingSince = Date.now();
    let timer: ReturnType<typeof setTimeout> | undefined;

    function show(next: ButtonPhase) {
        if (next === "pending") pendingSince = Date.now();
        phase.value = next;
    }

    watch(target, (next) => {
        clearTimeout(timer);
        if (next === phase.value) return;
        if (phase.value === "pending") {
            const left = Math.max(next === "idle" ? SETTLE_MS : 0, pendingSince + PENDING_MIN_MS - Date.now());
            if (next === "done") confirmationAt = Date.now() + left;
            if (left > 0) timer = setTimeout(show, left, next);
            else show(next);
        } else if (next === "pending") {
            show("idle");
            timer = setTimeout(show, PENDING_DELAY_MS, next);
        } else {
            show(next);
        }
    });
    onScopeDispose(() => clearTimeout(timer));

    return readonly(phase);
}
