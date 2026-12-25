<script setup lang="ts">
import { computed } from "vue";
import { Check } from "lucide-vue-next";
import type { LogBlock } from "~/api/workout/types";

const props = defineProps<{ block: LogBlock }>();

const moves = computed(() => {
    const ticked = new Set(props.block.mobility_checked ?? []);
    return (props.block.mobility_items ?? []).map((name) => ({ name, done: ticked.has(name) }));
});
</script>

<template>
    <ul class="-mt-px m-0 grid list-none grid-cols-1 p-0 lg:grid-cols-2">
        <li
            v-for="m in moves"
            :key="m.name"
            class="flex min-h-touch items-center gap-2 border-t border-line px-3 py-2 text-sm lg:min-h-row lg:px-4 lg:odd:border-r"
            :class="m.done ? 'text-fg' : 'text-fg-muted'"
        >
            <Check v-if="m.done" aria-hidden="true" class="size-3.5 shrink-0 text-success" />
            <span v-else aria-hidden="true" class="size-3.5 shrink-0" />
            <span class="truncate">{{ m.name }}</span>
            <span class="sr-only">{{ m.done ? "(done)" : "" }}</span>
        </li>
    </ul>
</template>
