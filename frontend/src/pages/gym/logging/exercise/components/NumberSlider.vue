<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
const TICK_WIDTH_PX = 36;
const SYNC_FALLBACK_MS = 1000;
const COMMIT_AFTER_IDLE_MS = 150;
const DRAG_THRESHOLD_PX = 4;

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
const sidePadPx = ref(0);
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

const tickClass = (value: number, index: number) => {
    const marker = markerAt.value.get(index);
    if (marker) return [marker.textClass, marker.tickClass, "font-medium before:bottom-6.25 before:h-5 before:w-1"];
    return isMajorTick(value, index)
        ? "text-fg-subtle before:bottom-4.5 before:h-5.5 before:w-px before:bg-line-strong"
        : "before:bottom-4.5 before:h-3.5 before:w-px before:bg-line-strong";
};

const isMajorTick = (value: number, index: number) => {
    if (props.integerOnly) return index % 5 === 0;
    if (step.value >= 2.5) return value % 10 === 0;
    if (step.value < 1) return Number.isInteger(value);
    return index % 5 === 0;
};

type PlacedMarker = { index: number; label: string; value: string; tickClass: string; textClass: string };

const placedMarkers = computed(() =>
    props.markers
        .filter((m) => Number.isFinite(m.value) && m.value >= props.min && m.value <= props.max)
        .map((m): PlacedMarker => {
            const orange = m.color === "orange";
            return {
                index: valueToIndex(m.value),
                label: m.label?.trim() ?? "",
                value: formatValue(m.value),
                tickClass: orange ? "before:bg-warn" : "before:bg-success",
                textClass: orange ? "text-warn" : "text-success",
            };
        }),
);

// The first marker on a tick colours it.
const markerAt = computed(() => {
    const byIndex = new Map<number, PlacedMarker>();
    for (const m of placedMarkers.value) if (!byIndex.has(m.index)) byIndex.set(m.index, m);
    return byIndex;
});
// True from the first scroll event until the strip comes to rest (idle commit, scrollend or the end of
// our own scroll). Flips twice per gesture, so it costs nothing per frame.
const moving = ref(false);
// The centre line only breaks around a marker at rest: once the strip moves, the marker slides away.
const onMarker = computed(() => !moving.value && !dragging.value && markerAt.value.has(liveIndex.value));

const labelledMarkers = computed(() => placedMarkers.value.filter((m) => m.label));
const markersDescription = computed(() => labelledMarkers.value.map((m) => `${m.label} ${m.value}`).join(", "));
const descriptionId = `number-slider-markers-${Math.random().toString(36).slice(2)}`;

// A labelled marker scrolled out of view gets a pill at that edge. Follows liveIndex, which only changes
// per tick crossed, so this costs nothing per scroll frame.
const offscreenMarkers = computed(() => {
    const halfViewTicks = (sidePadPx.value + TICK_WIDTH_PX / 2) / TICK_WIDTH_PX;
    return {
        left: labelledMarkers.value.filter((m) => m.index < liveIndex.value - halfViewTicks),
        right: labelledMarkers.value.filter((m) => m.index > liveIndex.value + halfViewTicks),
    };
});
const edgePillEls = new Map<PlacedMarker, HTMLElement>();
const setEdgePill = (m: PlacedMarker) => (el: unknown) => {
    if (el instanceof HTMLElement) edgePillEls.set(m, el);
    else edgePillEls.delete(m);
};

let commitPending = false;
let idleTimer: ReturnType<typeof setTimeout> | undefined;

const commit = () => {
    moving.value = false;
    if (!commitPending) return;
    commitPending = false;
    clearTimeout(idleTimer);
    if (liveValue.value !== model.value) model.value = liveValue.value;
};

const commitWhenIdle = () => {
    commitPending = true;
    clearTimeout(idleTimer);
    idleTimer = setTimeout(commit, COMMIT_AFTER_IDLE_MS);
};

// While we scroll the strip ourselves, scroll events must not move the value: a smooth scroll passes
// through other ticks. The sync ends when the strip reaches its target, on `scrollend`, when the user
// grabs the strip, or after a fallback timeout.
let syncTarget: number | null = null;
let syncTimer: ReturnType<typeof setTimeout> | undefined;

const endSync = () => {
    moving.value = false;
    syncTarget = null;
    clearTimeout(syncTimer);
};

const indexAtScroll = (el: HTMLElement) => clampIndex(Math.round(el.scrollLeft / TICK_WIDTH_PX));

