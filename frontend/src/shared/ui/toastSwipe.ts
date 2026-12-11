import { animate, motionValue } from "motion-v";
import { ref } from "vue";
import { toast as tuning, toastSpring } from "./motion";

/** Past the dismiss edge `d` moves 1:1; the wrong way it gives at most `max` px, ever more slowly. */
export function resist(d: number, max: number): number {
    if (d >= 0) return d;
    if (max <= 0) return 0;
    return -max * (1 - Math.exp(d / max));
}

/**
 * `out` is the px dragged toward the dismiss edge, `v` the release speed along it (px/s, positive =
 * toward the edge). A fling goes its way; a slow release leaves past `share` of the toast's `size`.
 */
export function shouldDismiss(out: number, size: number, v: number, fling: number, share: number): boolean {
    if (Math.abs(v) > fling) return v > 0;
    return out > size * share;
}

const LOCK = 10;

/**
 * Swipe one toast away: it follows the finger along the dismiss axis (up on phones, right on
 * desktop), a release flies it off the screen carrying its speed or springs it back. `dismiss`
 * runs once it is off screen; `swiped` then tells the toast to skip its CSS exit animation.
 */
export function createToastSwipe(dismiss: () => void) {
    const x = motionValue(0);
    const y = motionValue(0);
    const swiped = ref(false);

    let pointer: number | null = null;
    let dragging = false;
    let axis: "x" | "y" = "y";
    let dir = -1; // toward the dismiss edge: -1 = up, +1 = right
    let startX = 0;
    let startY = 0;
    let last = 0;
    let lastT = 0;
    let velocity = 0;
    let anim: ReturnType<typeof animate> | null = null;

    const along = (e: PointerEvent) => (axis === "x" ? e.clientX - startX : e.clientY - startY) * dir;
    const across = (e: PointerEvent) => (axis === "x" ? e.clientY - startY : e.clientX - startX);
    const value = () => (axis === "x" ? x : y);

    function onDown(e: PointerEvent, desktop: boolean) {
        if (pointer !== null || swiped.value || (e.pointerType === "mouse" && e.button !== 0)) return;
        pointer = e.pointerId;
        axis = desktop ? "x" : "y";
        dir = desktop ? 1 : -1;
        anim?.stop();
        startX = e.clientX - (axis === "x" ? x.get() : 0);
        startY = e.clientY - (axis === "y" ? y.get() : 0);
        last = along(e);
        lastT = e.timeStamp;
        velocity = 0;
    }

    function onMove(e: PointerEvent) {
        if (e.pointerId !== pointer) return;
        const d = along(e);
        if (!dragging) {
            if (Math.hypot(d, across(e)) < LOCK) return;
            if (Math.abs(across(e)) > Math.abs(d)) {
                pointer = null;
                return;
            }
            dragging = true;
            (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
        }
        velocity = ((d - last) / Math.max(1, e.timeStamp - lastT)) * 1000;
        last = d;
        lastT = e.timeStamp;
        value().jump(dir * resist(d, tuning.resistance));
    }

    function onUp(e: PointerEvent) {
        if (e.pointerId !== pointer) return;
        pointer = null;
        if (!dragging) return;
        dragging = false;
        // A drag ends with a click on whatever is under the finger: not a tap on Undo or ✕.
        const el = e.currentTarget as HTMLElement;
        el.addEventListener("click", (c) => (c.preventDefault(), c.stopPropagation()), { capture: true, once: true });

        // A finger that rested before lifting is not a fling: ignore the last move's speed.
        const v = e.timeStamp - lastT < 80 ? velocity : 0;
        const rect = el.getBoundingClientRect();
        const size = axis === "x" ? rect.width : rect.height;
        const out = dir * value().get();
        if (!shouldDismiss(out, size, v, tuning.flingVelocity, tuning.dismissShare)) {
            anim = animate(value(), 0, toastSpring(dir * v));
            return;
        }
        // Off screen: past the top edge, or past the right edge, with a little room for the shadow.
        const gone = axis === "x" ? window.innerWidth - rect.left + out + 24 : rect.bottom + out + 24;
        swiped.value = true;
        anim = animate(value(), dir * gone, { ...toastSpring(dir * Math.max(v, 0)), restDelta: 1 });
        void anim.then(dismiss);
    }

    return { x, y, swiped, onDown, onMove, onUp };
}

export type ToastSwipe = ReturnType<typeof createToastSwipe>;
