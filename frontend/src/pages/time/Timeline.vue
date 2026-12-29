<script setup lang="ts">
// Desktop: lanes of blocks side by side on one time scale.
import { computed } from "vue";
import type { TimeBlock, TimeCategory } from "~/api/time/types";
import type { WallTime } from "~/utils/day";
import { todayYmd } from "~/utils/today";
import { draggableEdges, type Range } from "./domain/drag";
import { formatHour, formatRange, freeSlot, minutesOn, spansOf, visibleHours, wallTimeOn, type Lane, type Span } from "./domain/timeDay";
import { toneOf } from "./domain/tones";
import { useTimelineDrag } from "./useTimelineDrag";

type TitledLane = Lane & { title: string };

const props = defineProps<{ lanes: TitledLane[]; blocks: TimeBlock[]; now: WallTime; pxPerHour: number; categories: Map<number, TimeCategory>; /** With it, planned blocks can be repeated on the other days. */ repeat?: (block: TimeBlock, byDays: number[]) => Promise<unknown> }>();
const emit = defineEmits<{ edit: [block: TimeBlock, lane: Lane]; add: [lane: Lane, slot: Range]; change: [block: TimeBlock, lane: Lane, range: Range] }>();
defineSlots<{ header: (props: { lane: TitledLane }) => unknown }>();

const px = (minutes: number) => `${heightOf(minutes)}px`;
const heightOf = (minutes: number) => (minutes / 60) * props.pxPerHour;

const nowIn = (lane: Lane) => (lane.day === todayYmd() ? minutesOn(lane.day, props.now) : null);
const range = computed(() => {
    const spans = props.lanes.flatMap((l) => spansOf(props.blocks, l.kind, l.day));
    const today = props.lanes.find((l) => nowIn(l) !== null);
    return visibleHours(spans, today ? nowIn(today) : null);
});
const hours = computed(() => {
    const out: number[] = [];
    for (let at = range.value.from; at <= range.value.to; at += 60) out.push(at);
    return out;
});

const { preview, ghosts, draw, grab } = useTimelineDrag({
    lanes: () => props.lanes,
    blocks: () => props.blocks,
    visible: () => range.value,
    pxPerHour: () => props.pxPerHour,
    onDrawn: (lane, slot) => emit("add", lane, slot),
    onChanged: (block, lane, to) => emit("change", block, lane, to),
    onRepeated: async (block, byDays) => props.repeat?.(block, byDays),
});
const isDragged = (s: Span) => preview.value?.block?.id === s.block.id;

/** The dragged block where the pointer has it, which can be on another day, or on two. */
const shownBlocks = computed(() => {
    const p = preview.value;
    if (!p?.block) return props.blocks;
    const at = { starts_at: wallTimeOn(p.lane.day, p.from), ends_at: wallTimeOn(p.lane.day, p.to) };
    return props.blocks.map((b) => (b.id === p.block!.id ? { ...b, ...at } : b));
});
const columns = computed(() => props.lanes.map((lane) => ({ lane, now: nowIn(lane), spans: spansOf(shownBlocks.value, lane.kind, lane.day), ghosts: spansOf(ghosts.value, lane.kind, lane.day) })));

/** Not the copy that a drag shows, so edits start from what is saved. */
const saved = (s: Span) => props.blocks.find((b) => b.id === s.block.id) ?? s.block;

/** The grip of an edge under the pointer. Hidden during a drag, which passes over other blocks' edges. */
const pill = computed(() => [
    "rounded-full bg-fg-muted opacity-0 transition-opacity duration-100",
    preview.value || ghosts.value.length ? "" : "group-hover/edge:opacity-100",
]);

const categoryOf = (s: Span) => props.categories.get(s.block.category_id);
const describe = (s: Span) => [categoryOf(s)?.name, s.block.label, formatRange(s.from, s.to)].filter(Boolean).join(", ");

function addAt(event: MouseEvent, lane: Lane, spans: Span[]) {
    const slot = freeSlot(spans, range.value.from + (event.offsetY / props.pxPerHour) * 60);
    if (slot) emit("add", lane, slot);
}
</script>

