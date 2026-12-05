<script setup lang="ts">
import { computed } from "vue";
import { ArrowDown, ArrowUp, Trophy } from "lucide-vue-next";
import { Badge } from "~/shared/ui";
import { formatMinutes, type LiftGain, type SessionSummary } from "~/pages/gym/logging/domain/sessionSummary";

// Before a workout: what to expect (usual time, last time's sets). During and after: what it adds up
// to, compared with last time. Gains are success, drops are warn (a lighter day isn't an error, so
// never danger), unchanged/first-time are neutral. Always a word or sign too.
const props = defineProps<{
    summary: SessionSummary;
    phase: "fresh" | "progress" | "complete";
    minutes: number | null;
    usualMinutes: number | null;
    lastSets: number;
}>();

type Tile = { label: string; value: string; sub: string; trophy?: boolean };

const timeTile = computed<Tile>(() => {
    const usual = props.usualMinutes == null ? null : `~${formatMinutes(props.usualMinutes)}`;
    if (props.phase === "fresh") return { label: "Time", value: usual ?? "—", sub: usual ? "usual for this plan" : "not timed yet" };
    if (props.minutes == null) {
        return { label: "Time", value: "—", sub: props.phase === "progress" ? "starts at the first set" : "not timed" };
    }
    const value = formatMinutes(props.minutes);
    if (props.phase === "progress") return { label: "Time", value, sub: usual ? `so far, usually ${usual}` : "so far" };
    return { label: "Time", value, sub: usual ? `usually ${usual}` : "first to last set" };
});

const setsTile = computed<Tile>(() => {
    const last = props.lastSets;
    if (props.phase === "fresh") return { label: "Sets", value: last ? String(last) : "—", sub: last ? "last time" : "first time" };
    const sub = props.phase === "progress" && last ? `of ${last} last time` : `${props.summary.reps} reps`;
    return { label: "Sets", value: String(props.summary.sets), sub };
});

const prTile = computed<Tile>(() => {
    const n = props.summary.prCount;
    if (props.phase === "fresh") return { label: "PRs", value: "—", sub: "none yet" };
    const sub = props.phase === "progress" ? "so far" : n ? "new bests" : "none this time";
    return { label: "PRs", value: String(n), sub, trophy: n > 0 };
});

const tiles = computed(() => [timeTile.value, setsTile.value, prTile.value]);
const lifts = computed(() => (props.phase === "fresh" ? [] : props.summary.lifts));

type Delta = { text: string; tone: "up" | "down" | "flat" };
const deltaOf = (l: LiftGain): Delta => {
    if (l.deltaWeight == null) return { text: "First time", tone: "flat" };
    if (l.deltaWeight > 0) return { text: `+${l.deltaWeight} lb`, tone: "up" };
    if (l.deltaWeight < 0) return { text: `−${Math.abs(l.deltaWeight)} lb`, tone: "down" };
    if (l.deltaReps && l.deltaReps > 0) return { text: `+${l.deltaReps} ${l.deltaReps === 1 ? "rep" : "reps"}`, tone: "up" };
    if (l.deltaReps && l.deltaReps < 0) return { text: `−${Math.abs(l.deltaReps)} reps`, tone: "down" };
    return { text: "Same as last", tone: "flat" };
};
const toneClass = { up: "text-success", down: "text-warn", flat: "text-fg-muted" } as const;
const topText = (l: LiftGain) => `Top set ${l.top.weight > 0 ? `${l.top.weight} lb` : "BW"} × ${l.top.reps}`;
</script>

<template>
    <div class="overflow-hidden rounded-control border border-line">
        <dl class="m-0 grid grid-cols-3 divide-x divide-line" :class="lifts.length ? 'border-b border-line' : ''">
            <div v-for="t in tiles" :key="t.label" class="flex min-w-0 flex-col px-3 py-2.5">
                <dt class="text-xs text-fg-muted">{{ t.label }}</dt>
                <dd
                    class="m-0 flex items-center gap-1 truncate text-lg font-semibold tabular-nums"
                    :class="t.trophy ? 'text-accent' : 'text-fg'"
                >
                    <Trophy v-if="t.trophy" aria-hidden="true" class="size-4 shrink-0" />
                    {{ t.value }}
                </dd>
                <dd class="m-0 truncate text-2xs text-fg-muted tabular-nums">{{ t.sub }}</dd>
            </div>
        </dl>
        <ul v-if="lifts.length" class="m-0 grid list-none grid-cols-[minmax(0,1fr)_auto_auto] divide-y divide-line p-0">
            <li v-for="l in lifts" :key="l.key" class="col-span-3 grid grid-cols-subgrid items-center gap-x-2 px-3 py-2">
                <div class="flex min-w-0 flex-1 flex-col">
                    <span class="truncate text-sm text-fg">{{ l.name }}</span>
                    <span class="text-xs text-fg-muted tabular-nums">{{ topText(l) }}</span>
                </div>
                <Badge v-if="l.isPR" tone="accent">
                    <Trophy aria-hidden="true" class="size-3" />
                    PR
                </Badge>
                <span v-else />
                <span class="flex items-center justify-end gap-0.5 whitespace-nowrap text-sm font-medium tabular-nums" :class="toneClass[deltaOf(l).tone]">
                    <ArrowUp v-if="deltaOf(l).tone === 'up'" aria-hidden="true" class="size-3.5" />
                    <ArrowDown v-else-if="deltaOf(l).tone === 'down'" aria-hidden="true" class="size-3.5" />
                    {{ deltaOf(l).text }}
                </span>
            </li>
        </ul>
    </div>
</template>
