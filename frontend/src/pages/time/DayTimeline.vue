<script setup lang="ts">
// Desktop: the plan and the log side by side on one scale.
import { computed } from "vue";
import type { TimeBlock, TimeCategory, TimeKind } from "~/api/time/types";
import { Button } from "~/shared/ui";
import type { Ymd } from "~/utils/day";
import { draggableEdges, type Range } from "./domain/drag";
import { DAY_FROM, DAY_TO, formatHour, formatRange, freeSlot, visibleHours, type Span } from "./domain/timeDay";
import { toneOf } from "./domain/tones";
import { useTimelineDrag } from "./useTimelineDrag";

const props = defineProps<{ day: Ymd; planned: Span[]; actual: Span[]; now: number | null; categories: Map<number, TimeCategory> }>();
const emit = defineEmits<{ edit: [block: TimeBlock]; add: [kind: TimeKind, slot?: Range]; change: [block: TimeBlock, range: Range] }>();

const PX_PER_HOUR = 60;
const px = (minutes: number) => `${(minutes / 60) * PX_PER_HOUR}px`;

const range = computed(() => visibleHours([...props.planned, ...props.actual], props.now));
const hours = computed(() => {
    const out: number[] = [];
    for (let at = range.value.from; at <= range.value.to; at += 60) out.push(at);
    return out;
});

const { preview, draw, grab } = useTimelineDrag({
    day: () => props.day,
    visible: () => range.value,
    pxPerHour: PX_PER_HOUR,
    spans: (kind) => (kind === "planned" ? props.planned : props.actual),
    onDrawn: (kind, slot) => emit("add", kind, slot),
    onChanged: (block, to) => emit("change", block, to),
});
const isDragged = (s: Span) => preview.value?.block?.id === s.block.id;

/** The dragged block where the pointer has it, the rest where they are. */
const shown = (spans: Span[]) =>
    spans.map((s) => (preview.value && isDragged(s) ? { block: s.block, from: Math.max(DAY_FROM, preview.value.from), to: Math.min(DAY_TO, preview.value.to) } : s));

const lanes = computed(() => [
    { kind: "planned" as const, title: "Plan", spans: shown(props.planned) },
    { kind: "actual" as const, title: "Logged", spans: shown(props.actual) },
]);

const categoryOf = (s: Span) => props.categories.get(s.block.category_id);
const describe = (s: Span) => [categoryOf(s)?.name, s.block.label, formatRange(s.from, s.to)].filter(Boolean).join(", ");

function addAt(event: MouseEvent, kind: TimeKind, spans: Span[]) {
    const slot = freeSlot(spans, range.value.from + (event.offsetY / PX_PER_HOUR) * 60);
    if (slot) emit("add", kind, slot);
}
</script>

<template>
    <div class="grid grid-cols-[3.5rem_minmax(0,1fr)_minmax(0,1fr)] gap-x-2">
        <span></span>
        <div v-for="lane in lanes" :key="lane.kind" class="flex items-center justify-between pb-3">
            <h2 :id="`lane-${lane.kind}`" class="m-0 text-base font-semibold">{{ lane.title }}</h2>
            <Button size="sm" variant="ghost" :aria-label="`Add to ${lane.title.toLowerCase()}`" @click="emit('add', lane.kind)">Add</Button>
        </div>
        <div aria-hidden="true" class="relative" :style="{ height: px(range.to - range.from) }">
            <span
                v-for="at in hours"
                :key="at"
                class="absolute right-1 -translate-y-1/2 text-xs whitespace-nowrap text-fg-muted tabular-nums"
                :style="{ top: px(at - range.from) }"
                >{{ formatHour(at) }}</span
            >
        </div>
        <!-- Dragging and clicking are shortcuts: the lane's Add button and a block's own form do the same from the keyboard. -->
        <div
            v-for="lane in lanes"
            :key="lane.kind"
            role="group"
            :aria-labelledby="`lane-${lane.kind}`"
            class="relative cursor-copy select-none rounded-control bg-surface"
            :style="{ height: px(range.to - range.from) }"
            @pointerdown.self="draw($event, lane.kind)"
            @click.self="addAt($event, lane.kind, lane.spans)"
        >
            <span
                v-for="at in hours"
                :key="at"
                aria-hidden="true"
                class="pointer-events-none absolute inset-x-0 border-t border-line"
                :style="{ top: px(at - range.from) }"
            ></span>
            <!-- eslint-disable vue/no-restricted-html-elements -- a block on the time scale: its height is its length, which Button's fixed sizes can't follow -->
            <button
                v-for="s in lane.spans"
                :key="s.block.id"
                type="button"
                :aria-label="describe(s)"
                :title="describe(s)"
                class="absolute inset-x-1 flex cursor-grab flex-col justify-start overflow-hidden rounded-control-inner border-0 border-l-4 bg-surface px-2 py-0 text-left text-xs text-fg transition-opacity duration-100 hover:opacity-80 focus-visible:outline-2 focus-visible:outline-accent"
                :class="[toneOf(categoryOf(s)?.color).edge, isDragged(s) ? 'z-raised cursor-grabbing shadow-overlay' : '']"
                :style="{ top: px(s.from - range.from), height: px(s.to - s.from) }"
                @pointerdown="grab($event, s.block)"
                @click="emit('edit', s.block)"
            >
                <span aria-hidden="true" class="absolute inset-0" :class="toneOf(categoryOf(s)?.color).tint"></span>
                <span class="relative truncate" :class="s.to - s.from >= 30 ? 'pt-1' : ''">
                    <span class="font-medium">{{ categoryOf(s)?.name }}</span>
                    <span v-if="s.block.label" class="text-fg-muted"> {{ s.block.label }}</span>
                </span>
                <span v-if="s.to - s.from >= 45" class="relative truncate text-fg-muted tabular-nums">{{ formatRange(s.from, s.to) }}</span>
                <span
                    v-for="edge in draggableEdges(s, day)"
                    :key="edge"
                    aria-hidden="true"
                    :data-edge="edge"
                    class="absolute inset-x-0 cursor-ns-resize"
                    :class="[edge === 'from' ? 'top-0' : 'bottom-0', s.to - s.from >= 30 ? 'h-2' : 'h-1']"
                ></span>
            </button>
            <!-- eslint-enable vue/no-restricted-html-elements -->
            <div
                v-if="preview && !preview.block && preview.kind === lane.kind"
                aria-hidden="true"
                class="pointer-events-none absolute inset-x-1 overflow-hidden rounded-control-inner border border-accent bg-accent-soft px-2 text-xs text-accent tabular-nums"
                :style="{ top: px(preview.from - range.from), height: px(preview.to - preview.from) }"
            >
                {{ formatRange(preview.from, preview.to) }}
            </div>
            <span
                v-if="now !== null && now < range.to"
                aria-hidden="true"
                class="pointer-events-none absolute inset-x-0 border-t-2 border-accent"
                :style="{ top: px(now - range.from) }"
            ></span>
        </div>
    </div>
</template>
