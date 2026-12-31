<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, useId, watch } from "vue";
import NumberSliderRuler, { TICK_WIDTH_PX, type RulerTick } from "./NumberSliderRuler.vue";
const SYNC_FALLBACK_MS = 1000;
const COMMIT_AFTER_IDLE_MS = 150;
const DRAG_THRESHOLD_PX = 4;
const TAP_SLOP_PX = 12;

export type NumberSliderMarker = {
    value: number;
    label?: string;
    color?: "green" | "orange";
};

const props = withDefaults(
    defineProps<{
        label: string;
        hideLabel?: boolean;
        hint?: string;
        error?: string;
        step?: number;
        min?: number;
        max?: number;
        integerOnly?: boolean;
        markers?: NumberSliderMarker[];
    }>(),
    { hideLabel: false, step: 1, min: 0, max: 100, integerOnly: false, markers: () => [] },
);

const model = defineModel<number>({ required: true });

const rootEl = ref<HTMLElement | null>(null);
const bandEl = ref<HTMLElement | null>(null);
const scrollEl = ref<HTMLElement | null>(null);
const viewWidth = ref(0);
const reach = ref({ top: 0, bottom: 0 });
const dragging = ref(false);

const step = computed(() => (props.step > 0 ? props.step : 1));

const tickValues = computed(() => {
    const count = Math.max(0, Math.round((props.max - props.min) / step.value));
    return Array.from({ length: count + 1 }, (_, i) => {
        const raw = props.min + i * step.value;
        return props.integerOnly ? Math.round(raw) : Math.round(raw * 100) / 100;
    });
});

const clampIndex = (index: number) => Math.min(Math.max(index, 0), tickValues.value.length - 1);
const valueToIndex = (value: number) => clampIndex(Math.round((value - props.min) / step.value));

// The tick under the centre line. It runs ahead of the model while the strip scrolls; the model
// catches up once the scroll settles, or on a tap elsewhere (see onPointerDownAnywhere).
const liveIndex = ref(valueToIndex(model.value || 0));
const liveValue = computed(() => tickValues.value[liveIndex.value] ?? props.min);

const formatValue = (n: number) => {
    if (props.integerOnly || Number.isInteger(n)) return String(Math.round(n));
    const s = n.toFixed(1);
    return s.endsWith(".0") ? s.slice(0, -2) : s;
};

const displayValue = computed(() => {
    const value = model.value || 0;
    return formatValue(valueToIndex(value) === liveIndex.value ? value : liveValue.value);
});

const isMajorTick = (value: number, index: number) => {
    if (props.integerOnly) return index % 5 === 0;
    if (step.value >= 2.5) return value % 10 === 0;
    if (step.value < 1) return Number.isInteger(value);
    return index % 5 === 0;
};

const MARKER_COLORS = {
    green: { text: "text-success", tick: "before:bg-success", from: "before:from-success", to: "before:to-success" },
    orange: { text: "text-warn", tick: "before:bg-warn", from: "before:from-warn", to: "before:to-warn" },
};
const MARKER_CLASS = "font-medium before:bottom-6.25 before:h-5 before:w-1";
const SHARED_MARKER_CLASS = `${MARKER_CLASS} before:bg-linear-to-b before:from-50% before:to-50%`;

type MarkerLabel = { text: string; textClass: string };
type MarkedTick = { index: number; labels: MarkerLabel[]; value: string; textClass: string; tickClass: string };

const visibleMarkers = computed(() =>
    props.markers.filter((m) => Number.isFinite(m.value) && m.value >= props.min && m.value <= props.max),
);

const markedTicks = computed((): MarkedTick[] => {
    const markersByIndex = new Map<number, NumberSliderMarker[]>();
    for (const m of visibleMarkers.value) {
        const index = valueToIndex(m.value);
        markersByIndex.set(index, [...(markersByIndex.get(index) ?? []), m]);
    }
    return [...markersByIndex].map(([index, markers]) => {
        const [first, second] = [...new Set(markers.map((m) => m.color ?? "green"))].map((c) => MARKER_COLORS[c]);
        return {
            index,
            labels: markers
                .map((m) => ({ text: m.label?.trim() ?? "", textClass: MARKER_COLORS[m.color ?? "green"].text }))
                .filter((l) => l.text),
            value: formatValue(tickValues.value[index]),
            textClass: second ? "text-fg" : first.text,
            tickClass: second ? `${SHARED_MARKER_CLASS} ${first.from} ${second.to}` : `${MARKER_CLASS} ${first.tick}`,
        };
    });
});
const currentLabels = computed(() => markedTicks.value.find((m) => m.index === liveIndex.value)?.labels ?? []);

