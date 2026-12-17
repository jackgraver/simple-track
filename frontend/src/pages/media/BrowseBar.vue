<script setup lang="ts">
import { computed } from "vue";
import { SlidersHorizontal } from "lucide-vue-next";
import { MEDIA_TYPES, type MediaStats, type MediaType } from "~/api/media/types";
import { Button, Field, Popover, Select } from "~/shared/ui";
import { archiveCount } from "./domain/dashboard";
import { MEDIA_TYPE_LABELS } from "./labels";
import { LIBRARY_VIEWS, type BrowseState, type LibrarySort, type LibraryView, VIEW_LABELS } from "./listState";

/** The row above /media's main column: Overview (the dashboard) or a Library view, plus filters while browsing. */
const props = defineProps<{ view: LibraryView | null; type: MediaType | ""; sort: LibrarySort; stats: MediaStats | null }>();
const emit = defineEmits<{ change: [next: Partial<BrowseState>]; overview: [] }>();

const views = computed(() =>
    LIBRARY_VIEWS.map((v) => {
        const s = props.stats;
        const count = !s || v === "favorites" ? null : v === "all" ? s.total : v === "archive" ? archiveCount(s.by_status) : (s.by_status[v] ?? 0);
        return { value: v, label: VIEW_LABELS[v], count };
    }),
);

const typeOptions = [{ label: "All types", value: "" as const }, ...MEDIA_TYPES.map((t) => ({ label: MEDIA_TYPE_LABELS[t], value: t }))];
const sortOptions = computed<{ label: string; value: LibrarySort }[]>(() => [
    ...(props.view === "planned" ? [{ label: "Priority", value: "priority" as const }] : []),
    { label: "Recently updated", value: "updated" },
    { label: "Recently added", value: "created" },
    { label: "Recently finished", value: "finished" },
    { label: "Rating", value: "rating" },
    { label: "Title", value: "title" },
    { label: "Release year", value: "release" },
]);
const filterCount = computed(() => (props.type ? 1 : 0) + (props.sort !== (props.view === "planned" ? "priority" : "updated") ? 1 : 0));
const typeModel = computed({ get: () => props.type, set: (type: MediaType | "") => emit("change", { type }) });
const sortModel = computed({ get: () => props.sort, set: (sort: LibrarySort) => emit("change", { sort }) });
</script>

<template>
    <div class="flex items-center gap-2">
        <div role="group" aria-label="View" class="-ml-4 flex min-w-0 flex-1 gap-1 overflow-x-auto pl-4 lg:ml-0 lg:pl-0">
            <Button size="sm" :variant="view === null ? 'secondary' : 'ghost'" :aria-pressed="view === null" @click="emit('overview')">Overview</Button>
            <span aria-hidden="true" class="mx-1 my-2 w-px shrink-0 bg-line" />
            <Button
                v-for="v in views"
                :key="v.value"
                size="sm"
                :variant="view === v.value ? 'secondary' : 'ghost'"
                :aria-pressed="view === v.value"
                @click="emit('change', { view: v.value })"
            >
                {{ v.label }} <span v-if="v.count != null" class="text-xs text-fg-subtle tabular-nums">{{ v.count }}</span>
            </Button>
        </div>
        <Popover v-if="view !== null" trigger-label="Filters" align="end">
            <template #trigger>
                <span class="inline-flex min-h-touch shrink-0 items-center gap-2 rounded-control px-3 text-sm text-fg-muted hover:bg-surface-3 hover:text-fg lg:min-h-control-sm">
                    <SlidersHorizontal aria-hidden="true" class="size-4" />Filters
                    <span v-if="filterCount" class="text-xs text-accent tabular-nums">{{ filterCount }}</span>
                </span>
            </template>
            <div class="flex w-56 flex-col gap-3">
                <Field label="Type"><Select v-model="typeModel" :options="typeOptions" /></Field>
                <Field label="Sort by"><Select v-model="sortModel" :options="sortOptions" /></Field>
            </div>
        </Popover>
    </div>
</template>
