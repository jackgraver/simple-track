<script setup lang="ts">
import { usePendingSaveState } from "./usePendingSaveState";

// Same calm saving -> saved feedback as ListRow, for rows that can't call the composable themselves
// (e.g. inside a v-for). The slot gets `saving` (dim your content with it); the bars are absolutely
// positioned along the bottom of the nearest `relative` ancestor, so give that ancestor `overflow-hidden`.
const props = defineProps<{ pending?: boolean; failed?: boolean }>();
const { saving, justSaved } = usePendingSaveState(() => !!props.pending, {
    failed: () => !!props.failed,
});
</script>

<template>
    <slot :saving="saving" />
    <span
        v-if="saving"
        aria-hidden="true"
        class="pointer-events-none absolute inset-x-0 bottom-0 h-0.5 overflow-hidden"
    >
        <span
            class="block h-full w-1/3 animate-row-loading bg-accent motion-reduce:animate-none"
        ></span>
    </span>
    <Transition
        leave-active-class="transition-opacity duration-250 ease-out"
        leave-to-class="opacity-0"
    >
        <span
            v-if="justSaved"
            aria-hidden="true"
            class="pointer-events-none absolute inset-x-0 bottom-0 h-0.5 bg-success"
        ></span>
    </Transition>
</template>