const rulerTicks = computed((): RulerTick[] => {
    const markedAt = new Map(markedTicks.value.map((m) => [m.index, m]));
    return tickValues.value.map((value, index) => {
        const marked = markedAt.get(index);
        if (marked) return { text: formatValue(value), class: [marked.textClass, marked.tickClass] };
        return isMajorTick(value, index)
            ? { text: formatValue(value), class: "text-fg-subtle before:bottom-4.5 before:h-6 before:w-px before:bg-line-strong" }
            : { text: "", class: "before:bottom-4.5 before:h-4 before:w-px before:bg-line-strong" };
    });
});

const markersDescription = computed(() =>
    visibleMarkers.value
        .filter((m) => m.label?.trim())
        .map((m) => `${m.label?.trim()} ${formatValue(m.value)}`)
        .join(", "),
);
const descriptionId = useId();

// A labelled marker scrolled out of view gets a pill at that edge. Follows liveIndex, which only changes
// per tick crossed, so this costs nothing per scroll frame.
const offscreenMarkers = computed(() => {
    const halfViewTicks = viewWidth.value / 2 / TICK_WIDTH_PX;
    const labelled = markedTicks.value.filter((m) => m.labels.length > 0);
    return {
        left: labelled.filter((m) => m.index < liveIndex.value - halfViewTicks),
        right: labelled.filter((m) => m.index > liveIndex.value + halfViewTicks),
    };
});

const pillText = (m: MarkedTick) => `${m.labels.map((l) => l.text).join(" · ")} ${m.value}`;

let commitPending = false;
let fingerDown = false;
let idleTimer: ReturnType<typeof setTimeout> | undefined;

const commit = () => {
    if (!commitPending) return;
    commitPending = false;
    clearTimeout(idleTimer);
    if (liveValue.value !== model.value) model.value = liveValue.value;
};

// iOS may not fire `scrollend`, so a pause in scroll events commits; a finger that rests on the strip
// mid-swipe is not a pause.
const commitWhenIdle = () => {
    commitPending = true;
    clearTimeout(idleTimer);
    idleTimer = setTimeout(() => {
        if (!fingerDown) commit();
    }, COMMIT_AFTER_IDLE_MS);
};

// While we scroll the strip ourselves, scroll events must not move the value: a smooth scroll passes
// through other ticks. The sync ends when the strip reaches its target, on `scrollend`, when the user
// grabs the strip, or after a fallback timeout.
let syncTarget: number | null = null;
let syncTimer: ReturnType<typeof setTimeout> | undefined;

const endSync = () => {
    syncTarget = null;
    clearTimeout(syncTimer);
};

const onTouchStart = () => {
    fingerDown = true;
    endSync();
};

const onTouchEnd = (e: TouchEvent) => {
    fingerDown = e.touches.length > 0;
    if (!fingerDown && commitPending) commitWhenIdle();
};

// The centre line sits over tick i at scrollLeft i * TICK_WIDTH_PX, whatever the strip's width.
const scrollLeftFor = (el: HTMLElement, index: number) =>
    Math.min(index * TICK_WIDTH_PX, Math.max(0, el.scrollWidth - el.clientWidth));
const indexAtScroll = (el: HTMLElement) => clampIndex(Math.round(el.scrollLeft / TICK_WIDTH_PX));

const scrollToIndex = (index: number, smooth = false) => {
    const el = scrollEl.value;
    if (!el) return;
    const target = scrollLeftFor(el, index);
    if (Math.abs(el.scrollLeft - target) < 1) return;
    clearTimeout(syncTimer);
    syncTarget = target;
    el.scrollTo({ left: target, behavior: smooth ? "smooth" : "instant" });
    if (smooth) syncTimer = setTimeout(endSync, SYNC_FALLBACK_MS);
    else requestAnimationFrame(endSync);
};

// A tap elsewhere (Log) while the strip still glides would save the shown tick while the strip went on
// to snap to another. Stop it on the shown tick first. iOS ignores a scrollLeft write during momentum
// unless scrolling is briefly switched off.
const onPointerDownAnywhere = (e: PointerEvent) => {
    const el = scrollEl.value;
    if (!commitPending || !el || el.contains(e.target as Node)) return;
    clearTimeout(syncTimer);
    syncTarget = scrollLeftFor(el, liveIndex.value);
    el.style.overflowX = "hidden";
    el.scrollLeft = syncTarget;
    requestAnimationFrame(() => {
        el.style.overflowX = "";
        endSync();
    });
    commit();
};

