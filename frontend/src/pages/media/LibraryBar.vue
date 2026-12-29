<script setup lang="ts">
import { computed } from "vue";
import { ChevronRight } from "lucide-vue-next";
import type { MediaStats } from "~/api/media/types";
import { archiveCount } from "./domain/dashboard";
import type { LibraryView } from "./listState";

const props = defineProps<{ stats: MediaStats }>();

const links = computed<{ view: LibraryView; label: string; count?: number }[]>(() => [
    { view: "completed", label: "Completed", count: props.stats.by_status.completed ?? 0 },
    { view: "favorites", label: "Favourites" },
    { view: "archive", label: "Archive", count: archiveCount(props.stats.by_status) },
]);
</script>

<template>
    <nav aria-label="Library" class="flex items-center gap-4 rounded-card border border-line bg-surface px-4 py-2 shadow-raised">
        <span class="font-semibold text-fg">Library</span>
        <div class="flex min-w-0 flex-1 gap-1 overflow-x-auto">
            <router-link
                v-for="l in links"
                :key="l.view"
                :to="{ name: 'media', query: { view: l.view } }"
                class="flex min-h-touch shrink-0 items-center gap-1.5 rounded-control px-2 text-sm text-fg-muted no-underline hover:bg-surface-3 hover:text-fg lg:min-h-control-sm"
            >
                {{ l.label }} <span v-if="l.count != null" class="text-xs text-fg-subtle tabular-nums">{{ l.count }}</span>
            </router-link>
        </div>
        <router-link :to="{ name: 'media', query: { view: 'all' } }" class="flex shrink-0 items-center gap-1 text-sm no-underline">
            All {{ stats.total }} <ChevronRight aria-hidden="true" class="size-4" />
        </router-link>
    </nav>
</template>
