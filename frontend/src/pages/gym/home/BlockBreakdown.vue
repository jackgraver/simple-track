<script setup lang="ts">
import { computed } from "vue";
import { ArrowDown, ArrowUp, Check, Trophy } from "lucide-vue-next";
import type { LogBlock } from "~/api/workout/api";
import { Badge } from "~/shared/ui";
import { liftRows } from "~/pages/gym/logging/domain/blocks";
import { buildSessionSummary, type LiftGain } from "~/pages/gym/logging/domain/sessionSummary";
import { liftDelta, liftDeltaClass, topSetText } from "~/pages/gym/components/liftDelta";

const props = defineProps<{ block: LogBlock }>();

type Row = { key: string; name: string; sub: string; muted: boolean; skipped: boolean; gain: LiftGain | null };

const lifts = computed<Row[]>(() => {
    const groups = props.block.exercises ?? [];
    return liftRows(props.block).map((r, i) => {
        const gain = r.logged ? (buildSessionSummary([groups[i]!]).lifts[0] ?? null) : null;
        const sub = gain ? topSetText(gain) : r.skipped ? "Skipped" : r.detail;
        return { key: r.key, name: r.name, sub, muted: !r.logged, skipped: r.skipped, gain };
    });
});

const cellClass = (l: Row) => (l.skipped ? "border-dashed" : l.muted ? "" : "bg-surface-2");

const moves = computed(() => {
    const ticked = new Set(props.block.mobility_checked ?? []);
    return (props.block.mobility_items ?? []).map((name) => ({ name, done: ticked.has(name) }));
});
</script>

<template>
    <ul v-if="block.type === 'lifts' && lifts.length" class="m-0 grid list-none grid-cols-1 gap-2 p-0 pl-9 lg:grid-cols-2">
        <li
            v-for="l in lifts"
            :key="l.key"
            class="flex min-w-0 flex-col gap-1 rounded-control border border-line px-3 py-2"
            :class="cellClass(l)"
        >
            <div class="flex min-w-0 items-center justify-between gap-2">
                <span class="truncate text-sm font-medium" :class="l.muted ? 'text-fg-muted' : 'text-fg'">{{ l.name }}</span>
                <Badge v-if="l.gain?.isPR" tone="accent">
                    <Trophy aria-hidden="true" class="size-3" />
                    PR
                </Badge>
            </div>
            <div class="flex min-w-0 items-center justify-between gap-2">
                <span class="truncate text-xs text-fg-muted tabular-nums">{{ l.sub }}</span>
                <span
                    v-if="l.gain"
                    class="flex shrink-0 items-center gap-0.5 whitespace-nowrap text-xs font-medium tabular-nums"
                    :class="liftDeltaClass[liftDelta(l.gain).tone]"
                >
                    <ArrowUp v-if="liftDelta(l.gain).tone === 'up'" aria-hidden="true" class="size-3" />
                    <ArrowDown v-else-if="liftDelta(l.gain).tone === 'down'" aria-hidden="true" class="size-3" />
                    {{ liftDelta(l.gain).text }}
                </span>
            </div>
        </li>
    </ul>
    <ul v-else-if="block.type === 'mobility' && moves.length" class="m-0 grid list-none grid-cols-1 gap-1 p-0 pl-9 lg:grid-cols-2 lg:gap-x-6">
        <li v-for="m in moves" :key="m.name" class="flex items-center gap-2 text-sm" :class="m.done ? 'text-fg' : 'text-fg-muted'">
            <Check v-if="m.done" aria-hidden="true" class="size-3.5 shrink-0 text-success" />
            <span v-else aria-hidden="true" class="size-3.5 shrink-0" />
            <span class="truncate">{{ m.name }}</span>
            <span class="sr-only">{{ m.done ? "(done)" : "" }}</span>
        </li>
    </ul>
</template>
