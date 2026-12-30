<script setup lang="ts">
// Phone: one layer at a time, as rows.
import { Check, Plus } from "lucide-vue-next";
import { computed, ref } from "vue";
import type { TimeBlock, TimeCategory, TimeKind } from "~/api/time/types";
import { Button, Card, EmptyState, List, ListRow, SegmentedControl } from "~/shared/ui";
import { formatDuration, formatRange, withGaps, type Span } from "./domain/timeDay";
import { toneOf } from "./domain/tones";

const props = defineProps<{ planned: Span[]; actual: Span[]; now: number | null; isToday: boolean; categories: Map<number, TimeCategory> }>();
const emit = defineEmits<{ edit: [block: TimeBlock]; add: [kind: TimeKind, slot?: { from: number; to: number }] }>();

/** A day still to come only has a plan. */
const kind = ref<TimeKind>(props.now === null ? "planned" : "actual");
const options = [
    { label: "Logged", value: "actual" as const },
    { label: "Plan", value: "planned" as const },
];
const rows = computed(() => (kind.value === "planned" ? props.planned : withGaps(props.actual, props.isToday ? props.now : null)));
const done = computed(() => new Set(props.actual.map((s) => s.block.planned_block_id)));
const categoryOf = (s: Span) => props.categories.get(s.block.category_id);
/** Gaps are logged in quarter hours; the one that runs up to now ends between two. */
const slotOf = (gap: { from: number; to: number }) => ({ from: gap.from, to: Math.max(gap.from + 15, Math.floor(gap.to / 15) * 15) });
</script>

<template>
    <div class="flex flex-col gap-4">
        <SegmentedControl v-model="kind" :options="options" label="Show" />
        <Card padding="none">
            <List v-if="rows.length">
                <template v-for="row in rows" :key="'gap' in row ? `gap-${row.from}` : row.block.id">
                    <ListRow v-if="'gap' in row" @click="emit('add', 'actual', slotOf(row))">
                        <template #leading><Plus aria-hidden="true" class="size-3" /></template>
                        <span class="text-fg-muted">Untracked</span>
                        <template #subtitle>{{ formatRange(row.from, row.to) }}</template>
                        <template #trailing>{{ formatDuration(row.to - row.from) }}</template>
                    </ListRow>
                    <ListRow v-else @click="emit('edit', row.block)">
                        <template #leading><span aria-hidden="true" class="size-3 rounded-full" :class="toneOf(categoryOf(row)?.color).dot"></span></template>
                        {{ categoryOf(row)?.name }}<span v-if="row.block.label" class="text-fg-muted"> · {{ row.block.label }}</span>
                        <template #subtitle>{{ formatRange(row.from, row.to) }}</template>
                        <template #trailing>
                            <span v-if="done.has(row.block.id)" class="flex items-center gap-1 text-success"><Check aria-hidden="true" class="size-4" />Done</span>
                            {{ formatDuration(row.to - row.from) }}
                        </template>
                    </ListRow>
                </template>
            </List>
            <EmptyState v-else :title="kind === 'planned' ? 'Nothing planned' : 'Nothing logged'" />
        </Card>
        <Button block @click="emit('add', kind)"><Plus aria-hidden="true" class="size-4" />{{ kind === "planned" ? "Plan time" : "Log time" }}</Button>
    </div>
</template>
