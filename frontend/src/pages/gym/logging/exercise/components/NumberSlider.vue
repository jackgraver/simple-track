<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";

const TICK_WIDTH_PX = 44;
const SYNC_FALLBACK_MS = 1000;

export type NumberSliderMarker = {
    value: number;
    label?: string;
    color?: "green" | "orange";
    labelPosition?: "top" | "bottom";
};

const props = withDefaults(
    defineProps<{
        label?: string;
        hint?: string;
        error?: string;
        step?: number;
        min?: number;
        max?: number;
        integerOnly?: boolean;
        markers?: NumberSliderMarker[];
    }>(),
    { label: "", step: 1, min: 0, max: 100, integerOnly: false, markers: () => [] },
);

const model = defineModel<number>({ required: true });

const rootEl = ref<HTMLElement | null>(null);
const bandEl = ref<HTMLElement | null>(null);
const scrollEl = ref<HTMLElement | null>(null);
const sidePadPx = ref(0);
const reach = ref({ top: 0, bottom: 0 });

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
const currentIndex = computed(() => valueToIndex(model.value || 0));

const formatValue = (n: number) => {
    if (props.integerOnly || Number.isInteger(n)) return String(Math.round(n));
    const s = n.toFixed(1);
    return s.endsWith(".0") ? s.slice(0, -2) : s;
};

const isMajorTick = (value: number, index: number) => {
    if (props.integerOnly) return index % 5 === 0;
    if (step.value >= 2.5) return value % 10 === 0;
    if (step.value < 1) return Number.isInteger(value);
    return index % 5 === 0;
};

const tickLineClass = (value: number, index: number) => {
    if (index === currentIndex.value) return "h-8 bg-accent";
    return isMajorTick(value, index) ? "h-5 bg-line-strong" : "h-3 bg-line-strong";
};

type PlacedMarker = { label: string; top: boolean; lineClass: string; textClass: string };

const markersByIndex = computed(() => {
    const byIndex = new Map<number, PlacedMarker[]>();
    for (const marker of props.markers) {
        if (!Number.isFinite(marker.value) || marker.value < props.min || marker.value > props.max) continue;
        const orange = marker.color === "orange";
        const index = valueToIndex(marker.value);
        const placed: PlacedMarker = {
            label: marker.label?.trim() ?? "",
            top: (marker.labelPosition ?? "top") === "top",
            lineClass: orange ? "bg-warn" : "bg-success",
            textClass: orange ? "text-warn" : "text-success",
        };
        byIndex.set(index, [...(byIndex.get(index) ?? []), placed]);
    }
    return byIndex;
});

const placedMarkers = computed(() => [...markersByIndex.value.values()].flat());
const hasTopMarkerLabel = computed(() => placedMarkers.value.some((m) => m.label && m.top));
const hasBottomMarkerLabel = computed(() => placedMarkers.value.some((m) => m.label && !m.top));

// While we scroll the strip ourselves, scroll events must not write the value: a smooth scroll passes
// through other ticks. The sync ends when the strip reaches its target, on `scrollend`, when the user
// grabs the strip, or after a fallback timeout.
let syncTarget: number | null = null;
let syncTimer: ReturnType<typeof setTimeout> | undefined;