const scrollToIndex = (index: number, smooth = false) => {
    const el = scrollEl.value;
    if (!el) return;
    const target = Math.min(index * TICK_WIDTH_PX, Math.max(0, el.scrollWidth - el.clientWidth));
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
    const target = Math.min(liveIndex.value * TICK_WIDTH_PX, Math.max(0, el.scrollWidth - el.clientWidth));
    clearTimeout(syncTimer);
    syncTarget = target;
    el.style.overflowX = "hidden";
    el.scrollLeft = target;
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
    moving.value = true;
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
    if (!dragging.value) commit();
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

const onStripClick = (e: MouseEvent) => {
    if (swallowClick) {
        swallowClick = false;
        return;
    }
    const el = scrollEl.value;
    if (!el) return;
    // The edge pills sit under the scroller (pointer-events-none) so a swipe that starts on one still
    // moves the ruler; a tap on one jumps to its marker.
    const hit = [...edgePillEls].find(([, pill]) => {
        const r = pill.getBoundingClientRect();
        return e.clientX >= r.left - 8 && e.clientX <= r.right + 8 && e.clientY >= r.top - 8 && e.clientY <= r.bottom + 8;
    })?.[0];
    if (hit) return selectIndex(hit.index);
    const contentX = e.clientX - el.getBoundingClientRect().left + el.scrollLeft;
    selectIndex(clampIndex(Math.round((contentX - sidePadPx.value - TICK_WIDTH_PX / 2) / TICK_WIDTH_PX)));
};

// The scroller reaches past the tick band to the component's top and bottom edges, so a swipe that
// starts on the value or a marker label still moves the slider.
const updateLayout = () => {
    const root = rootEl.value;
    const band = bandEl.value;
    if (!root || !band) return;
    sidePadPx.value = Math.max(0, root.clientWidth / 2 - TICK_WIDTH_PX / 2);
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
    nextTick(showModelValue);
});

onUnmounted(() => {
    commit();
    document.removeEventListener("pointerdown", onPointerDownAnywhere, true);
    resizeObserver?.disconnect();
    clearTimeout(syncTimer);
    clearTimeout(idleTimer);
});

// A new side pad or range leaves the strip on a different tick than the model: re-pin it. The strip has
// `overflow-anchor: none` and the pads `transition-none`, or the browser shifts scrollLeft as the pad
// grows (the reduced-motion rule's 1ms transition did this on load) and snapping lands on a wrong tick.
watch([sidePadPx, () => props.min, () => props.max, () => props.step], () => nextTick(showModelValue));

watch(model, (value) => {
    if (commitPending || dragging.value || valueToIndex(value || 0) === liveIndex.value) return;
    nextTick(showModelValue);
});
</script>

<template>
    <div ref="rootEl" class="relative flex flex-col gap-3" data-no-drawer-swipe>
        <p v-if="!hideLabel" class="m-0 text-sm font-medium text-fg-muted" aria-hidden="true">{{ label }}</p>
        <p
            class="m-0 flex h-8 items-center justify-center text-display font-medium leading-none text-fg tabular-nums"
            aria-hidden="true"
        >
            <span class="inline-block min-w-[5ch] text-center">{{ displayValue }}</span>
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
                <!-- On a marker the line breaks around it (the marker is centred on the line, with a 2px gap each side). -->
                <template v-if="onMarker">
                    <div class="pointer-events-none absolute top-0 left-1/2 z-raised h-1.25 w-0.5 -translate-x-1/2 rounded-full bg-accent" />
                    <div class="pointer-events-none absolute bottom-4.5 left-1/2 z-raised h-1.25 w-0.5 -translate-x-1/2 rounded-full bg-accent" />
                </template>
                <div
                    v-else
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
                        :key="m.index + m.label"
                        :ref="setEdgePill(m)"
                        class="rounded-full border border-line bg-surface-2 px-2 py-0.5 text-2xs leading-none font-medium whitespace-nowrap tabular-nums"
                        :class="m.textClass"
                        >{{ side === "left" ? `‹ ${m.label} ${m.value}` : `${m.label} ${m.value} ›` }}</span
                    >
                </div>
                <div
                    ref="scrollEl"
                    class="absolute inset-x-0 cursor-pointer touch-pan-x touch-pan-y overflow-x-auto overflow-y-hidden overscroll-x-contain overscroll-y-none select-none [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
                    :class="dragging ? 'cursor-grabbing snap-none' : 'snap-x snap-mandatory'"
                    :style="{
                        overflowAnchor: 'none',
                        top: `${-reach.top}px`,
                        bottom: `${-reach.bottom}px`,
                        paddingTop: `${reach.top}px`,
                        paddingBottom: `${reach.bottom}px`,
                    }"
                    @scroll.passive="onScroll"
                    @scrollend="onScrollEnd"
                    @wheel.passive="endSync"
                    @touchstart.passive="endSync"
                    @pointerdown="onPointerDown"
                    @pointermove="onPointerMove"
                    @pointerup="onPointerUp"
                    @pointercancel="onPointerUp"
                    @click="onStripClick"
                >
                    <!-- v-memo: the ticks never depend on the value, so scrolling re-renders only the number. -->
                    <div v-memo="[tickValues, markerAt, sidePadPx]" class="flex h-full w-max">
                        <div class="shrink-0 transition-none" :style="{ width: `${sidePadPx}px` }" />
                        <span
                            v-for="(tick, index) in tickValues"
                            :key="index"
                            class="relative flex shrink-0 snap-center items-end justify-center text-2xs leading-3.5 tabular-nums before:absolute before:left-1/2 before:-translate-x-1/2 before:rounded-full"
                            :class="tickClass(tick, index)"
                            :style="{ width: `${TICK_WIDTH_PX}px` }"
                            >{{ markerAt.has(index) || isMajorTick(tick, index) ? formatValue(tick) : "" }}</span
                        >
                        <div class="shrink-0 transition-none" :style="{ width: `${sidePadPx}px` }" />
                    </div>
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
