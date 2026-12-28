<script setup lang="ts">
import { GripVertical } from "lucide-vue-next";
import { useId } from "vue";

// One step of the session timeline on the routine page: a numbered dot on a rail, a heading,
// and the step's editor. The rail stops at the last step. The dot and heading are the part a
// SortableItem picks the step up by (`handle="[data-step-handle]"`); `movable` makes them look so.
// `folded` shrinks the step to one line; the editor is only hidden, so it keeps its state. Hidden by class
// and not `v-show`, which Vue applies too late for `useFoldWhileDragging` to measure.
defineProps<{ step: number; title: string; meta?: string; last?: boolean; movable?: boolean; folded?: boolean }>();
const id = useId();
</script>

<template>
    <section :aria-labelledby="id" class="group/step relative" :class="{ '-mx-2 rounded-card px-2': folded }">
        <span
            v-if="!last"
            class="absolute w-px bg-line group-data-dnd-dragging/step:hidden"
            :class="folded ? 'top-9 -bottom-1 left-5' : 'top-7 bottom-0 left-3'"
            aria-hidden="true"
        />
        <div
            data-step-handle
            class="group/handle flex gap-2 lg:gap-3"
            :class="[folded ? 'h-11 items-center' : 'items-start', { 'cursor-grab select-none [-webkit-touch-callout:none]': movable }]"
        >
            <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full border border-line bg-surface-2 text-xs font-semibold text-fg-muted tabular-nums"
                aria-hidden="true"
            >
                <span :class="{ 'lg:group-hover/handle:hidden': movable && !folded }">{{ step }}</span>
                <GripVertical v-if="movable && !folded" class="hidden size-3.5 lg:group-hover/handle:block" />
            </span>
            <h2
                :id="id"
                class="m-0 flex min-w-0 flex-1 text-base font-semibold text-fg"
                :class="folded ? 'items-baseline gap-2' : '-mt-1.5 flex-col'"
            >
                <span class="truncate leading-6">{{ title }}</span>
                <span v-if="meta" class="ml-px truncate text-xs leading-4 font-normal text-fg-muted">{{ meta }}</span>
            </h2>
            <div v-if="$slots.actions" class="-mt-2.5 shrink-0 items-center gap-2 lg:-mt-1" :class="folded ? 'hidden' : 'flex'">
                <slot name="actions" />
            </div>
        </div>
        <div data-step-content class="min-w-0 flex-col gap-3 pt-3 pl-8 lg:pl-9" :class="[folded ? 'hidden' : 'flex', { 'pb-8': !last }]">
            <slot />
        </div>
    </section>
</template>
