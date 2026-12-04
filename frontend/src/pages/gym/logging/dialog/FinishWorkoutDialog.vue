<script setup lang="ts">
import { Button } from "~/shared/ui";
import type { SkippedSummary } from "../domain/blocks";

// "Finish workout" with work still open: a compact list of what was skipped, to confirm it was on purpose.
defineProps<{
    summary: SkippedSummary;
    onResolve?: (finish: boolean) => void;
}>();
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-4">
        <p class="m-0 text-sm text-fg-muted">{{ summary.heading }}</p>
        <ul class="m-0 flex list-none flex-col divide-y divide-line rounded-card border border-line bg-surface p-0">
            <li v-for="s in summary.items" :key="s.key" class="flex items-baseline justify-between gap-3 px-3 py-2">
                <span class="min-w-0 truncate text-fg">{{ s.name }}</span>
                <span class="shrink-0 text-xs text-fg-muted">{{ s.kind }}</span>
            </li>
        </ul>
        <div class="flex flex-col gap-2">
            <Button variant="primary" size="lg" block @click="onResolve?.(true)">Finish anyway</Button>
            <Button variant="ghost" block @click="onResolve?.(false)">Keep logging</Button>
        </div>
    </div>
</template>
