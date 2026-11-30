<script setup lang="ts">
import type { ExerciseGroup } from "~/api/workout/api";
import type { ComboboxOption, MenuItem } from "~/shared/ui";
import { ref, computed } from "vue";
import type { Exercise } from "~/types/workout";
import {
    Check,
    Dumbbell,
    Minus,
    MoreVertical,
    PartyPopper,
    SkipForward,
    Trash2,
    Undo2,
} from "lucide-vue-next";
import { Badge, Button, Card, Combobox, EmptyState, IconButton, List, ListRow, Menu } from "~/shared/ui";
import { useExercisesPaginated } from "~/api/workout/queries";
import StepProgress from "~/pages/gym/components/StepProgress.vue";
import { isResolved, nextStepIndex, stepKindLabel, type WorkoutStep } from "../domain/workoutSteps";
import { buildSessionSummary } from "../domain/sessionSummary";
import { formatWeightDelta } from "../exercise/domain/liveLogging";
import { buildUpNext, type UpNextItem } from "../exercise/domain/upNext";
import SessionSummary from "./SessionSummary.vue";

const props = defineProps<{
    workoutName: string;
    dateLabel: string;
    steps: WorkoutStep[];
    exercises: ExerciseGroup[];
    /** When the day was stamped finished, or null while it is open. A finished day is read-only here. */
    completedAt?: string | null;
}>();

const emit = defineEmits<{
    (e: "select-step", step: WorkoutStep): void;
    (e: "add-exercise", exerciseId: number, exercise?: Exercise): void;
    (e: "remove-exercise", index: number): void;
    (e: "skip-step", step: WorkoutStep, skipped: boolean): void;
    (e: "reopen"): void;
    (e: "finish"): void;
}>();

const next = computed(() => nextStepIndex(props.steps));
const doneCount = computed(() => props.steps.filter((s) => s.done).length);
const skippedSteps = computed(() => props.steps.filter((s) => s.skipped));
const allDone = computed(() => props.steps.length > 0 && next.value === -1);
// Finished (stamped) day: summary and what was logged, no way into the logger until "Edit workout".
const finished = computed(() => props.completedAt != null);
const finishedAt = computed(() =>
    props.completedAt
        ? new Date(props.completedAt).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" })
        : "",
);
const rowClick = (s: WorkoutStep) => (finished.value ? {} : { click: () => emit("select-step", s) });

const summary = computed(() => buildSessionSummary(props.exercises));
const hasGains = computed(() => summary.value.lifts.length > 0);

// Unfinished steps in plan order with what the logger will open with (weight, overload, settings):
// the first is "Up next", the rest "Or pick another". Finished steps sit below in their own list.
const upNextItems = computed(() => buildUpNext(props.steps, props.exercises, null));
const upNext = computed(() => upNextItems.value[0] ?? null);
const others = computed(() => upNextItems.value.slice(1));
const doneSteps = computed(() => props.steps.filter((s) => s.done));
const stepFor = (item: UpNextItem) => props.steps.find((s) => s.key === item.key);
const selectItem = (item: UpNextItem, skip = false) => {
    const step = stepFor(item);
    if (!step) return;
    if (skip) emit("skip-step", step, true);
    else emit("select-step", step);
};

const badge = (item: UpNextItem) => {
    const o = item.overload;
    if (o.kind === "up")
        return {
            text: `${o.earned ? "↑ " : ""}${formatWeightDelta(o.delta)}`,
            tone: o.earned ? "success" : "neutral",
        } as const;
    return null;
};
const settingsLine = (item: UpNextItem) =>
    item.machineSettings
        .slice(0, 3)
        .map((s) => `${s.label} ${s.value.trim() || "—"}`)
        .join(" · ");
const otherSubtitle = (item: UpNextItem) =>
    [item.weight != null ? `${item.weight} lb` : null, settingsLine(item) || item.detail].filter(Boolean).join(" · ");

// Add exercise (catalog search, skipping what is already in today's log). Picking one adds it and opens its logger.
const exerciseSearch = ref("");
const { data: exercisesPages, fetchNextPage, hasNextPage, isFetching } = useExercisesPaginated(exerciseSearch);
const catalog = computed(() => exercisesPages.value?.pages.flatMap((p) => p.exercises) ?? []);
const addExercise = (id: number) =>
    emit(
        "add-exercise",
        id,
        catalog.value.find((ex) => ex.ID === id),
    );