const selectIndex = (index: number) => {
    liveIndex.value = index;
    commitPending = true;
    commit();
    scrollToIndex(index, true);
};

const onScroll = () => {
    const el = scrollEl.value;
    if (!el) return;
    if (syncTarget !== null) {
        if (Math.abs(el.scrollLeft - syncTarget) < 1) endSync();
        return;
    }
    if (dragging.value) return;
    const index = indexAtScroll(el);
    if (index !== liveIndex.value) liveIndex.value = index;
    commitWhenIdle();
};

const onScrollEnd = () => {
    endSync();
    if (!dragging.value && !fingerDown) commit();
};

const onRangeInput = (e: Event) => {
    selectIndex(valueToIndex(Number((e.target as HTMLInputElement).value)));
};

// Mouse only: touch and trackpads scroll the strip natively. Snapping is off while dragging, or every
// scrollLeft write would snap back to the nearest tick.
let drag: { startX: number; startLeft: number; moved: boolean } | null = null;
let swallowClick = false;

const onPointerDown = (e: PointerEvent) => {
    endSync();
    const el = scrollEl.value;
    if (!el || e.pointerType !== "mouse" || e.button !== 0) return;
    drag = { startX: e.clientX, startLeft: el.scrollLeft, moved: false };
    el.setPointerCapture(e.pointerId);
};

const onPointerMove = (e: PointerEvent) => {
    const el = scrollEl.value;
    if (!el || !drag) return;
    const dx = e.clientX - drag.startX;
    if (!drag.moved && Math.abs(dx) < DRAG_THRESHOLD_PX) return;
    drag.moved = true;
    dragging.value = true;
    el.scrollLeft = drag.startLeft - dx;
    liveIndex.value = indexAtScroll(el);
};

const onPointerUp = () => {
    const el = scrollEl.value;
    const moved = drag?.moved ?? false;
    drag = null;
    if (!el || !moved) return;
    swallowClick = true;
    dragging.value = false;
    selectIndex(indexAtScroll(el));
};

const withinSlop = (r: DOMRect, x: number, y: number) =>
    x >= r.left - TAP_SLOP_PX && x <= r.right + TAP_SLOP_PX && y >= r.top - TAP_SLOP_PX && y <= r.bottom + TAP_SLOP_PX;

// The strip covers the whole slider so a swipe can start anywhere on it, but only a tap on the ruler
// or an edge pill (which sit under the strip) picks a value.
const onStripClick = (e: MouseEvent) => {
    if (swallowClick) {
        swallowClick = false;
        return;
    }
    const el = scrollEl.value;
    const band = bandEl.value;
    if (!el || !band) return;
    const pill = [...band.querySelectorAll<HTMLElement>("[data-marker-index]")].find((p) =>
        withinSlop(p.getBoundingClientRect(), e.clientX, e.clientY),
    );
    if (pill) return selectIndex(Number(pill.dataset.markerIndex));
    if (!withinSlop(band.getBoundingClientRect(), e.clientX, e.clientY)) return;
    const centreOffset = e.clientX - el.getBoundingClientRect().left - el.clientWidth / 2;
    selectIndex(clampIndex(Math.round((el.scrollLeft + centreOffset) / TICK_WIDTH_PX)));
};

// The scroller reaches past the tick band to the component's top and bottom edges, so a swipe that
// starts on the value or the hint still moves the slider.
const updateLayout = () => {
    const root = rootEl.value;
    const band = bandEl.value;
    if (!root || !band) return;
    viewWidth.value = band.clientWidth;
    const top = band.offsetTop;
    const bottom = Math.max(0, root.clientHeight - top - band.offsetHeight);
    if (top !== reach.value.top || bottom !== reach.value.bottom) reach.value = { top, bottom };
};

const showModelValue = () => {
    liveIndex.value = valueToIndex(model.value || 0);
    scrollToIndex(liveIndex.value);
};

let resizeObserver: ResizeObserver | null = null;

onMounted(() => {
    updateLayout();
    if (typeof ResizeObserver !== "undefined" && rootEl.value) {
        resizeObserver = new ResizeObserver(updateLayout);
        resizeObserver.observe(rootEl.value);
    }
    document.addEventListener("pointerdown", onPointerDownAnywhere, true);
    showModelValue();
});

