<script setup lang="ts">
import { computed, ref } from "vue";
import { usePhases, useProgressWeek } from "~/api/progress/queries";
import { Button, Card, EmptyState, ErrorState, Skeleton, useDelayedFlag } from "~/shared/ui";
import WeekRow from "./WeekRow.vue";
import { historyStart, pastWeekStarts, PAGE_SIZE } from "./domain/history";

const current = useProgressWeek("current");
const phases = usePhases();
const showSkeleton = useDelayedFlag(() => current.isPending.value || phases.isPending.value);

const starts = computed(() =>
    current.data.value && phases.data.value
        ? pastWeekStarts(current.data.value.start, historyStart(phases.data.value, current.data.value.start))
        : [],
);
const shown = ref(PAGE_SIZE);
const visible = computed(() => starts.value.slice(0, shown.value));
const remaining = computed(() => starts.value.length - visible.value.length);
const failed = computed(() => current.isError.value || phases.isError.value);
const ready = computed(() => !!current.data.value && !!phases.data.value);

function retry() {
    void current.refetch();
    void phases.refetch();
}
</script>

<template>
    <Card padding="none" class="overflow-hidden">
        <ErrorState v-if="failed && !ready" title="Couldn't load your weeks" :error="current.error.value ?? phases.error.value" @retry="retry" />
        <div v-else-if="!ready" class="p-3"><Skeleton v-if="showSkeleton" shape="block" height="14rem" /></div>
        <EmptyState v-else-if="!starts.length" title="No past weeks yet" description="Finished weeks show up here once this one is over." />
        <template v-else>
            <ul class="m-0 flex list-none flex-col divide-y divide-line p-0">
                <WeekRow v-for="s in visible" :key="s" :start="s" />
            </ul>
            <div v-if="remaining > 0" class="flex justify-center border-t border-line p-3">
                <Button variant="secondary" @click="shown += PAGE_SIZE">Show {{ Math.min(PAGE_SIZE, remaining) }} more weeks</Button>
            </div>
        </template>
    </Card>
</template>