const endSync = () => {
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

const showModelValue = () => scrollToIndex(currentIndex.value);

const commitIndex = (index: number) => {
    const next = tickValues.value[index] ?? props.min;
    if (next !== model.value) model.value = next;
};

const onScroll = () => {
    const el = scrollEl.value;
    if (!el) return;
    if (syncTarget === null) commitIndex(indexAtScroll(el));
    else if (Math.abs(el.scrollLeft - syncTarget) < 1) endSync();
};

const selectIndex = (index: number) => {
    scrollToIndex(index, true);
    commitIndex(index);
};

const KEY_STEPS: Record<string, (index: number) => number> = {
    ArrowLeft: (i) => i - 1,
    ArrowRight: (i) => i + 1,
    PageDown: (i) => i - 5,
    PageUp: (i) => i + 5,
    Home: () => 0,
    End: () => tickValues.value.length - 1,
};

const onKeydown = (e: KeyboardEvent) => {
    const move = KEY_STEPS[e.key];
    if (!move) return;
    e.preventDefault();
    const index = clampIndex(move(currentIndex.value));
    selectIndex(index);
    nextTick(() => scrollEl.value?.querySelectorAll("button")[index]?.focus({ preventScroll: true }));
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

let resizeObserver: ResizeObserver | null = null;

onMounted(() => {
    updateLayout();
    if (typeof ResizeObserver !== "undefined" && rootEl.value) {
        resizeObserver = new ResizeObserver(updateLayout);
        resizeObserver.observe(rootEl.value);
    }
    nextTick(showModelValue);
});

onUnmounted(() => {
    resizeObserver?.disconnect();
    clearTimeout(syncTimer);
});

// A new side pad or range leaves the strip on a different tick than the model: re-pin it. The strip has
// `overflow-anchor: none` and the pads `transition-none`, or the browser shifts scrollLeft as the pad
// grows (the reduced-motion rule's 1ms transition did this on load) and snapping writes a wrong value.
watch([sidePadPx, () => props.min, () => props.max, () => props.step], () => nextTick(showModelValue));

watch(model, () => {
    if (syncTarget !== null) return;
    nextTick(() => {
        const el = scrollEl.value;
        if (el && indexAtScroll(el) !== currentIndex.value) showModelValue();
    });
});
</script>

<template>
    <div
        ref="rootEl"
        class="relative flex flex-col gap-3"
        role="group"
        :aria-label="label || undefined"
        data-no-drawer-swipe
    >
        <p v-if="label.trim()" class="m-0 text-sm font-medium text-fg-muted">{{ label }}</p>
        <p class="m-0 flex h-8 items-center justify-center text-display font-medium leading-none text-fg tabular-nums">
            <span class="inline-block min-w-[5ch] text-center">{{ formatValue(model || 0) }}</span>
        </p>
        <div :class="[hasTopMarkerLabel ? 'pt-4' : '', hasBottomMarkerLabel ? 'pb-4' : '']">
            <div ref="bandEl" class="relative h-13">
                <div
                    class="pointer-events-none absolute inset-y-0 left-1/2 z-raised w-0.5 -translate-x-1/2 rounded-full bg-accent"
                    aria-hidden="true"
                />
                <div
                    ref="scrollEl"
                    class="absolute inset-x-0 flex touch-pan-x touch-pan-y overflow-x-auto overflow-y-hidden overscroll-x-contain overscroll-y-none [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
                    :style="{
                        scrollSnapType: 'x mandatory',
                        overflowAnchor: 'none',
                        top: `${-reach.top}px`,
                        bottom: `${-reach.bottom}px`,
                        paddingTop: `${reach.top}px`,
                        paddingBottom: `${reach.bottom}px`,
                    }"
                    @scroll.passive="onScroll"
                    @scrollend="endSync"
                    @pointerdown="endSync"
                    @wheel.passive="endSync"
                    @touchstart.passive="endSync"
                    @keydown="onKeydown"
                >
                    <div class="shrink-0 transition-none" :style="{ width: `${sidePadPx}px` }" aria-hidden="true" />
                    <!-- eslint-disable-next-line vue/no-restricted-html-elements -- slider tick, part of the drawn scale -->
                    <button
                        v-for="(tick, index) in tickValues"
                        :key="index"
                        type="button"
                        class="relative flex h-full shrink-0 snap-center flex-col items-center justify-end gap-1 text-inherit focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent"
                        :style="{ width: `${TICK_WIDTH_PX}px` }"
                        :tabindex="index === currentIndex ? 0 : -1"
                        :aria-label="formatValue(tick)"
                        :aria-current="index === currentIndex ? 'true' : undefined"
                        @click="selectIndex(index)"
                    >
                        <span class="relative flex h-8 items-end justify-center" aria-hidden="true">
                            <span class="block w-px rounded-full" :class="tickLineClass(tick, index)" />
                            <template v-for="(marker, i) in markersByIndex.get(index)" :key="i">
                                <span class="absolute bottom-0 h-8 w-px rounded-full" :class="marker.lineClass" />
                                <span
                                    v-if="marker.label && marker.top"
                                    class="absolute bottom-full mb-1 text-2xs font-medium leading-none whitespace-nowrap"
                                    :class="marker.textClass"
                                    >{{ marker.label }}</span
                                >
                            </template>
                        </span>
                        <span class="h-3.5 text-2xs leading-none text-fg-subtle tabular-nums" aria-hidden="true">{{
                            isMajorTick(tick, index) ? formatValue(tick) : " "
                        }}</span>
                        <template v-for="(marker, i) in markersByIndex.get(index)" :key="i">
                            <span
                                v-if="marker.label && !marker.top"
                                class="absolute top-full mt-1 text-2xs font-medium leading-none whitespace-nowrap"
                                :class="marker.textClass"
                                aria-hidden="true"
                                >{{ marker.label }}</span
                            >
                        </template>
                    </button>
                    <div class="shrink-0 transition-none" :style="{ width: `${sidePadPx}px` }" aria-hidden="true" />
                </div>
            </div>
        </div>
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
