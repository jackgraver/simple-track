/** The subset of an element the check reads, so it can be tested without a DOM. */
export type SwipeTarget = {
    tagName: string;
    parentElement: SwipeTarget | null;
    scrollWidth: number;
    clientWidth: number;
    isContentEditable?: boolean;
    hasAttribute(name: string): boolean;
};

export type StyleOf = (el: SwipeTarget) => { overflowX: string; touchAction: string };

const FORM_FIELDS = new Set(["INPUT", "TEXTAREA", "SELECT"]);

/**
 * Whether something under the finger already handles horizontal swipes, so a right swipe there
 * must not open the nav drawer: an opt-out (`data-no-drawer-swipe`), a form field (caret, range
 * thumb), a horizontal scroller, or an element that set its own `touch-action` (motion drags,
 * sliders, toasts).
 */
export function ownsHorizontalSwipe(target: SwipeTarget | null, styleOf: StyleOf): boolean {
    for (let el = target; el; el = el.parentElement) {
        if (el.hasAttribute("data-no-drawer-swipe")) return true;
        if (FORM_FIELDS.has(el.tagName) || el.isContentEditable) return true;
        const { overflowX, touchAction } = styleOf(el);
        if (touchAction !== "auto" && touchAction !== "manipulation") return true;
        if ((overflowX === "auto" || overflowX === "scroll") && el.scrollWidth > el.clientWidth) return true;
    }
    return false;
}

export type Lock = "wait" | "horizontal" | "other";

/** Once the finger has moved `distance` px: horizontal only if `dx` beats `dy` by `ratio`. */
export function lockAxis(dx: number, dy: number, distance: number, ratio: number): Lock {
    if (Math.hypot(dx, dy) < distance) return "wait";
    return Math.abs(dx) > ratio * Math.abs(dy) ? "horizontal" : "other";
}
