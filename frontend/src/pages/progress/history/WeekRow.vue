<script setup lang="ts">
import { ChevronRight } from "lucide-vue-next";
import { computed } from "vue";
import { useProgressWeek } from "~/api/progress/queries";
import { weekRange } from "~/pages/home/domain/home";
import { addDays, type Ymd } from "~/utils/day";
import { Badge, ErrorState, Skeleton, useDelayedFlag } from "~/shared/ui";
import {
    weekLink,
    weekRowDiet,
    weekRowPhase,
    weekRowSessions,
    weekRowBadges,
    weekRowSignals,
    weekRowWeight,
} from "./domain/history";

const props = defineProps<{ start: Ymd }>();
const query = useProgressWeek(() => props.start);
const showSkeleton = useDelayedFlag(() => query.isPending.value);
const hasSignals = computed(() => (query.data.value?.summary.signals?.length ?? 0) > 0);
</script>

<template>
    <li class="min-h-touch lg:min-h-row">
        <router-link
            v-if="query.data.value"
            :to="weekLink(start)"
            class="flex items-center gap-3 px-3 py-3 text-fg no-underline transition-colors duration-100 hover:bg-surface-3 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent lg:px-4"
        >
            <span class="flex min-w-0 flex-1 flex-col gap-1">
                <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                    <span class="text-base font-medium tabular-nums lg:text-sm">{{ weekRange(query.data.value.start, query.data.value.end) }}</span>
                    <Badge v-for="b in weekRowBadges(query.data.value)" :key="b.label" :tone="b.tone">{{ b.label }}</Badge>
                </span>
                <span class="text-sm text-fg-muted tabular-nums">{{ weekRowPhase(query.data.value) }} · {{ weekRowWeight(query.data.value) }}</span>
                <span class="flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-fg-muted tabular-nums">
                    <span>{{ weekRowSessions(query.data.value) }}</span>
                    <span>{{ weekRowDiet(query.data.value) }}</span>
                    <span :class="{ 'text-warn': hasSignals }">{{ weekRowSignals(query.data.value) }}</span>
                </span>
            </span>
            <ChevronRight aria-hidden="true" class="size-4 shrink-0 text-fg-subtle" />
        </router-link>
        <ErrorState v-else-if="query.isError.value" compact :title="`Couldn't load ${weekRange(start, addDays(start, 6))}`" @retry="query.refetch()" />
        <div v-else class="px-3 py-3 lg:px-4">
            <Skeleton v-if="showSkeleton" shape="block" height="4.5rem" />
        </div>
    </li>
</template>
