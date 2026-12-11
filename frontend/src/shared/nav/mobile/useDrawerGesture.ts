import { onScopeDispose, type Ref } from "vue";
import { drawerTuning } from "~/shared/ui";
import { ownsHorizontalSwipe, lockAxis, type StyleOf, type SwipeTarget } from "./swipeStart";
import { useNavDrawer } from "./useNavDrawer";

const styleOf: StyleOf = (el) => getComputedStyle(el as unknown as Element);

/**
 * Swipe right anywhere on the page to reveal the nav drawer (it follows the finger), swipe left
 * anywhere on the open drawer or its scrim to hide it. The left screen edge stays with the system's
 * swipe-back, and anything that handles horizontal swipes itself keeps them (see swipeStart.ts). A panel that is still sliding can be caught by
 * touching it. On release it springs open or closed from where it is, carrying the finger's speed.
 * Touch only, below `lg` only.
 */
export function useDrawerGesture(isDesktop: Ref<boolean>) {
    const { panel } = useNavDrawer();

    let tracking = false;
    let locked = false;
    let fromClosed = false;
    let startOffset = 0;
    let startX = 0;
    let startY = 0;
    let lastX = 0;
    let lastT = 0;
    let velocity = 0; // px per s, positive = rightwards

    function onStart(e: TouchEvent) {
        if (isDesktop.value || e.touches.length !== 1) return;
        const t = e.touches[0]!;
        const w = panel.size();
        const shown = panel.present.value ? w * panel.progress.get() : 0; // visible px of the panel
        if (!panel.open.value) {
            // Never under another overlay (sheet, dialog), and a fully hidden panel leaves the
            // screen edge to swipe-back.
            if (!panel.present.value && document.querySelector('[role="dialog"]')) return;
            if (shown <= 0 && t.clientX < drawerTuning.edgeGuard) return;
            if (t.clientX > shown && ownsHorizontalSwipe(e.target as unknown as SwipeTarget, styleOf)) return;
        }
        tracking = true;
        locked = false;
        fromClosed = shown <= 0;
        startOffset = shown - w;
        startX = lastX = t.clientX;
        startY = t.clientY;
        lastT = e.timeStamp;
        velocity = 0;
    }

    function onMove(e: TouchEvent) {
        if (!tracking) return;
        const t = e.touches[0]!;
        const dx = t.clientX - startX;
        const dy = t.clientY - startY;
        const w = panel.size();
        if (!locked) {
            // Opening from the page asks for a clearly sideways swipe, so diagonal scrolls stay scrolls.
            const axis = lockAxis(dx, dy, drawerTuning.lockDistance, fromClosed ? drawerTuning.lockRatio : 1);
            if (axis === "wait") return;
            // Vertical (scrolling), or pushing a settled panel further than it goes: not ours.
            const pastOpen = dx > 0 && startOffset >= -0.5;
            const pastClosed = dx < 0 && startOffset <= -w + 0.5;
            if (axis === "other" || pastOpen || pastClosed) {
                tracking = false;
                return;
            }
            locked = true;
        }
        if (e.cancelable) e.preventDefault(); // we own the gesture: no page scroll or overscroll-nav
        const dt = Math.max(1, e.timeStamp - lastT);
        velocity = ((t.clientX - lastX) / dt) * 1000;
        lastX = t.clientX;
        lastT = e.timeStamp;
        panel.follow(w + startOffset + dx);
    }

    function onEnd(e: TouchEvent) {
        if (!tracking) return;
        tracking = false;
        if (!locked) return;
        // A finger that rested before lifting is not a fling: ignore the last move's speed.
        const v = e.timeStamp - lastT < 80 ? velocity : 0;
        const flinging = Math.abs(v) > drawerTuning.flingVelocity;
        const settleOpen = flinging ? v > 0 : panel.progress.get() > drawerTuning.openShare;
        panel.settle(settleOpen, v);
    }

    // Non-passive so preventDefault works once we've claimed a horizontal swipe.
    document.addEventListener("touchstart", onStart, { passive: true });
    document.addEventListener("touchmove", onMove, { passive: false });
    document.addEventListener("touchend", onEnd);
    document.addEventListener("touchcancel", onEnd);
    onScopeDispose(() => {
        document.removeEventListener("touchstart", onStart);
        document.removeEventListener("touchmove", onMove);
        document.removeEventListener("touchend", onEnd);
        document.removeEventListener("touchcancel", onEnd);
    });
}
