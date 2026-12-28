import { ref, watch, type Ref } from "vue";
import { reduceMotion } from "~/shared/ui/motion";

const SLIDE = { duration: 200, easing: "cubic-bezier(0, 0, 0.2, 1)" };

/**
 * Folds every step of a `Sortable` list to one line while one is held, so a tall step moves through a
 * short list. `hold` goes on each `SortableItem`'s `held` event.
 *
 * The held step's heading must not move on screen when the list folds or opens, or it would jump away
 * from the finger. Folding pads the list instead of scrolling, which works at the top of the page too.
 */
export function useFoldWhileDragging(list: Readonly<Ref<HTMLElement | null>>) {
    const folded = ref(false);
    let heldHandle: HTMLElement | null | undefined;
    let topsBefore = new Map<HTMLElement, number>();
    let heightBefore = 0;

    const handles = () => [...(list.value?.querySelectorAll<HTMLElement>(":scope > :not([data-dnd-placeholder]) [data-step-handle]") ?? [])];
    const topOf = (el: HTMLElement) => el.getBoundingClientRect().top;

    function hold(held: boolean, step: HTMLElement | null) {
        heldHandle = step?.querySelector<HTMLElement>("[data-step-handle]");
        topsBefore = new Map(handles().map((el) => [el, topOf(el)]));
        heightBefore = list.value?.offsetHeight ?? 0;
        folded.value = held;
    }

    // Post-flush, so it runs on the folded layout but before dnd-kit measures it.
    watch(
        folded,
        (isFolded) => {
            const el = list.value;
            if (!el || !heldHandle) return;
            // Under reduced motion style.css gives every change a 1ms transition: too late for dnd-kit's measuring.
            el.style.transitionProperty = "none";
            el.style.paddingTop = "";
            el.style.minHeight = isFolded ? `${heightBefore}px` : "";
            const drift = topOf(heldHandle) - (topsBefore.get(heldHandle) ?? 0);
            if (isFolded) {
                el.style.paddingTop = `${Math.max(0, -drift)}px`;
                // Leave no empty page below, or auto-scroll runs into it and takes the short list off screen.
                const page = document.documentElement;
                const unscrolled = Math.max(0, page.scrollHeight - page.clientHeight - window.scrollY);
                el.style.minHeight = `${heightBefore - unscrolled}px`;
            }
            else window.scrollBy({ top: drift, behavior: "instant" });
            if (!reduceMotion()) slideFromBefore(isFolded);
        },
        { flush: "post" },
    );

    function slideFromBefore(isFolded: boolean) {
        for (const [handle, before] of topsBefore) {
            const offset = before - topOf(handle);
            if (Math.abs(offset) >= 1) handle.animate({ translate: [`0 ${offset}px`, "0 0"] }, SLIDE);
        }
        if (isFolded) return;
        for (const content of list.value?.querySelectorAll("[data-step-content]") ?? []) content.animate({ opacity: [0, 1] }, SLIDE);
    }

    return { folded, hold };
}
