<script setup lang="ts">
import { Check } from "lucide-vue-next";
import type { TimeCategory } from "~/api/time/types";
import { ListRow } from "~/shared/ui";
import { formatDuration, formatRange, type Span } from "./domain/timeDay";
import { toneOf } from "./domain/tones";

defineProps<{ span: Span; category: TimeCategory | undefined; done: boolean }>();
</script>

<template>
    <ListRow>
        <template #leading><span aria-hidden="true" class="size-3 rounded-full" :class="toneOf(category?.color).dot"></span></template>
        {{ category?.name }}<span v-if="span.block.label" class="text-fg-muted"> · {{ span.block.label }}</span>
        <template #subtitle>{{ formatRange(span.from, span.to) }}</template>
        <template #trailing>
            <span v-if="done" class="flex items-center gap-1 text-success"><Check aria-hidden="true" class="size-4" />Done</span>
            {{ formatDuration(span.to - span.from) }}
        </template>
    </ListRow>
</template>
