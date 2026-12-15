import type { Transition } from "motion-v";
import { tunable } from "./tune";

// Motion tokens for motion-v, the JS counterpart of the duration utilities in docs/design/TOKENS.md.
// Springs with no bounce: they settle like ease-out but carry a swipe's velocity into the animation.
// Each knob's `value` is the shipped default; `?tune` in dev opens live sliders for them (tune.ts).

/** Week carousel: the slide between weeks and the selected-day outline (owner-picked 350ms), and the
 * swipe distance (share of the strip's width) or speed (px/s) that commits to the next week. */
export const carousel = tunable("Week carousel", {
    duration: {
        value: 0.35, min: 0.1, max: 1.2, step: 0.01,
        hint: "Roughly how long a week change takes to slide, in seconds. The selected-day outline moves at the same speed.",
    },
    bounce: {
        value: 0, min: 0, max: 0.5, step: 0.01,
        hint: "How much the slide overshoots and springs back at the end. 0 stops dead on target.",
    },
    swipeDistance: {
        value: 0.25, min: 0.05, max: 0.6, step: 0.01,
        hint: "How far you have to drag before letting go changes the week, as a share of the strip's width (0.25 = a quarter).",
    },
    swipeVelocity: {
        value: 400, min: 50, max: 2000, step: 10,
        hint: "How fast a flick (px per second) has to be to change the week even if it was short. Lower = easier to flick.",
    },
});

/** Drag to reorder (Sortable): how long the other items take to slide out of the way and the dropped
 * one to settle, and how long a finger has to rest on an item before it picks up. */
export const reorder = tunable("Reorder", {
    duration: {
        value: 0.25, min: 0.05, max: 0.8, step: 0.01,
        hint: "How long the other items take to slide into their new places while you drag, and the dropped item to settle, in seconds.",
    },
    longPress: {
        value: 250, min: 100, max: 800, step: 10,
        hint: "Touch only: how long (ms) you hold an item before it picks up. Moving the finger sooner scrolls the page instead.",
    },
});

// Imperative animate() calls don't see <MotionConfig>, so springs check the OS setting themselves.
const reducedQuery = typeof matchMedia === "function" ? matchMedia("(prefers-reduced-motion: reduce)") : null;
export const reduceMotion = (): boolean => reducedQuery?.matches ?? false;

/** Build springs at the moment of animating, so a tuned value applies to the next animation. */
const spring = (duration: number, bounce: number, velocity = 0): Transition =>
    reduceMotion() ? { duration: 0 } : { type: "spring", visualDuration: duration, bounce, velocity };

export const carouselSpring = (velocity = 0): Transition => spring(carousel.duration, carousel.bounce, velocity);

/** iOS-style drawer curve: fastest at the start, so a panel answers the tap at once and settles
 * gently. Used for slides that start from rest (a button, Esc, a slow release). */
export const drawerEase = [0.32, 0.72, 0, 1] as const;

const openHint = (what: string) =>
    `How long the ${what} takes to slide open from a tap, in seconds. Fast at the start, gentle at the end.`;
const closeHint = (what: string) =>
    `How long the ${what} takes to slide away from a tap (close button, Esc, scrim), in seconds.`;
const releaseHint = (what: string) =>
    `Roughly how long the ${what} takes to finish sliding after a flick, in seconds. It carries the flick's speed, so fast flicks finish sooner.`;
const flingHint = (what: string) =>
    `Release speed (px per second) above which the ${what} goes the way you flicked, however far it was dragged. Lower = easier to flick.`;

/** Mobile nav drawer: the slides, and when a released swipe opens it: a fling faster than
 * `flingVelocity` px/s goes its way, otherwise it opens if more than `openShare` is showing. */
