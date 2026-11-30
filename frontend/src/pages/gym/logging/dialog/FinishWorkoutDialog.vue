<script setup lang="ts">
import { Button } from "~/shared/ui";
import { stepKindLabel, type WorkoutStep } from "../domain/workoutSteps";

// "Finish workout" with steps still undone: a compact list of what wasn't logged. Finishing marks them skipped.
defineProps<{
    skipped: WorkoutStep[];
    onResolve?: (finish: boolean) => void;
}>();
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-4">
        <p class="m-0 text-sm text-fg-muted">
            {{ skipped.length === 1 ? "This wasn't logged. It will be marked skipped:" : `These ${skipped.length} weren't logged. They will be marked skipped:` }}
        </p>
        <ul class="m-0 flex list-none flex-col divide-y divide-line rounded-card border border-line bg-surface p-0">
            <li v-for="s in skipped" :key="s.key" class="flex items-baseline justify-between gap-3 px-3 py-2">
                <span class="min-w-0 truncate text-fg">{{ s.name }}</span>
                <span class="shrink-0 text-xs text-fg-muted">{{ stepKindLabel[s.kind] }}</span>
            </li>
        </ul>
        <div class="flex flex-col gap-2">
            <Button variant="primary" size="lg" block @click="onResolve?.(true)">Skip and finish</Button>
            <Button variant="ghost" block @click="onResolve?.(false)">Keep logging</Button>
        </div>
    </div>
</template>