<template>
    <div class="grid gap-x-2" :style="{ gridTemplateColumns: `3.5rem repeat(${lanes.length}, minmax(0, 1fr))` }">
        <span></span>
        <div v-for="lane in lanes" :key="lane.key" class="sticky top-0 z-raised flex min-w-0 items-center justify-between bg-canvas py-2"><slot name="header" :lane /></div>
        <div aria-hidden="true" class="relative" :style="{ height: px(range.to - range.from) }">
            <span
                v-for="at in hours"
                :key="at"
                class="absolute right-1 -translate-y-1/2 text-xs whitespace-nowrap text-fg-muted tabular-nums"
                :style="{ top: px(at - range.from) }"
                >{{ formatHour(at) }}</span
            >
        </div>
        <!-- Dragging and clicking are shortcuts: the header's Add and a block's own form do the same from the keyboard. -->
        <div
            v-for="{ lane, spans, ghosts: added, now: nowAt } in columns"
            :key="lane.key"
            :data-lane="lane.key"
            role="group"
            :aria-label="lane.title"
            class="relative cursor-copy select-none rounded-control bg-surface"
            :style="{ height: px(range.to - range.from) }"
            @pointerdown.self="draw($event, lane)"
            @click.self="addAt($event, lane, spans)"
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
                v-for="s in spans"
                :key="s.block.id"
                type="button"
                :aria-label="describe(s)"
                :title="describe(s)"
                class="absolute inset-x-0 cursor-grab border-0 bg-transparent p-0 text-left text-xs text-fg transition-opacity duration-100 hover:opacity-80 focus-visible:outline-2 focus-visible:outline-accent"
                :class="isDragged(s) ? 'z-raised cursor-grabbing' : ''"
                :style="{ top: px(s.from - range.from), height: px(s.to - s.from) }"
                @pointerdown="grab($event, lane, saved(s))"
                @click="emit('edit', saved(s), lane)"
            >
                <!-- Narrower than the button, so the margin beside it still belongs to the block. -->
                <span
                    class="absolute inset-x-1 inset-y-0 flex flex-col overflow-hidden rounded-control-inner border-l-4 bg-surface px-2"
                    :class="[toneOf(categoryOf(s)?.color).edge, isDragged(s) ? 'shadow-overlay' : '']"
                >
                    <span aria-hidden="true" class="absolute inset-0" :class="toneOf(categoryOf(s)?.color).tint"></span>
                    <span class="relative truncate" :class="heightOf(s.to - s.from) >= 24 ? 'pt-1' : ''">
                        <span class="font-medium">{{ categoryOf(s)?.name }}</span>
                        <span v-if="s.block.label" class="text-fg-muted"> {{ s.block.label }}</span>
                    </span>
                    <span v-if="heightOf(s.to - s.from) >= 40" class="relative truncate text-fg-muted tabular-nums">{{ formatRange(s.from, s.to) }}</span>
                </span>
                <template v-if="repeat && lane.kind === 'planned'">
                    <span
                        v-for="side in ['left-0 pl-1.5', 'right-0']"
                        :key="side"
                        aria-hidden="true"
                        data-edge="side"
                        title="Drag across days to repeat"
                        class="group/edge absolute inset-y-0 flex w-4 cursor-ew-resize items-center justify-center"
                        :class="side"
                    >
                        <span class="h-1/2 max-h-6 w-1" :class="pill"></span>
                    </span>
                </template>
                <span
                    v-for="edge in draggableEdges(s, lane.day)"
                    :key="edge"
                    aria-hidden="true"
                    :data-edge="edge"
                    class="group/edge absolute inset-x-0 flex cursor-ns-resize items-center justify-center"
                    :class="[edge === 'from' ? 'top-0' : 'bottom-0', heightOf(s.to - s.from) >= 24 ? 'h-2' : 'h-1']"
                >
                    <span class="h-1 w-6" :class="pill"></span>
                </span>
            </button>
            <!-- eslint-enable vue/no-restricted-html-elements -->
            <div
                v-for="g in added"
                :key="g.from"
                data-ghost
                aria-hidden="true"
                class="pointer-events-none absolute inset-x-1 overflow-hidden rounded-control-inner border border-dashed border-accent px-2 text-xs text-fg"
                :class="toneOf(categoryOf(g)?.color).tint"
                :style="{ top: px(g.from - range.from), height: px(g.to - g.from) }"
            >
                {{ categoryOf(g)?.name }}
            </div>
            <div
                v-if="preview && !preview.block && preview.lane.key === lane.key"
                aria-hidden="true"
                class="pointer-events-none absolute inset-x-1 overflow-hidden rounded-control-inner border border-accent bg-accent-soft px-2 text-xs text-accent tabular-nums"
                :style="{ top: px(preview.from - range.from), height: px(preview.to - preview.from) }"
            >
                {{ formatRange(preview.from, preview.to) }}
            </div>
            <span
                v-if="nowAt !== null && nowAt < range.to"
                aria-hidden="true"
                class="pointer-events-none absolute inset-x-0 border-t-2 border-accent"
                :style="{ top: px(nowAt - range.from) }"
            ></span>
        </div>
    </div>
</template>
