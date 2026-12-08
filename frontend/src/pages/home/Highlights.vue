<script setup lang="ts">
import { Check, CircleCheck } from "lucide-vue-next";
import type { Highlight } from "~/api/progress/types";
import { Card } from "~/shared/ui";

defineProps<{ highlights: Highlight[]; onTrack: boolean }>();
</script>

<template>
    <Card>
        <div class="flex flex-col gap-3">
            <p v-if="onTrack" class="m-0 flex items-center gap-2 text-sm font-medium text-fg">
                <CircleCheck aria-hidden="true" class="size-5 shrink-0 text-success" />
                Nothing needs changing this week
            </p>
            <ul v-if="highlights.length" class="m-0 flex list-none flex-col gap-2 p-0 text-sm text-fg">
                <li v-for="h in highlights" :key="h.text" class="flex items-start gap-2">
                    <Check aria-hidden="true" class="mt-0.5 size-4 shrink-0 text-success" />
                    <span>{{ h.text }}</span>
                </li>
            </ul>
            <p v-else-if="!onTrack" class="m-0 text-sm text-fg-muted">Nothing to highlight yet this week.</p>
        </div>
    </Card>
</template>
