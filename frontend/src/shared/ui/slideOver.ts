import { animate, motionValue, useTransform, type MotionValue } from "motion-v";
import { ref, watch } from "vue";
import { reduceMotion, slideTransition, type SlideTuning } from "./motion";

export type SlideOver = ReturnType<typeof createSlideOver>;
type Edge = "left" | "bottom";

const clamp = (p: number) => Math.min(1, Math.max(0, p));

/**
 * State and motion for a panel that slides in from a screen edge (Drawer.vue from the left, a
 * bottom-sheet Overlay from below). `progress` is how far it is open: 1 = open, 0 = hidden. Every
 * move starts from wherever the panel is, so it can be caught mid-slide, and a released swipe
 * carries its speed.
 *
 * - `open`: the logical state. Setting it (a button, Esc, a scrim tap) slides the panel there.
 * - `present`: mounted, i.e. open or still sliding out.
 * - `fading`: the last settle was a reduced-motion fade; render `progress` as opacity, not travel.
 * - `follow(px)`: a finger is driving the panel, `px` of it showing; `settle(open, velocity)` on
 *   release, velocity in px/s towards open.
 * - `size()`: the panel's travel in px, read only while it is mounted (gestures).
 */
export function createSlideOver(size: () => number, tuning: SlideTuning) {
    const open = ref(false);
    const present = ref(false);
    const fading = ref(false);
    const progress: MotionValue<number> = motionValue(0);
    let anim: ReturnType<typeof animate> | null = null;
    let target = false;

    function settle(toOpen: boolean, velocity = 0) {
        anim?.stop();
        target = toOpen;
        if (toOpen && !present.value) progress.jump(0);
        if (toOpen) present.value = true;
        open.value = toOpen;
        if (!toOpen && progress.get() <= 0.001) {
            present.value = false;
            return;
        }
        fading.value = reduceMotion();
        const v = velocity && size() > 0 ? velocity / size() : 0;
        anim = animate(progress, toOpen ? 1 : 0, slideTransition(tuning, toOpen, v));
    }

    // Unmount once the panel is hidden, without waiting for the spring's last sub-pixel tail:
    // until then Reka keeps the page modal (no taps reach it).
    progress.on("change", (p) => {
        if (!open.value && present.value && p <= 0.001) present.value = false;
    });

    function follow(px: number) {
        anim?.stop();
        anim = null;
        target = true;
        present.value = true;
        open.value = true;
        fading.value = false;
        progress.jump(clamp(px / size()));
    }

    // Changes that didn't come through settle/follow (v-model, `open.value = false`).
    watch(open, (v) => v !== target && settle(v));

    return { open, present, fading, progress, size, settle, follow };
}

/** Transform for a panel: hidden off its edge at progress 0, in place at 1, never past it. */
function slideOffset(panel: SlideOver, edge: Edge, p: number): string {
    if (panel.fading.value) return "0%";
    const hidden = (1 - clamp(p)) * 100;
    return edge === "left" ? `${-hidden}%` : `${hidden}%`;
}

/** Motion values for a panel on `edge` and the scrim behind it. Call in setup. */
export function useSlideStyles(panel: SlideOver, edge: Edge) {
    return {
        offset: useTransform(panel.progress, (p) => slideOffset(panel, edge, p)),
        opacity: useTransform(panel.progress, (p) => (panel.fading.value ? clamp(p) : 1)),
        scrimOpacity: useTransform(panel.progress, clamp),
    };
}
