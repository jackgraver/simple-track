<script setup lang="ts">
import { ChevronRight } from "lucide-vue-next";

/** `flush`: the content spans the full width, for forms, instead of lining up with the summary text. */
defineProps<{ summary: string; flush?: boolean }>();
</script>

<template>
    <details class="group text-sm text-fg-muted">
        <summary
            class="flex min-h-touch cursor-pointer list-none items-center gap-1 rounded-control text-fg-muted select-none hover:text-fg focus-visible:outline-2 focus-visible:outline-accent lg:min-h-0 [&::-webkit-details-marker]:hidden"
        >
            <ChevronRight aria-hidden="true" class="size-4 shrink-0 transition-transform duration-150 ease-out group-open:rotate-90" />
            {{ summary }}
        </summary>
        <div :class="flush ? 'pt-4' : 'pt-1 pl-5'"><slot /></div>
    </details>
</template>
