<script setup lang="ts">
import { GripVertical } from "lucide-vue-next";
import { useId } from "vue";

// One step of the session timeline on the routine page: a numbered dot on a rail, a heading,
// and the step's editor. The rail stops at the last step. The heading is the part a
// SortableItem picks the step up by (`handle="[data-step-handle]"`); `movable` makes it look so.
defineProps<{ step: number; title: string; meta?: string; last?: boolean; movable?: boolean }>();
const id = useId();
</script>

<template>
    <section :aria-labelledby="id" class="grid grid-cols-[1.5rem_1fr] gap-x-2 lg:gap-x-3">
        <div class="flex flex-col items-center" aria-hidden="true">
            <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full border border-line bg-surface-2 text-xs font-semibold text-fg-muted tabular-nums"
            >
                {{ step }}
            </span>
            <span v-if="!last" class="mt-1 w-px flex-1 bg-line" />
        </div>
        <div class="flex min-w-0 flex-col gap-3" :class="last ? '' : 'pb-8'">
            <div
                data-step-handle
                class="flex items-start justify-between gap-3"
                :class="{ 'cursor-grab select-none [-webkit-touch-callout:none]': movable }"
            >
                <h2 :id="id" class="m-0 -mt-1.5 flex min-w-0 flex-col text-base font-semibold text-fg">
                    <span class="truncate leading-6">{{ title }}</span>
                    <span v-if="meta" class="ml-px truncate text-xs leading-4 font-normal text-fg-muted">{{ meta }}</span>
                </h2>
                <div v-if="$slots.actions" class="-mt-2.5 flex shrink-0 items-center gap-2 lg:-mt-1">
                    <GripVertical v-if="movable" class="hidden size-4 text-fg-subtle lg:block" aria-hidden="true" />
                    <slot name="actions" />
                </div>
            </div>
            <slot />
        </div>
    </section>
</template>