export const drawer = tunable("Nav drawer", {
    openDuration: { value: 0.22, min: 0.1, max: 0.6, step: 0.01, hint: openHint("drawer") },
    closeDuration: { value: 0.18, min: 0.1, max: 0.6, step: 0.01, hint: closeHint("drawer") },
    releaseDuration: { value: 0.2, min: 0.1, max: 0.6, step: 0.01, hint: releaseHint("drawer") },
    flingVelocity: { value: 400, min: 50, max: 2000, step: 10, hint: flingHint("drawer") },
    openShare: {
        value: 0.2, min: 0.1, max: 0.8, step: 0.01,
        hint: "For a slow release: how much of the drawer has to be showing for it to stay open (0.2 = a fifth), otherwise it closes.",
    },
    edgeGuard: {
        value: 24, min: 0, max: 60, step: 1,
        hint: "Px at the left screen edge where a swipe never opens the drawer, left to the system's swipe-back.",
    },
    lockDistance: {
        value: 10, min: 4, max: 30, step: 1,
        hint: "How far (px) the finger moves before the swipe is judged sideways (drawer) or not (scroll).",
    },
    lockRatio: {
        value: 1.5, min: 1, max: 3, step: 0.1,
        hint: "Opening from the page: how much more sideways than vertical the swipe must be. Higher = diagonal scrolls never open it.",
    },
});

/** Bottom sheet (Overlay below `lg`): the slides, and when a released drag-down closes it: a fling
 * faster than `flingVelocity` px/s, or a slow release with more than `closeShare` of it pulled down. */
export const sheet = tunable("Sheet", {
    openDuration: { value: 0.28, min: 0.1, max: 0.6, step: 0.01, hint: openHint("sheet") },
    closeDuration: { value: 0.2, min: 0.1, max: 0.6, step: 0.01, hint: closeHint("sheet") },
    releaseDuration: { value: 0.22, min: 0.1, max: 0.6, step: 0.01, hint: releaseHint("sheet") },
    flingVelocity: { value: 300, min: 50, max: 2000, step: 10, hint: flingHint("sheet") },
    closeShare: {
        value: 0.3, min: 0.1, max: 0.8, step: 0.01,
        hint: "For a slow release: how far the sheet has to be pulled down to close (0.3 = 30% of its height), otherwise it springs back.",
    },
});

/** Toast swipe-to-dismiss (down on phones, right on desktop): a fling faster than `flingVelocity` px/s
 * goes its way, otherwise it leaves once `dismissShare` of it is dragged out. */
export const toast = tunable("Toast", {
    releaseDuration: { value: 0.22, min: 0.1, max: 0.6, step: 0.01, hint: releaseHint("toast") },
    flingVelocity: { value: 300, min: 50, max: 2000, step: 10, hint: flingHint("toast") },
    dismissShare: {
        value: 0.5, min: 0.1, max: 1, step: 0.05,
        hint: "For a slow release: how much of the toast has to be dragged out for it to go (0.5 = half its height or width), otherwise it springs back.",
    },
    resistance: {
        value: 16, min: 0, max: 60, step: 1,
        hint: "Dragging the wrong way: the most it moves (px) before stopping. 0 = it doesn't move at all.",
    },
});
export const toastSpring = (velocity = 0): Transition => spring(toast.releaseDuration, 0, velocity);

export type SlideTuning = Readonly<{ openDuration: number; closeDuration: number; releaseDuration: number }>;

/** Reduced motion: no slide, a quick fade. */
export const fadeDuration = 0.15;

/**
 * A panel's slide to open or closed. With no velocity (a tap, or a finger that rested before
 * lifting) it eases on `drawerEase`; a flick hands its speed to a spring instead. No bounce: the
 * panels are pinned to a screen edge, so an overshoot would open a gap.
 */
export function slideTransition(tuning: SlideTuning, toOpen: boolean, velocity = 0): Transition {
    if (reduceMotion()) return { duration: fadeDuration, ease: "easeOut" };
    if (velocity !== 0) return spring(tuning.releaseDuration, 0, velocity);
    return { duration: toOpen ? tuning.openDuration : tuning.closeDuration, ease: [...drawerEase] };
}

/** Sliding highlight (desktop nav): how fast the hover and active pills move, and the press shrink. */
export const highlight = tunable("Nav highlight", {
    duration: {
        value: 0.1, min: 0.05, max: 0.6, step: 0.01,
        hint: "Roughly how long the hover highlight and the current-page highlight take to slide to another row, in seconds.",
    },
    pressScale: {
        value: 0.97, min: 0.85, max: 1, step: 0.005,
        hint: "How small a row shrinks while the mouse button is held on it (1 = no shrink, 0.9 = 10% smaller).",
    },
    pressDuration: {
        value: 0.1, min: 0.03, max: 0.4, step: 0.01,
        hint: "How long the press shrink and the spring back on release take, in seconds.",
    },
});
export const highlightSpring = (): Transition => spring(highlight.duration, 0);
export const pressTransition = (): Transition =>
    reduceMotion() ? { duration: 0 } : { duration: highlight.pressDuration, ease: "easeOut" };

