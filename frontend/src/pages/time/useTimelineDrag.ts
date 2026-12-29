import { onScopeDispose, ref, watch } from "vue";
import type { TimeBlock, TimeKind } from "~/api/time/types";
import type { Ymd } from "~/utils/day";
import { drawn, fullRange, moved, resized, type Edge, type Range } from "./domain/drag";
import type { Span } from "./domain/timeDay";

/** Movement before a press becomes a drag; less is a click. */
const THRESHOLD_PX = 4;
/** Dragging this close to the window's top or bottom scrolls the page. */
const SCROLL_ZONE_PX = 48;
const SCROLL_PX_PER_FRAME = 10;

export type DragPreview = Range & { kind: TimeKind; /** Null while drawing a new block. */ block: TimeBlock | null };

type Drag = {
    kind: TimeKind;
    block: TimeBlock | null;
    /** Where the block would be with the pointer at `at` minutes. */
    rangeAt: (at: number) => Range | null;
    cursor: string;
};

/**
 * Mouse dragging on a vertical time scale: draw a new block, move one, or drag an edge. Touch is left
 * to scroll the page. `preview` is what to show in place of the dragged block.
 */
export function useTimelineDrag(options: {
    day: () => Ymd;
    /** The hours on screen, in minutes. */
    visible: () => Range;
    pxPerHour: number;
    spans: (kind: TimeKind) => Span[];
    onDrawn: (kind: TimeKind, range: Range) => void;
    onChanged: (block: TimeBlock, range: Range) => void;
}) {
    const preview = ref<DragPreview | null>(null);
    let stop: (() => void) | undefined;

    function begin(event: PointerEvent, drag: Drag, lane: HTMLElement) {
        if (event.button !== 0 || event.pointerType === "touch") return;
        stop?.();
        const startY = event.clientY;
        let y = startY;
        let active = false;
        let frame = 0;

        const update = () => {
            // Measured each time, since the page scrolls under the pointer.
            const at = options.visible().from + ((y - lane.getBoundingClientRect().top) / options.pxPerHour) * 60;
            const range = drag.rangeAt(at);
            const shown = preview.value;
            if (!range || (shown && shown.from === range.from && shown.to === range.to)) return;
            preview.value = { ...range, kind: drag.kind, block: drag.block };
        };
        const autoScroll = () => {
            const step = y < SCROLL_ZONE_PX ? -SCROLL_PX_PER_FRAME : y > window.innerHeight - SCROLL_ZONE_PX ? SCROLL_PX_PER_FRAME : 0;
            if (step) {
                window.scrollBy(0, step);
                update();
            }
            frame = requestAnimationFrame(autoScroll);
        };
        const onMove = (e: PointerEvent) => {
            if (e.pointerId !== event.pointerId) return;
            y = e.clientY;
            if (!active) {
                if (Math.abs(y - startY) < THRESHOLD_PX) return;
                active = true;
                document.documentElement.style.cursor = drag.cursor;
                frame = requestAnimationFrame(autoScroll);
            }
            update();
        };
        const finish = (commit: boolean) => {
            const range = preview.value;
            const dragged = active;
            stop?.();
            if (!dragged) return;
            if (!commit || !range) {
                preview.value = null;
                return;
            }
            if (!drag.block) {
                preview.value = null;
                options.onDrawn(drag.kind, { from: range.from, to: range.to });
                return;
            }
            const before = fullRange(drag.block, options.day());
            if (before.from === range.from && before.to === range.to) preview.value = null;
            // Else the preview stays until the saved position arrives (the watch below), so it doesn't jump back.
            else options.onChanged(drag.block, { from: range.from, to: range.to });
        };
        const onUp = (e: PointerEvent) => {
            if (e.pointerId !== event.pointerId) return;
            if (active) swallowClick();
            finish(true);
        };
        const onCancel = () => finish(false);
        const onKey = (e: KeyboardEvent) => {
            if (e.key !== "Escape" || !active) return;
            e.preventDefault();
            // The button is still down: letting go of it mustn't open the block.
            window.addEventListener("pointerup", swallowClick, { once: true });
            finish(false);
        };

        window.addEventListener("pointermove", onMove);
        window.addEventListener("pointerup", onUp);
        window.addEventListener("pointercancel", onCancel);
        window.addEventListener("blur", onCancel);
        window.addEventListener("keydown", onKey);
        stop = () => {
            stop = undefined;
            cancelAnimationFrame(frame);
            document.documentElement.style.cursor = "";
            window.removeEventListener("pointermove", onMove);
            window.removeEventListener("pointerup", onUp);
            window.removeEventListener("pointercancel", onCancel);
            window.removeEventListener("blur", onCancel);
            window.removeEventListener("keydown", onKey);
        };
    }

    const others = (kind: TimeKind, block: TimeBlock) => options.spans(kind).filter((s) => s.block.id !== block.id);

    function draw(event: PointerEvent, kind: TimeKind) {
        const lane = event.currentTarget as HTMLElement;
        const visible = options.visible();
        const anchor = visible.from + ((event.clientY - lane.getBoundingClientRect().top) / options.pxPerHour) * 60;
        const rangeAt = (at: number) => drawn(options.spans(kind), visible, anchor, at);
        begin(event, { kind, block: null, rangeAt, cursor: "ns-resize" }, lane);
    }

    /** From a block's own pointerdown; a press on its `[data-edge]` handle resizes. */
    function grab(event: PointerEvent, block: TimeBlock) {
        const target = event.currentTarget as HTMLElement;
        const lane = target.parentElement!;
        const visible = options.visible();
        const full = fullRange(block, options.day());
        const taken = others(block.kind, block);
        const edge = (event.target as HTMLElement).closest<HTMLElement>("[data-edge]")?.dataset.edge as Edge | undefined;
        if (edge) {
            begin(event, { kind: block.kind, block, rangeAt: (at) => resized(full, taken, visible, edge, at), cursor: "ns-resize" }, lane);
            return;
        }
        const pressedAt = visible.from + ((event.clientY - lane.getBoundingClientRect().top) / options.pxPerHour) * 60;
        const rangeAt = (at: number) => moved(full, taken, visible, full.from + at - pressedAt);
        begin(event, { kind: block.kind, block, rangeAt, cursor: "grabbing" }, lane);
    }

    watch(
        () => [options.spans("planned"), options.spans("actual")],
        () => {
            if (!stop) preview.value = null;
        },
    );
    onScopeDispose(() => stop?.());

    return { preview, draw, grab };
}

/** The browser sends a click after a drag that ends on the element it began on. */
function swallowClick() {
    const swallow = (e: MouseEvent) => {
        e.stopPropagation();
        e.preventDefault();
    };
    window.addEventListener("click", swallow, { capture: true, once: true });
    setTimeout(() => window.removeEventListener("click", swallow, { capture: true }));
}
