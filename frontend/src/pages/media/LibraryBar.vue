<script setup lang="ts">
import { computed } from "vue";
import { ChevronRight } from "lucide-vue-next";
import type { MediaStats } from "~/api/media/types";
import { archiveCount } from "./domain/dashboard";

const props = defineProps<{ stats: MediaStats }>();

const counts = computed(() =>
    [`All ${props.stats.total}`, `Completed ${props.stats.by_status.completed ?? 0}`, `Archive ${archiveCount(props.stats.by_status)}`].join(" · "),
);
</script>

<template>
    <router-link
        :to="{ name: 'media-library' }"
        class="flex items-center gap-4 rounded-card border border-line bg-surface px-4 py-3 text-fg no-underline shadow-raised hover:bg-surface-2 lg:rounded-b-none lg:border-b-0 lg:shadow-none"
    >
        <span class="font-semibold">Library</span>
        <span class="min-w-0 flex-1 truncate text-sm text-fg-muted">{{ counts }}</span>
        <span class="flex items-center gap-1 text-sm text-accent">Browse <ChevronRight aria-hidden="true" class="size-4" /></span>
    </router-link>
</template>
