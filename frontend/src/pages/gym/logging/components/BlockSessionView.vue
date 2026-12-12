<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { RouteLocationRaw } from "vue-router";
import { Dumbbell, HeartPulse, Layers, PartyPopper, Plus, StretchHorizontal } from "lucide-vue-next";
import type { BlockType, Exercise, LogBlock, NotDueItem } from "~/api/workout/types";
import { Button, Card, EmptyState, Menu, type MenuItem } from "~/shared/ui";
import StepProgress from "~/pages/gym/components/StepProgress.vue";
import { blockSettled, blockStarted, blockTypeLabel, blockWorkDone, buildBlockSteps, nextBlockIndex, onlyBlock } from "../domain/blocks";
import LogBlockSection from "./LogBlockSection.vue";
import { notDueLine } from "~/pages/gym/plans/domain/frequency";

const props = defineProps<{
    workoutName: string;
    dateLabel: string;
    blocks: LogBlock[];
    routineOf?: Record<number, string>;
    setupRoute?: RouteLocationRaw | null;
    addingBlock?: boolean;
    notDue?: NotDueItem[];
    /** The day shown (YYYY-MM-DD), which "next week" in the not-due line is counted from. */
    date: string;
}>();

const emit = defineEmits<{
    (e: "open-exercise", blockId: number, exerciseId: number): void;
    (e: "open-cardio", blockId: number): void;
    (e: "add-exercise", blockId: number, exerciseId: number, exercise?: Exercise): void;
    (e: "remove-exercise", blockId: number, exerciseId: number): void;
    (e: "set-done", blockId: number, done: boolean): void;
    (e: "set-skipped", blockId: number, skipped: boolean): void;
    (e: "set-exercise-skipped", blockId: number, exerciseId: number, skipped: boolean): void;
    (e: "set-mobility", blockId: number, checked: string[]): void;
    (e: "set-mobility-items", blockId: number, items: string[]): void;
    (e: "add-block", type: BlockType): void;
    (e: "finish"): void;
}>();

const steps = computed(() => buildBlockSteps(props.blocks));
const next = computed(() => nextBlockIndex(steps.value));
const doneCount = computed(() => steps.value.filter((s) => s.done || s.skipped).length);
const only = computed(() => onlyBlock(props.blocks));
const allDone = computed(() => (steps.value.length > 0 && next.value === -1) || (only.value != null && blockWorkDone(only.value)));
const currentId = computed(() => steps.value[next.value]?.id ?? null);
const finishedBefore = ref<boolean | null>(null);
watch(
    steps,
    (all) => {
        if (finishedBefore.value === null && all.length) finishedBefore.value = all.every((s) => s.done || s.skipped);
    },
    { immediate: true },
);
watch(allDone, (done) => {
    if (!done) finishedBefore.value = false;
});
const showComplete = computed(() => allDone.value && !finishedBefore.value);


const expanded = ref<Set<number>>(new Set());
const setOpen = (id: number, open: boolean) => {
    const next = new Set(expanded.value);
    if (open) next.add(id);
    else next.delete(id);
    expanded.value = next;
};
watch(
    currentId,
    (id) => {
        if (id != null) setOpen(id, true);
    },
    { immediate: true },
);
watch(
    () => props.blocks.map((b) => b.id),
    (ids, prev) => {
        const before = new Set(prev);
        for (const id of ids) if (!before.has(id)) setOpen(id, true);
    },
);
const toggle = (id: number) => setOpen(id, !expanded.value.has(id));

const settle = (id: number, settled: boolean) => {
    setOpen(id, !settled);
    if (!settled) return;
    const i = props.blocks.findIndex((b) => b.id === id);
    const left = props.blocks.filter((b) => b.id !== id && !blockSettled(b));
    const following = left.find((b) => props.blocks.indexOf(b) > i) ?? left[0];
    if (following) setOpen(following.id, true);
};
const setDone = (id: number, done: boolean) => {
    emit("set-done", id, done);
    settle(id, done);
};
const setSkipped = (id: number, skipped: boolean) => {
    emit("set-skipped", id, skipped);
    settle(id, skipped);
};

const blockTypeItems: MenuItem[] = [
    { key: "mobility", label: blockTypeLabel.mobility, icon: StretchHorizontal },
    { key: "lifts", label: blockTypeLabel.lifts, icon: Dumbbell },
    { key: "cardio", label: blockTypeLabel.cardio, icon: HeartPulse },
];
const addBlock = (key: string) => emit("add-block", key as BlockType);

