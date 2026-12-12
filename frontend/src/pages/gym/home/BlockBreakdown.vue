<script setup lang="ts">
import { computed } from "vue";
import { ArrowDown, ArrowUp, Check, Trophy } from "lucide-vue-next";
import type { LogBlock } from "~/api/workout/types";
import { Badge } from "~/shared/ui";
import { liftRows } from "~/pages/gym/logging/domain/blocks";
import { buildSessionSummary, liftDelta, topSetText, type LiftGain } from "~/pages/gym/logging/domain/sessionSummary";

const props = defineProps<{ block: LogBlock }>();

type Row = { key: string; name: string; sub: string; muted: boolean; gain: LiftGain | null };

const lifts = computed<Row[]>(() => {
    const groups = props.block.exercises ?? [];
    return liftRows(props.block).map((r, i) => {
        const gain = r.logged ? (buildSessionSummary([groups[i]!]).lifts[0] ?? null) : null;
        const sub = gain ? topSetText(gain) : r.skipped ? "Skipped" : r.detail;
        return { key: r.key, name: r.name, sub, muted: !r.logged, gain };
    });
});

const liftDeltaClass = { up: "text-success", down: "text-warn", flat: "text-fg-muted" } as const;

const moves = computed(() => {
    const ticked = new Set(props.block.mobility_checked ?? []);
    return (props.block.mobility_items ?? []).map((name) => ({ name, done: ticked.has(name) }));
});
</script>

<template>
    <div
        v-if="(block.type === 'lifts' && lifts.length) || (block.type === 'mobility' && moves.length)"
        class="overflow-hidden rounded-control border border-line"
    >
        <ul
            v-if="block.type === 'lifts'"
            class="-mt-px m-0 grid list-none grid-cols-[minmax(0,1fr)_auto_6rem] p-0 lg:grid-cols-[minmax(0,1fr)_auto_6rem_minmax(0,1fr)_auto_6rem]"
        >
            <li
                v-for="l in lifts"
                :key="l.key"
                class="col-span-3 grid min-h-touch grid-cols-subgrid items-center gap-x-3 border-t border-line px-3 py-2 lg:min-h-row lg:px-4 lg:odd:border-r lg:even:col-start-4"
            >
                <div class="flex min-w-0 flex-col">
                    <span class="truncate text-sm" :class="l.muted ? 'text-fg-muted' : 'text-fg'">{{ l.name }}</span>
                    <span class="truncate text-xs text-fg-muted tabular-nums">{{ l.sub }}</span>
                </div>
                <Badge v-if="l.gain?.isPR" tone="accent">
                    <Trophy aria-hidden="true" class="size-3" />
                    PR
                </Badge>
                <Badge v-else tone="accent" aria-hidden="true" class="invisible">
                    <Trophy class="size-3" />
                    PR
                </Badge>
                <span
                    v-if="l.gain"
                    class="flex items-center justify-end gap-0.5 whitespace-nowrap text-sm font-medium tabular-nums"
                    :class="liftDeltaClass[liftDelta(l.gain).tone]"
                >
                    <ArrowUp v-if="liftDelta(l.gain).tone === 'up'" aria-hidden="true" class="size-3.5" />
                    <ArrowDown v-else-if="liftDelta(l.gain).tone === 'down'" aria-hidden="true" class="size-3.5" />
                    {{ liftDelta(l.gain).text }}
                </span>
                <span v-else />
            </li>
        </ul>
        <ul v-else class="-mt-px m-0 grid list-none grid-cols-1 p-0 lg:grid-cols-2">
            <li
                v-for="m in moves"
                :key="m.name"
                class="flex min-h-touch items-center gap-2 border-t border-line px-3 py-2 text-sm lg:min-h-row lg:px-4 lg:odd:border-r"
                :class="m.done ? 'text-fg' : 'text-fg-muted'"
            >
                <Check v-if="m.done" aria-hidden="true" class="size-3.5 shrink-0 text-success" />
                <span v-else aria-hidden="true" class="size-3.5 shrink-0" />
                <span class="truncate">{{ m.name }}</span>
                <span class="sr-only">{{ m.done ? "(done)" : "" }}</span>
            </li>
        </ul>
    </div>
</template>
