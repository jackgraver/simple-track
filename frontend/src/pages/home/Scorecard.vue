<script setup lang="ts">
import { CircleAlert, CircleCheck, CircleDashed } from "lucide-vue-next";
import type { ScoreRow } from "./domain/home";
import { Card } from "~/shared/ui";

defineProps<{ rows: ScoreRow[] }>();

const icon = { good: CircleCheck, watch: CircleAlert, none: CircleDashed } as const;
const tone = { good: "text-success", watch: "text-warn", none: "text-fg-muted" } as const;
</script>

<template>
    <Card padding="none">
        <ul class="m-0 flex list-none flex-col divide-y divide-line p-0">
            <li v-for="r in rows" :key="r.label" class="flex items-center gap-3 px-4 py-3">
                <component :is="icon[r.tone]" aria-hidden="true" class="size-4 shrink-0" :class="tone[r.tone]" />
                <div class="flex min-w-0 flex-1 flex-col">
                    <span class="text-sm font-medium text-fg">{{ r.label }}</span>
                    <span class="text-xs" :class="r.tone === 'none' ? 'text-fg-muted' : tone[r.tone]">{{ r.status }}</span>
                </div>
                <span class="text-right text-sm text-fg tabular-nums">{{ r.value }}</span>
            </li>
        </ul>
    </Card>
</template>
