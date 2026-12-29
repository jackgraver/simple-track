import { computed, onScopeDispose, shallowRef, watch } from "vue";
import type { TimeBlock } from "~/api/time/types";
import { daysBetween } from "~/utils/day";
import { drawn, fullRange, moved, pieces, resized, type Edge, type Range } from "./domain/drag";
import { wallTimeOn, type Lane } from "./domain/timeDay";

/** Movement before a press becomes a drag; less is a click. */
const THRESHOLD_PX = 4;
/** Dragging this close to the window's top or bottom scrolls the page. */
const SCROLL_ZONE_PX = 48;
const SCROLL_PX_PER_FRAME = 10;

/** `from` and `to` are on the lane's day. */
export type DragPreview = Range & { lane: Lane; /** Null while drawing a new block. */ block: TimeBlock | null };

/** A block being repeated on every day from its own (`source`) to `to`. */
type Repeat = { block: TimeBlock; source: Lane; to: Lane };

type Drag = {
    lane: Lane;
    block: TimeBlock | null;
    repeats?: boolean;
    /** Follows the pointer into the other lanes of its kind. */
    changesLane: boolean;
    /** Where the block would be with the pointer at `at` minutes. Null where it doesn't fit. */
    rangeAt: (at: number, lane: Lane) => Range | null;
    cursor: string;
};

/**
 * Mouse dragging on a vertical time scale: draw a new block, move one (between days too), drag its top
 * or bottom edge to resize, or a side edge to repeat it on other days. Lanes are siblings marked
 * `data-lane` with their key. Touch is left to scroll the page. `preview` is what to show in place of
 * the dragged block, `ghosts` what repeating it would add.
 */