const emptyTitle = computed(() => (props.setupRoute ? `${props.workoutName || "This plan"} isn't set up yet` : "Nothing planned"));
const emptyDescription = computed(() =>
    props.setupRoute
        ? "It has no blocks. Set up the plan, or add blocks for this workout only."
        : "Add blocks as you go: mobility, lifts or cardio, in any order.",
);

const blockCountLabel = computed(() => `${steps.value.length === 1 ? "block" : "blocks"} done`);
const started = computed(() => props.blocks.some(blockStarted));
const finishLabel = computed(() => (started.value && !allDone.value ? "Finish workout" : "Back to Gym"));
</script>

<template>
    <div class="flex w-full flex-col gap-6">
        <header class="flex flex-col gap-3">
            <div class="flex items-end justify-between gap-3">
                <div class="flex min-w-0 flex-col">
                    <p class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">
                        {{ dateLabel }}
                    </p>
                    <h1 class="m-0 truncate text-xl font-semibold tracking-tight text-fg">
                        {{ workoutName || "Workout" }}
                    </h1>
                </div>
                <p v-if="steps.length > 1" class="m-0 shrink-0 text-sm text-fg-muted tabular-nums">
                    <span class="font-semibold text-fg">{{ doneCount }}</span> / {{ steps.length }} {{ blockCountLabel }}
                </p>
            </div>
            <StepProgress v-if="steps.length > 1" :steps="steps" :next="next" />
        </header>

        <Card v-if="showComplete">
            <div class="flex flex-col gap-4">
                <div class="flex items-center gap-3">
                    <span class="flex size-10 shrink-0 items-center justify-center rounded-full bg-success-soft text-success">
                        <PartyPopper aria-hidden="true" class="size-5" />
                    </span>
                    <div class="flex min-w-0 flex-col">
                        <h2 class="m-0 text-lg font-semibold text-fg">Workout complete</h2>
                        <p v-if="!only" class="m-0 text-sm text-fg-muted tabular-nums">All {{ steps.length }} {{ blockCountLabel }}</p>
                    </div>
                </div>
                <Button variant="primary" size="lg" block @click="emit('finish')">Finish workout</Button>
            </div>
        </Card>

        <Card v-if="!blocks.length" padding="none">
            <EmptyState :icon="Layers" :title="emptyTitle" :description="emptyDescription">
                <template #action>
                    <div class="flex flex-wrap justify-center gap-2">
                        <Menu :items="blockTypeItems" align="center" @select="addBlock">
                            <Button variant="primary" :loading="addingBlock">
                                <template #icon-left><Plus class="size-4" /></template>
                                Add first block
                            </Button>
                        </Menu>
                        <Button v-if="setupRoute" variant="secondary" :to="setupRoute">Set up plan</Button>
                    </div>
                </template>
            </EmptyState>
        </Card>
        <div v-else class="flex flex-col">
            <LogBlockSection
                v-for="b in blocks"
                :key="b.id"
                :block="b"
                :open="expanded.has(b.id)"
                :current="currentId === b.id"
                :single="only != null"
                :routine="routineOf?.[b.id]"
                @toggle="toggle(b.id)"
                @open-exercise="(id: number) => emit('open-exercise', b.id, id)"
                @open-cardio="emit('open-cardio', b.id)"
                @add-exercise="(id: number, ex?: Exercise) => emit('add-exercise', b.id, id, ex)"
                @remove-exercise="(id: number) => emit('remove-exercise', b.id, id)"
                @set-done="(done: boolean) => setDone(b.id, done)"
                @set-skipped="(skipped: boolean) => setSkipped(b.id, skipped)"
                @set-exercise-skipped="(id: number, skipped: boolean) => emit('set-exercise-skipped', b.id, id, skipped)"
                @set-mobility="(checked: string[]) => emit('set-mobility', b.id, checked)"
                @set-mobility-items="(items: string[]) => emit('set-mobility-items', b.id, items)"
            />
            <p v-if="notDue?.length" class="m-0 pt-3 text-sm text-fg-subtle">Not this session: {{ notDueLine(notDue, date) }}</p>
            <div class="flex justify-center pt-3">
                <Menu :items="blockTypeItems" align="center" @select="addBlock">
                    <Button variant="ghost" :loading="addingBlock">
                        <template #icon-left><Plus class="size-4" /></template>
                        Add to this workout
                    </Button>
                </Menu>
            </div>
        </div>

        <Button v-if="!showComplete" variant="secondary" size="lg" block @click="emit('finish')">
            {{ finishLabel }}
        </Button>
    </div>
</template>