const exerciseOptions = computed<ComboboxOption[]>(() => {
    const all = catalog.value;
    const existing = new Set(
        props.exercises.map((g) => g.planned?.ID ?? g.logged?.exercise_id).filter((id): id is number => id != null),
    );
    return all.filter((ex) => !existing.has(ex.ID)).map((ex) => ({ label: ex.name, value: ex.ID }));
});

// Skip = "won't do today" (kept, shown under Skipped); Remove = take the exercise out of the day.
const menuFor = (s: { key: string; kind: string }): MenuItem[] => {
    const step = props.steps.find((x) => x.key === s.key);
    const items: MenuItem[] = [];
    if (step?.skipped) items.push({ key: "unskip", label: "Undo skip", icon: Undo2 });
    else if (step && !step.done) items.push({ key: "skip", label: "Skip today", icon: SkipForward });
    if (s.kind === "lift")
        items.push({ key: "remove", label: "Remove from this workout", icon: Trash2, tone: "danger" });
    return items;
};
const onRowMenu = (s: { key: string }, key: string) => {
    const step = props.steps.find((x) => x.key === s.key);
    if (!step) return;
    if (key === "skip" || key === "unskip") emit("skip-step", step, key === "skip");
    else if (key === "remove" && step.exerciseIndex != null) emit("remove-exercise", step.exerciseIndex);
};
</script>

