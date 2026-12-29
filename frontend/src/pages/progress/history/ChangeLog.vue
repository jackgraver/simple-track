<script setup lang="ts">
import { computed } from "vue";
import { usePhases, useProgressChanges, useProgressWeek } from "~/api/progress/queries";
import { shortDay } from "~/pages/home/domain/home";
import { addDays } from "~/utils/day";
import { Badge, Card, EmptyState, ErrorState, Skeleton, useDelayedFlag } from "~/shared/ui";
import { groupChangesByMonth, historyStart, sourceLabel } from "./domain/history";

const current = useProgressWeek("current");
const phases = usePhases();
const from = computed(() => (current.data.value && phases.data.value ? historyStart(phases.data.value, current.data.value.start) : null));
const to = computed(() => (current.data.value ? addDays(current.data.value.start, 6) : null));
const changes = useProgressChanges(from, to);
const enabledReady = computed(() => !!from.value && !!to.value);
const showSkeleton = useDelayedFlag(() => !enabledReady.value || changes.isPending.value);
const groups = computed(() => groupChangesByMonth(changes.data.value ?? []));
const failed = computed(() => current.isError.value || phases.isError.value || changes.isError.value);

function retry() {
    void current.refetch();
    void phases.refetch();
    void changes.refetch();
}
</script>

<template>
    <Card padding="none" class="overflow-hidden">
        <ErrorState v-if="failed" title="Couldn't load the change log" :error="changes.error.value" @retry="retry" />
        <div v-else-if="!enabledReady || changes.isPending.value" class="p-3"><Skeleton v-if="showSkeleton" shape="block" height="14rem" /></div>
        <EmptyState v-else-if="!groups.length" title="No changes yet" description="Phase, diet and habit target changes are listed here, with the reason you gave." />
        <div v-else class="flex flex-col">
            <section v-for="g in groups" :key="g.key" :aria-label="g.label" class="border-b border-line last:border-b-0">
                <h3 class="m-0 bg-surface-2 px-3 py-2 text-xs font-medium uppercase tracking-wide text-fg-muted lg:px-4">{{ g.label }}</h3>
                <ul class="m-0 flex list-none flex-col divide-y divide-line p-0">
                    <li v-for="(c, i) in g.items" :key="i" class="flex items-start gap-3 px-3 py-3 lg:px-4">
                        <span class="w-12 shrink-0 pt-0.5 text-sm text-fg-muted tabular-nums">{{ shortDay(c.date) }}</span>
                        <span class="flex min-w-0 flex-1 flex-col gap-0.5">
                            <span class="text-sm text-fg">{{ c.text }}</span>
                            <span v-if="c.reason" class="text-xs text-fg-muted">{{ c.reason }}</span>
                        </span>
                        <Badge class="shrink-0">{{ sourceLabel(c.source) }}</Badge>
                    </li>
                </ul>
            </section>
        </div>
    </Card>
</template>
