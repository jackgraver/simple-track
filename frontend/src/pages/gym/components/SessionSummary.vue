<script setup lang="ts">
import { computed } from "vue";
import { Trophy } from "lucide-vue-next";
import { formatMinutes, type SessionSummary } from "~/pages/gym/logging/domain/sessionSummary";

// Before a workout: what to expect (usual time, last time's sets). During and after: what it adds up to.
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

</script>

<template>
    <div class="overflow-hidden rounded-control border border-line">
        <dl class="m-0 grid grid-cols-3 divide-x divide-line lg:grid-cols-1 lg:divide-x-0 lg:divide-y">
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
    </div>
</template>