<template>
    <div class="flex w-full flex-col gap-6">
        <!-- Where you are in the session -->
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
                <p v-if="steps.length" class="m-0 shrink-0 text-sm text-fg-muted tabular-nums">
                    <span class="font-semibold text-fg">{{ doneCount }}</span> / {{ steps.length }} done<template
                        v-if="skippedSteps.length"
                    >
                        · {{ skippedSteps.length }} skipped</template
                    >
                </p>
            </div>
            <StepProgress v-if="steps.length" :steps="steps" :next="next" />
        </header>

        <!-- Up next: the one thing to do now -->
        <section v-if="upNext && !finished" class="flex flex-col gap-2" aria-label="Up next">
            <p class="m-0 text-xs font-semibold uppercase tracking-wide text-accent">
                Up next · {{ stepKindLabel[upNext.kind] }}
            </p>
            <Card as="button" type="button" interactive class="border-fg" @click="selectItem(upNext)">
                <span class="flex flex-col gap-2">
                    <span class="flex items-baseline justify-between gap-3">
                        <span class="min-w-0 truncate text-xl font-semibold text-fg">{{ upNext.name }}</span>
                        <span v-if="upNext.weight != null" class="flex shrink-0 items-center gap-2 tabular-nums">
                            <span class="font-semibold text-fg">{{ upNext.weight }} lb</span>
                            <Badge v-if="badge(upNext)" :tone="badge(upNext)!.tone">{{ badge(upNext)!.text }}</Badge>
                        </span>
                    </span>
                    <span v-if="upNext.detail" class="text-sm text-fg-muted tabular-nums">{{ upNext.detail }}</span>
                    <span v-if="upNext.machineSettings.length" class="flex flex-wrap gap-1.5">
                        <Badge v-for="s in upNext.machineSettings" :key="s.label" variant="outline">
                            {{ s.label }} {{ s.value.trim() || "—" }}
                        </Badge>
                    </span>
                </span>
            </Card>
            <Button variant="ghost" size="sm" class="self-start" @click="selectItem(upNext, true)">
                <SkipForward aria-hidden="true" class="size-4" />
                Skip {{ upNext.name }} today
            </Button>
        </section>
        <Card v-else-if="finished">
            <div class="flex flex-col gap-4">
                <div class="flex items-center gap-3">
                    <span
                        class="flex size-10 shrink-0 items-center justify-center rounded-full bg-success-soft text-success"
                    >
                        <Check aria-hidden="true" class="size-5" />
                    </span>
                    <div class="flex min-w-0 flex-col">
                        <h2 class="m-0 text-lg font-semibold text-fg">Workout done</h2>
                        <p class="m-0 text-sm text-fg-muted tabular-nums">
                            Finished {{ finishedAt }} · {{ doneCount }} logged<template v-if="skippedSteps.length">
                                · {{ skippedSteps.length }} skipped</template
                            >
                        </p>
                    </div>
                </div>
                <div class="flex flex-col gap-2">
                    <Button variant="primary" size="lg" block @click="emit('finish')">Back to Gym</Button>
                    <Button variant="ghost" block @click="emit('reopen')">Edit workout</Button>
                </div>
            </div>
        </Card>
        <Card v-else-if="allDone">
            <div class="flex flex-col gap-4">
                <div class="flex items-center gap-3">
                    <span
                        class="flex size-10 shrink-0 items-center justify-center rounded-full bg-success-soft text-success"
                    >
                        <PartyPopper aria-hidden="true" class="size-5" />
                    </span>
                    <div class="flex min-w-0 flex-col">
                        <h2 class="m-0 text-lg font-semibold text-fg">Workout complete</h2>
                        <p class="m-0 text-sm text-fg-muted tabular-nums">
                            <template v-if="skippedSteps.length"
                                >{{ doneCount }} logged · {{ skippedSteps.length }} skipped</template
                            >
                            <template v-else>All {{ steps.length }} steps logged</template>
                        </p>
                    </div>
                </div>
                <Button variant="primary" size="lg" block @click="emit('finish')">Finish workout</Button>
            </div>
        </Card>

        <!-- After the workout, the payoff comes first; mid-session it sits below the list -->
        <SessionSummary v-if="(allDone || finished) && hasGains" :summary="summary" complete />

        <!-- Everything else: what's left, then what's done -->
        <section v-if="others.length && !finished" aria-label="Also left" class="flex flex-col gap-2">
            <h2 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Or pick another</h2>
            <Card padding="none">
                <List>
                    <ListRow v-for="item in others" :key="item.key" @click="selectItem(item)">
                        {{ item.name }}
                        <template v-if="otherSubtitle(item)" #subtitle>
                            <span class="tabular-nums">{{ otherSubtitle(item) }}</span>
                        </template>
                        <template #end>
                            <Menu :items="menuFor(item)" @select="onRowMenu(item, $event)">
                                <IconButton :label="`More actions for ${item.name}`">
                                    <MoreVertical />
                                </IconButton>
                            </Menu>
                        </template>
                    </ListRow>
                </List>
            </Card>
        </section>
        <EmptyState
            v-if="!steps.length"
            :icon="Dumbbell"
            title="Nothing planned"
            description="Add an exercise below, or pick a plan for this day on the Gym page."
        />

        <section v-if="doneSteps.length" aria-label="Done" class="flex flex-col gap-2">
            <h2 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Done</h2>
            <Card padding="none">
                <List>
                    <ListRow v-for="s in doneSteps" :key="s.key" v-on="rowClick(s)">
                        <template #leading><Check class="size-4 text-success" aria-hidden="true" /></template>
                        <span class="text-fg-muted">{{ s.name }}</span>
                        <span class="sr-only">, done</span>
                        <template v-if="s.detail" #subtitle>
                            <span class="tabular-nums text-fg">{{ s.detail }}</span>
                        </template>
                        <template #end>
                            <Menu
                                v-if="!finished && s.kind === 'lift'"
                                :items="menuFor(s)"
                                @select="onRowMenu(s, $event)"
                            >
                                <IconButton :label="`More actions for ${s.name}`">
                                    <MoreVertical />
                                </IconButton>
                            </Menu>
                            <span v-else aria-hidden="true" class="size-touch lg:size-row" />
                        </template>
                    </ListRow>
                </List>
            </Card>
        </section>

        <section v-if="skippedSteps.length" aria-label="Skipped" class="flex flex-col gap-2">
            <h2 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Skipped</h2>
            <Card padding="none">
                <List>
                    <ListRow v-for="s in skippedSteps" :key="s.key" v-on="rowClick(s)">
                        <template #leading><Minus class="size-4 text-fg-subtle" aria-hidden="true" /></template>
                        <span class="text-fg-muted">{{ s.name }}</span>
                        <span class="sr-only">, skipped</span>
                        <template #end>
                            <Menu v-if="!finished" :items="menuFor(s)" @select="onRowMenu(s, $event)">
                                <IconButton :label="`More actions for ${s.name}`">
                                    <MoreVertical />
                                </IconButton>
                            </Menu>
                            <span v-else aria-hidden="true" class="size-touch lg:size-row" />
                        </template>
                    </ListRow>
                </List>
            </Card>
        </section>

        <Combobox
            v-if="!finished"
            :options="exerciseOptions"
            :has-more="hasNextPage ?? false"
            :loading="isFetching"
            placeholder="Add an exercise…"
            @select="(o: ComboboxOption) => addExercise(o.value as number)"
            @load-more="() => hasNextPage && fetchNextPage()"
            @search="(q: string) => (exerciseSearch = q)"
        />

        <Button v-if="!allDone && !finished" variant="secondary" size="lg" block @click="emit('finish')">
            {{ steps.some(isResolved) ? "Finish workout" : "Back to Gym" }}
        </Button>
    </div>
</template>