onUnmounted(() => {
    commit();
    document.removeEventListener("pointerdown", onPointerDownAnywhere, true);
    resizeObserver?.disconnect();
    clearTimeout(syncTimer);
    clearTimeout(idleTimer);
});

// A new range puts the model on a different tick index: re-pin the strip (after the ruler re-renders).
watch([() => props.min, () => props.max, step], showModelValue, { flush: "post" });

watch(
    model,
    (value) => {
        if (commitPending || dragging.value || valueToIndex(value || 0) === liveIndex.value) return;
        showModelValue();
    },
    { flush: "post" },
);
</script>

<template>
    <div ref="rootEl" class="relative flex flex-col gap-3" data-no-drawer-swipe>
        <p v-if="!hideLabel" class="m-0 text-sm font-medium text-fg-muted" aria-hidden="true">{{ label }}</p>
        <p
            class="relative m-0 flex h-8 items-center justify-center text-display font-medium leading-none text-fg tabular-nums"
            aria-hidden="true"
        >
            <span class="inline-block min-w-[5ch] text-center">{{ displayValue }}</span>
            <span class="absolute inset-y-0 right-0 flex flex-col items-end justify-center text-xs leading-4 font-medium">
                <span v-for="l in currentLabels" :key="l.text" :class="l.textClass">{{ l.text }}</span>
            </span>
        </p>
        <!-- eslint-disable-next-line vue/no-restricted-html-elements -- the slider's accessible control under the drawn ruler -->
        <input
            type="range"
            class="peer sr-only"
            :aria-label="label"
            :aria-valuetext="displayValue"
            :aria-describedby="markersDescription ? descriptionId : undefined"
            :min="tickValues[0]"
            :max="tickValues[tickValues.length - 1]"
            :step="step"
            :value="liveValue"
            @input="onRangeInput"
        />
        <div
            class="rounded-control peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent"
            aria-hidden="true"
        >
            <div ref="bandEl" class="relative h-13">
                <div
                    class="pointer-events-none absolute top-0 bottom-4.5 left-1/2 z-raised w-0.5 -translate-x-1/2 rounded-full bg-accent"
                />
                <div
                    v-for="side in ['left', 'right'] as const"
                    :key="side"
                    class="pointer-events-none absolute -top-1.5 z-raised flex -translate-y-1/2 gap-1"
                    :class="side === 'left' ? 'left-0' : 'right-0'"
                >
                    <span
                        v-for="m in offscreenMarkers[side]"
                        :key="m.index"
                        :data-marker-index="m.index"
                        class="rounded-full border border-line bg-surface-2 px-2 py-0.5 text-2xs leading-none font-medium whitespace-nowrap tabular-nums"
                        :class="m.textClass"
                        >{{ side === "left" ? `‹ ${pillText(m)}` : `${pillText(m)} ›` }}</span
                    >
                </div>
                <div
                    ref="scrollEl"
                    tabindex="-1"
                    class="absolute inset-x-0 cursor-pointer touch-pan-x touch-pan-y overflow-x-auto overflow-y-hidden overscroll-x-contain overscroll-y-none select-none [overflow-anchor:none] [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
                    :class="dragging ? 'cursor-grabbing snap-none' : 'snap-x snap-mandatory'"
                    :style="{
                        top: `${-reach.top}px`,
                        bottom: `${-reach.bottom}px`,
                        paddingTop: `${reach.top}px`,
                        paddingBottom: `${reach.bottom}px`,
                    }"
                    @scroll.passive="onScroll"
                    @scrollend="onScrollEnd"
                    @wheel.passive="endSync"
                    @touchstart.passive="onTouchStart"
                    @touchend.passive="onTouchEnd"
                    @touchcancel.passive="onTouchEnd"
                    @pointerdown="onPointerDown"
                    @pointermove="onPointerMove"
                    @pointerup="onPointerUp"
                    @pointercancel="onPointerUp"
                    @click="onStripClick"
                >
                    <NumberSliderRuler :ticks="rulerTicks" />
                </div>
            </div>
        </div>
        <span v-if="markersDescription" :id="descriptionId" class="sr-only">{{ markersDescription }}</span>
        <p
            v-if="hint !== undefined"
            class="m-0 -mt-1 min-h-5 text-xs leading-tight text-warn"
            :class="{ invisible: !hint.trim() }"
            :aria-hidden="!hint.trim()"
        >
            {{ hint.trim() || " " }}
        </p>
        <p v-if="error" class="m-0 text-sm leading-snug text-danger">{{ error }}</p>
    </div>
</template>
