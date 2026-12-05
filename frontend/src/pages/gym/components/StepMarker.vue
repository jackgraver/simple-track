<script setup lang="ts">
import { Check, SkipForward } from "lucide-vue-next";

// The leading marker of a workout step: a check when done, a skip icon when skipped, an accent ring on
// the next one, a plain number otherwise. Decorative: the row says the state in words for screen readers.
withDefaults(defineProps<{ n: number; state: "done" | "skipped" | "next" | "todo"; size?: "sm" | "md" }>(), { size: "md" });
</script>

<template>
    <span
        aria-hidden="true"
        class="flex shrink-0 items-center justify-center rounded-full font-semibold tabular-nums"
        :class="[
            size === 'sm' ? 'size-5 text-2xs' : 'size-7 text-xs',
            state === 'done'
                ? 'bg-success-soft text-success'
                : state === 'skipped'
                  ? 'bg-surface-3 text-fg-muted'
                  : state === 'next'
                  ? 'border-2 border-accent text-accent'
                  : 'border border-line-strong text-fg-muted',
        ]"
    >
        <Check v-if="state === 'done'" :class="size === 'sm' ? 'size-3' : 'size-4'" stroke-width="3" />
        <SkipForward v-else-if="state === 'skipped'" :class="size === 'sm' ? 'size-3' : 'size-4'" stroke-width="2.5" />
        <template v-else>{{ n }}</template>
    </span>
</template>