export function useTimelineDrag(options: {
    lanes: () => Lane[];
    blocks: () => TimeBlock[];
    /** The hours on screen, in minutes. */
    visible: () => Range;
    pxPerHour: () => number;
    onDrawn: (lane: Lane, range: Range) => void;
    onChanged: (block: TimeBlock, lane: Lane, range: Range) => void;
    /** Settles once the new blocks are in `blocks`, or it failed. */
    onRepeated: (block: TimeBlock, byDays: number[]) => Promise<unknown>;
}) {
    const preview = shallowRef<DragPreview | null>(null);
    const repeat = shallowRef<Repeat | null>(null);
    let stop: (() => void) | undefined;

    const minutesAt = (y: number, lane: HTMLElement) =>
        options.visible().from + ((y - lane.getBoundingClientRect().top) / options.pxPerHour()) * 60;

    function nearestLane(x: number, el: HTMLElement, kind: Lane["kind"]): Lane | undefined {
        const distance = (lane: Lane) => {
            const rect = el.parentElement!.querySelector(`[data-lane="${lane.key}"]`)!.getBoundingClientRect();
            return Math.max(rect.left - x, x - rect.right, 0);
        };
        const near = options.lanes().filter((l) => l.kind === kind).map((lane) => ({ lane, away: distance(lane) }));
        return near.sort((a, b) => a.away - b.away)[0]?.lane;
    }

    /** `el` is the lane's element. */
    function begin(event: PointerEvent, drag: Drag, el: HTMLElement) {
        if (event.button !== 0 || event.pointerType === "touch") return;
        stop?.();
        const { clientX: startX, clientY: startY } = event;
        let [x, y] = [startX, startY];
        let active = false;
        let frame = 0;

        const update = () => {
            // Measured each time, since the page scrolls under the pointer.
            const lane = (drag.changesLane && nearestLane(x, el, drag.lane.kind)) || drag.lane;
            if (drag.repeats && drag.block) {
                if (repeat.value?.to.key !== lane.key) repeat.value = { block: drag.block, source: drag.lane, to: lane };
                return;
            }
            const range = drag.rangeAt(minutesAt(y, el), lane);
            const shown = preview.value;
            if (!range || (shown && shown.lane.key === lane.key && shown.from === range.from && shown.to === range.to)) return;
            preview.value = { ...range, lane, block: drag.block };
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
            [x, y] = [e.clientX, e.clientY];
            if (!active) {
                if (Math.hypot(x - startX, y - startY) < THRESHOLD_PX) return;
                active = true;
                document.documentElement.style.cursor = drag.cursor;
                frame = requestAnimationFrame(autoScroll);
            }
            update();
        };
        const finish = (commit: boolean) => {
            const shown = preview.value;
            const dragged = active;
            stop?.();
            if (!dragged) return;
            if (drag.repeats) {
                void finishRepeat(commit);
                return;
            }
            if (!commit || !shown) {
                preview.value = null;
                return;
            }
            const range = { from: shown.from, to: shown.to };
            if (!drag.block) {
                preview.value = null;
                options.onDrawn(drag.lane, range);
                return;
            }
            const { starts_at, ends_at } = drag.block;
            if (starts_at === wallTimeOn(shown.lane.day, range.from) && ends_at === wallTimeOn(shown.lane.day, range.to)) preview.value = null;
            // Else the preview stays until the saved position arrives (the watch below), so it doesn't jump back.
            else options.onChanged(drag.block, shown.lane, range);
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

    const repeatLanes = computed(() => {
        const r = repeat.value;
        if (!r) return [];
        const lanes = options.lanes().filter((l) => l.kind === r.source.kind);
        const [a, b] = [r.source, r.to].map((lane) => lanes.findIndex((l) => l.key === lane.key)).sort((x, y) => x - y);
        return lanes.slice(a, b! + 1).filter((l) => l.key !== r.source.key);
    });
    const ghosts = computed(() =>
        repeatLanes.value.flatMap((lane) => {
            const { block, source } = repeat.value!;
            return pieces(fullRange(block, source.day), taken(lane)).map((p) => ({
                ...block,
                starts_at: wallTimeOn(lane.day, p.from),
                ends_at: wallTimeOn(lane.day, p.to),
            }));
        }),
    );

    async function finishRepeat(commit: boolean) {
        const done = repeat.value;
        const byDays = done ? repeatLanes.value.map((l) => daysBetween(done.source.day, l.day)) : [];
        // The ghosts stay until the new blocks replace them.
        if (commit && done && byDays.length) await options.onRepeated(done.block, byDays);
        if (repeat.value === done) repeat.value = null;
    }

    const taken = (lane: Lane, except?: TimeBlock) =>
        options.blocks().filter((b) => b.kind === lane.kind && b.id !== except?.id).map((b) => fullRange(b, lane.day));

    function draw(event: PointerEvent, lane: Lane) {
        const el = event.currentTarget as HTMLElement;
        const anchor = minutesAt(event.clientY, el);
        const rangeAt = (at: number) => drawn(taken(lane), options.visible(), anchor, at);
        begin(event, { lane, block: null, changesLane: false, rangeAt, cursor: "ns-resize" }, el);
    }

    /** From a block's own pointerdown; a press on its `[data-edge]` handle resizes. */
    function grab(event: PointerEvent, lane: Lane, block: TimeBlock) {
        const el = (event.currentTarget as HTMLElement).parentElement!;
        const full = fullRange(block, lane.day);
        const edge = (event.target as HTMLElement).closest<HTMLElement>("[data-edge]")?.dataset.edge as Edge | "side" | undefined;
        if (edge === "side") {
            begin(event, { lane, block, repeats: true, changesLane: true, rangeAt: () => full, cursor: "ew-resize" }, el);
            return;
        }
        if (edge) {
            const rangeAt = (at: number) => resized(full, taken(lane, block), options.visible(), edge, at);
            begin(event, { lane, block, changesLane: false, rangeAt, cursor: "ns-resize" }, el);
            return;
        }
        const pressedAt = minutesAt(event.clientY, el);
        const rangeAt = (at: number, on: Lane) => moved(full, taken(on, block), options.visible(), full.from + at - pressedAt);
        begin(event, { lane, block, changesLane: true, rangeAt, cursor: "grabbing" }, el);
    }

    watch(options.blocks, () => {
        if (stop) return;
        preview.value = null;
        repeat.value = null;
    });
    onScopeDispose(() => stop?.());

    return { preview, ghosts, draw, grab };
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