/** Toggle: the thumb squashes while pressed, then springs across on release and jiggles back to round. */
export const toggle = tunable("Toggle", {
    squashX: {
        value: 1.25, min: 0.6, max: 1.6, step: 0.01,
        hint: "Thumb width while held down, as a multiple of its normal size (1.25 = 25% wider).",
    },
    squashY: {
        value: 0.75, min: 0.4, max: 1.2, step: 0.01,
        hint: "Thumb height while held down, as a multiple of its normal size (0.75 = 25% flatter).",
    },
    stretch: {
        value: 0, min: 0, max: 14, step: 1,
        hint: "Extra px the thumb grows toward the middle while held (the first version did 6). Works on top of the squash.",
    },
    squeezeDuration: {
        value: 0.12, min: 0.03, max: 0.4, step: 0.01,
        hint: "How long the squash on press takes, in seconds.",
    },
    duration: {
        value: 0.25, min: 0.1, max: 1, step: 0.01,
        hint: "Roughly how long the thumb takes to slide across after release, in seconds.",
    },
    bounce: {
        value: 0.25, min: 0, max: 0.9, step: 0.01,
        hint: "How much the slide overshoots and swings back when it lands. 0 stops dead on target.",
    },
    jiggleDuration: {
        value: 0.1, min: 0.05, max: 1.5, step: 0.01,
        hint: "How long the thumb takes to wobble back to round after release, in seconds.",
    },
    jiggleBounce: {
        value: 0.1, min: 0, max: 0.9, step: 0.01,
        hint: "How jelly-like the wobble back to round is. 0 just un-squashes; high values wobble several times.",
    },
});
export const squeezeTransition = (): Transition =>
    reduceMotion() ? { duration: 0 } : { duration: toggle.squeezeDuration, ease: "easeOut" };
export const toggleReleaseTransition = (): Transition => {
    if (reduceMotion()) return { duration: 0 };
    const slide = spring(toggle.duration, toggle.bounce);
    const jiggle = spring(toggle.jiggleDuration, toggle.jiggleBounce);
    return { ...slide, scaleX: jiggle, scaleY: jiggle };
};

/** Icon swap (IconSwap): the old icon shrinks away, then the new one pops in with a spring. */
export const iconSwap = tunable("Icon swap", {
    shrinkDuration: {
        value: 0.08, min: 0.03, max: 0.4, step: 0.01,
        hint: "How long the old icon takes to shrink away, in seconds.",
    },
    overlap: {
        value: 0, min: 0, max: 1, step: 0.05,
        hint: "How much the new icon's pop overlaps the old one's shrink. 0 waits for the shrink to finish, 1 starts both together.",
    },
    popDuration: {
        value: 0.18, min: 0.1, max: 1, step: 0.01,
        hint: "Roughly how long the new icon takes to pop in, in seconds.",
    },
    popBounce: {
        value: 0.3, min: 0, max: 0.9, step: 0.01,
        hint: "How much the new icon overshoots past full size before settling. 0 grows in without a bump.",
    },
    rotate: {
        value: 0, min: -180, max: 180, step: 5,
        hint: "Degrees the icons turn as they swap: the old one turns this way as it shrinks, the new one turns in from the other side.",
    },
});
export const iconSwapOut = (): Transition =>
    reduceMotion() ? { duration: 0 } : { duration: iconSwap.shrinkDuration, ease: "easeOut" };
export const iconSwapIn = (): Transition =>
    reduceMotion()
        ? { duration: 0 }
        : { ...spring(iconSwap.popDuration, iconSwap.popBounce), delay: iconSwap.shrinkDuration * (1 - iconSwap.overlap) };

// Respect the OS reduced-motion setting for JS animations too (the CSS rule in style.css
// only clamps CSS transitions). Mounted once in App.vue.
export { MotionConfig } from "motion-v";
