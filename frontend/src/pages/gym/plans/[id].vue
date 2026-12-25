<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useQueryClient } from "@tanstack/vue-query";
import { ArrowDown, ArrowUp, Dumbbell, Ellipsis, HeartPulse, Layers, Pencil, Plus, Repeat, SearchX, StretchHorizontal, Trash2, X } from "lucide-vue-next";
import { getApiErrorMessage } from "~/api/httpError";
import { workoutKeys } from "~/api/workout/keys";
import { useOnline } from "~/api/online";
import { offsetToDate } from "~/api/workout/dates";
import { usePlanSessions, useWorkoutPrograms } from "~/api/workout/queries";
import {
    useAddBlockExercise,
    useAssignPlanDay,
    useCreatePlanBlock,
    useDeletePlanBlock,
    useDeleteRoutine,
    useRemoveBlockExercise,
    useReorderBlockExercises,
    useReorderPlanBlocks,
    useRenameRoutine,
    useRestoreRoutine,
    useSetPlanExerciseFrequency,
    useSetRoutineSchedule,
    useUnassignPlanDay,
    useUpdatePlanBlock,
    type CreateBlockVars,
} from "~/api/workout/mutations/routines";
import { isAdmin } from "~/composables/auth/session";
import { useShareAccess } from "~/composables/sharing/owners";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import type { BlockType, Exercise, Frequency, PlanBlock, PlanSchedule } from "~/api/workout/types";
import {
    Button,
    Card,
    EmptyState,
    ErrorState,
    IconButton,
    List,
    ListRow,
    Menu,
    PageHeader,
    ReorderList,
    Skeleton,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";
import type { MenuItem } from "~/shared/ui";
import AddExerciseDialog from "./components/AddExerciseDialog.vue";
import CadenceEditor from "./components/CadenceEditor.vue";
import CardioBlockEditor from "./components/CardioBlockEditor.vue";
import EditExerciseDialog from "./components/EditExerciseDialog.vue";
import FrequencyPicker from "./components/FrequencyPicker.vue";
import NameDialog from "./components/NameDialog.vue";
import RoutineItemList from "./components/RoutineItemList.vue";
import RoutineStep from "./components/RoutineStep.vue";
import {
    type DayToggle,
    BLOCK_TYPE_NAMES,
    blockSummary,
    blockTitle,
    dayToggles,
    findRoutine,
    formatDays,
    moveItem,
    otherDaysLine,
    parseId,
    routineMeta,
} from "./domain/routine";
import { cadenceLabel, isWeekdayRoutine } from "./domain/cadence";
import { type Now, frequencySummary } from "./domain/frequency";

const access = useShareAccess();
const canPlan = computed(() => access.can("gym.plans"));

const route = useRoute();
const router = useRouter();
const queryClient = useQueryClient();

// --- data -------------------------------------------------------------------------------------
const { data, isPending, isError, error, refetch } = useWorkoutPrograms();
const showSkeleton = useDelayedFlag(() => isPending.value);

const planId = computed(() => parseId(route.params.id));
const programId = computed(() => parseId(route.params.programId));
const found = computed(() => findRoutine(data.value?.programs ?? [], programId.value, planId.value));
const plan = computed(() => found.value?.plan ?? null);
const planSessions = usePlanSessions(() => plan.value?.ID);
const now = computed<Now>(() => ({ today: offsetToDate(0), sessions: planSessions.data.value }));
const program = computed(() => found.value?.program ?? null);
const toggles = computed(() => (plan.value && program.value ? dayToggles(plan.value, program.value.plans) : []));
const otherDays = computed(() => otherDaysLine(toggles.value));

const failToast = (what: string, err: unknown) =>
    toast.push(`${what}: ${getApiErrorMessage(err, "Something went wrong")}`, "error");
const refreshPrograms = () => queryClient.invalidateQueries({ queryKey: workoutKeys.programs });

// Quiet per-block save state ("Saving…" then "Saved" for a moment), shown in the block heading.
type SaveState = "saving" | "saved";
const saveState = ref<Record<number, SaveState | undefined>>({});
const savedTimers = new Map<number, ReturnType<typeof setTimeout>>();
const saveSeq = new Map<number, number>();
const setSaveState = (blockId: number, state: SaveState | undefined) => {
    saveState.value = { ...saveState.value, [blockId]: state };
};
/**
 * The edit is already on screen (optimistic). "Saving…" until the server answers, then "Saved" for a
 * moment. A failure clears the label (the helper rolls back and toasts). Only the latest save per block
 * drives the label.
 */
function saving(blockId: number, run: () => Promise<unknown>) {
    clearTimeout(savedTimers.get(blockId));
    const seq = (saveSeq.get(blockId) ?? 0) + 1;
    saveSeq.set(blockId, seq);
    setSaveState(blockId, "saving");
    run().then(
        () => {
            if (saveSeq.get(blockId) !== seq) return;
            setSaveState(blockId, "saved");
            savedTimers.set(blockId, setTimeout(() => setSaveState(blockId, undefined), 2000));
        },
        () => {
            if (saveSeq.get(blockId) === seq) setSaveState(blockId, undefined);
        },
    );
}
// Offline the save is queued (paused), not slow: say so instead of an endless "Saving…".
const online = useOnline();
const blockMeta = (block: PlanBlock) => {
    const s = saveState.value[block.id];
    if (s === "saving") return online.value ? "Saving…" : "Waiting for connection";
    return s === "saved" ? "Saved" : [blockSummary(block), frequencySummary(block.frequency, now.value)].filter(Boolean).join(" · ");
};

// --- header: rename / delete --------------------------------------------------------------------
const renameRoutine = useRenameRoutine();
const deleteRoutine = useDeleteRoutine();
const restoreRoutine = useRestoreRoutine();
const renameOpen = ref(false);

const routineMenu: MenuItem[] = [
    { key: "rename", label: "Rename", icon: Pencil },
    { key: "delete", label: "Delete routine", icon: Trash2, tone: "danger" },
];
const onRoutineMenu = (key: string) => {
    if (key === "rename") renameOpen.value = true;
    if (key === "delete") void removeRoutine();
};

const onRename = (name: string) => {
    const p = plan.value;
    if (!p) return;
    renameRoutine.mutate({ planId: p.ID, name });
    renameOpen.value = false;
};

/** Soft delete, leave for the schedule, and offer Undo (restore, then come back here). */
const removeRoutine = async () => {
    const p = plan.value;
    const prog = program.value;
    if (!p || !prog) return;
    const back = { name: "gym-program-day-detail", params: { programId: String(prog.ID), id: String(p.ID) } };
    try {
        await deleteRoutine.mutateAsync(p.ID);
    } catch (err) {
        failToast("Couldn't delete the routine", err);
        return;
    }
    await router.push({ name: "gym-plans", query: { program: String(prog.ID) } });
    toast.push({
        message: `Deleted ${p.name}`,
        action: {
            label: "Undo",
            onClick: () => {
                restoreRoutine
                    .mutateAsync(p.ID)
                    .then(() => router.push(back))
                    .catch((err: unknown) => failToast(`Couldn't restore ${p.name}`, err));
            },
        },
    });
};

// --- days ---------------------------------------------------------------------------------------
const assign = useAssignPlanDay();
const unassign = useUnassignPlanDay();

const toggleDay = (t: DayToggle) => {
    const p = plan.value;
    if (!p) return;
    if (t.on) unassign.mutate({ planId: p.ID, dayOfWeek: t.dow });
    else assign.mutate({ planId: p.ID, dayOfWeek: t.dow });
};
const setSchedule = useSetRoutineSchedule();
const saveSchedule = (schedule: PlanSchedule) => {
    const p = plan.value;
    if (p) setSchedule.mutate({ planId: p.ID, schedule });
};

const dayLabel = (t: DayToggle, sep: string) =>
    t.others.length ? `${t.name}${sep}${t.others.map((o) => o.name).join(", ")}` : t.name;

// --- blocks -----------------------------------------------------------------------------------
const blocks = computed(() => plan.value?.blocks ?? []);
const createBlock = useCreatePlanBlock();
const updateBlock = useUpdatePlanBlock();
const deleteBlock = useDeletePlanBlock();
const reorderBlocks = useReorderPlanBlocks();

const blockTypeItems: MenuItem[] = [
    { key: "mobility", label: BLOCK_TYPE_NAMES.mobility, icon: StretchHorizontal },
    { key: "lifts", label: BLOCK_TYPE_NAMES.lifts, icon: Dumbbell },
    { key: "cardio", label: BLOCK_TYPE_NAMES.cardio, icon: HeartPulse },
];
const addBlock = (type: string) => {
    const p = plan.value;
    if (!p) return;
    createBlock.mutate({ planId: p.ID, type: type as BlockType });
};

const moveBlock = (from: number, to: number) => {
    const p = plan.value;
    if (!p) return;
    const next = moveItem(blocks.value, from, to);
    if (next === blocks.value) return;
    reorderBlocks.mutate({ planId: p.ID, blockIds: next.map((b) => b.id) });
};

/** Gone at once, with Undo straight away: Undo recreates the block in its place, queued behind the delete. */
const removeBlock = (block: PlanBlock) => {
    const p = plan.value;
    if (!p) return;
    const position = blocks.value.findIndex((b) => b.id === block.id);
    const recreate: CreateBlockVars = { planId: p.ID, type: block.type, label: block.label, position };
    if (block.frequency) recreate.frequency = block.frequency;
    if (block.type === "lifts") {
        recreate.exercise_ids = (block.exercises ?? []).map((e) => e.ID);
        recreate.exercise_frequency = Object.fromEntries(
            (block.exercises ?? []).filter((e) => (e.frequency?.every_n ?? 1) > 1).map((e) => [e.ID, e.frequency!]),
        );
    }
    if (block.type === "mobility") recreate.mobility_items = block.mobility_items ?? [];
    if (block.type === "cardio") {
        recreate.cardio_type = block.cardio_type ?? "";
        recreate.cardio_minutes = block.cardio_minutes ?? 0;
    }
    deleteBlock.mutate({ planId: p.ID, blockId: block.id });
    toast.push({
        message: `Deleted ${blockTitle(block)}`,
        action: { label: "Undo", onClick: () => createBlock.mutate(recreate) },
    });
};

const renamingBlock = ref<PlanBlock | null>(null);
const renameBlockOpen = computed({
    get: () => renamingBlock.value !== null,
    set: (open) => {
        if (!open) renamingBlock.value = null;
    },
});
const onRenameBlock = (label: string) => {
    const p = plan.value;
    const block = renamingBlock.value;
    renamingBlock.value = null;
    if (!p || !block || label === block.label) return;
    updateBlock.mutate({ planId: p.ID, blockId: block.id, label });
};

const blockMenu = (index: number): MenuItem[] => [
    { key: "rename", label: "Rename block", icon: Pencil },
    { key: "frequency", label: "How often", icon: Repeat },
    { key: "up", label: "Move up", icon: ArrowUp, disabled: index === 0 },
    { key: "down", label: "Move down", icon: ArrowDown, disabled: index === blocks.value.length - 1 },
    { key: "delete", label: "Delete block", icon: Trash2, tone: "danger" },
];
const onBlockMenu = (key: string, block: PlanBlock, index: number) => {
    if (key === "rename") renamingBlock.value = block;
    if (key === "frequency") frequencyBlockId.value = frequencyBlockId.value === block.id ? null : block.id;
    if (key === "up") moveBlock(index, index - 1);
    if (key === "down") moveBlock(index, index + 1);
    if (key === "delete") removeBlock(block);
};

const saveMobility = (block: PlanBlock, items: string[]) => {
    const p = plan.value;
    if (!p) return;
    saving(block.id, () => updateBlock.mutateAsync({ planId: p.ID, blockId: block.id, mobility_items: items }));
};

const saveCardio = (block: PlanBlock, cardio: { type: string; minutes: number }) => {
    const p = plan.value;
    if (!p) return;
    saving(block.id, () =>
        updateBlock.mutateAsync({ planId: p.ID, blockId: block.id, cardio_type: cardio.type, cardio_minutes: cardio.minutes }),
    );
};

// --- how often a block or exercise comes up -------------------------------------------------------
const setExerciseFrequency = useSetPlanExerciseFrequency();
const frequencyBlockId = ref<number | null>(null);
const saveBlockFrequency = (block: PlanBlock, frequency: Frequency) => {
    const p = plan.value;
    if (!p) return;
    saving(block.id, () => updateBlock.mutateAsync({ planId: p.ID, blockId: block.id, frequency }));
};
const saveExerciseFrequency = (block: PlanBlock, exercise: Exercise, frequency: Frequency) => {
    const p = plan.value;
    if (!p) return;
    setExerciseFrequency.mutate({ planId: p.ID, blockId: block.id, exerciseId: exercise.ID, frequency });
};

// --- exercises in a lifts block -----------------------------------------------------------------
const reorderExercises = useReorderBlockExercises();
const removeExercise = useRemoveBlockExercise();
const addExercise = useAddBlockExercise();

const moveExercise = (block: PlanBlock, from: number, to: number) => {
    const p = plan.value;
    const list = block.exercises ?? [];
    if (!p) return;
    const next = moveItem(list, from, to);
    if (next === list) return;
    reorderExercises.mutate({ planId: p.ID, blockId: block.id, exerciseIds: next.map((e) => e.ID) });
};

/**
 * Remove now, with Undo straight away (not on success: offline the request waits, and per-call
 * callbacks only fire for the latest call). Undo queues behind the remove (same routine scope) and
 * puts the exercise back in its place. A failed remove rolls back with its own toast.
 */
const remove = (block: PlanBlock, exercise: Exercise) => {
    const p = plan.value;
    if (!p) return;
    const index = (block.exercises ?? []).findIndex((e) => e.ID === exercise.ID);
    removeExercise.mutate({ planId: p.ID, blockId: block.id, exerciseId: exercise.ID });
    toast.push({
        message: `Removed ${exercise.name}`,
        action: {
            label: "Undo",
            onClick: () => addExercise.mutate({ planId: p.ID, blockId: block.id, exercise, index }),
        },
    });
};

const openAdd = (block: PlanBlock) => {
    const p = plan.value;
    if (!p) return;
    void dialogManager.custom<boolean>({
        title: `Add to ${blockTitle(block)}`,
        component: AddExerciseDialog,
        componentProps: { plan: p, blockId: block.id },
    });
};
const openEdit = (exercise: Exercise) => {
    void dialogManager
        .custom<boolean>({ title: `Edit ${exercise.name}`, component: EditExerciseDialog, componentProps: { exercise } })
        .then((ok) => {
            if (ok) void refreshPrograms();
        });
};

</script>

<template>
    <div class="flex w-full max-w-3xl flex-col gap-6 pb-8 lg:pt-4">
        <ErrorState v-if="isError" :error="error" title="Couldn't load this routine" @retry="refetch()" />

        <template v-else-if="isPending">
            <div v-if="showSkeleton" class="flex flex-col gap-6" role="status" aria-busy="true">
                <Skeleton height="2.5rem" width="12rem" />
                <Skeleton height="2.75rem" />
                <SkeletonList :rows="4" :leading="false" />
            </div>
        </template>

        <EmptyState
            v-else-if="!plan || !program"
            :icon="SearchX"
            :title="planId === null ? 'Invalid routine link' : 'Routine not found'"
            description="It may have been deleted."
        >
            <template #action>
                <Button :to="{ name: 'gym-plans' }">Back to schedule</Button>
            </template>
        </EmptyState>

        <template v-else>
            <PageHeader :title="plan.name">
                <template #meta>{{ routineMeta(program, plan) }}</template>
                <template v-if="canPlan" #actions>
                    <Menu :items="routineMenu" align="end" @select="onRoutineMenu">
                        <IconButton label="Routine actions"><Ellipsis /></IconButton>
                    </Menu>
                </template>
            </PageHeader>

            <section aria-label="Schedule" class="flex flex-col gap-4">
                <CadenceEditor v-if="canPlan" :plan="plan" :active="program.is_active" @save="saveSchedule" />
                <p v-else-if="cadenceLabel(plan)" class="m-0 text-sm text-fg-muted">{{ cadenceLabel(plan) }}</p>
                <div v-if="isWeekdayRoutine(plan)" class="flex flex-col gap-2">
                    <div class="flex items-baseline justify-between gap-3">
                        <h2 id="routine-days" class="m-0 text-sm font-medium text-fg-muted">Days</h2>
                        <span class="text-sm text-fg-muted">{{ formatDays(toggles) }}</span>
                    </div>
                    <div class="grid grid-cols-7 gap-1 lg:flex lg:gap-2">
                        <Button
                            v-for="t in toggles"
                            :key="t.dow"
                            size="sm"
                            :variant="t.on ? 'secondary' : 'ghost'"
                            :aria-pressed="t.on"
                            :disabled="!canPlan"
                            :aria-label="dayLabel(t, ', also ')"
                            :title="dayLabel(t, ': also ')"
                            class="px-0 aria-pressed:border-accent aria-pressed:text-accent lg:w-14"
                            @click="toggleDay(t)"
                        >
                            {{ t.short }}
                        </Button>
                    </div>
                    <p v-if="otherDays" class="m-0 text-xs text-fg-subtle">Other routines: {{ otherDays }}</p>
                </div>
            </section>

            <Card v-if="!blocks.length" padding="none">
                <EmptyState
                    :icon="Layers"
                    title="No blocks yet"
                    :description="canPlan ? 'Build the session from blocks: mobility, lifts and cardio, in the order you do them.' : undefined"
                >
                    <template v-if="canPlan" #action>
                        <Menu :items="blockTypeItems" align="center" @select="addBlock">
                            <Button variant="primary" :loading="createBlock.isPending.value">
                                <template #icon-left><Plus class="size-4" /></template>
                                Add first block
                            </Button>
                        </Menu>
                    </template>
                </EmptyState>
            </Card>

            <div v-else class="flex flex-col gap-6">
                <div class="flex flex-col">
                    <RoutineStep
                        v-for="(block, blockIndex) in blocks"
                        :key="block.id"
                        :step="blockIndex + 1"
                        :title="blockTitle(block)"
                        :meta="blockMeta(block)"
                        :last="blockIndex === blocks.length - 1"
                    >
                        <template v-if="canPlan" #actions>
                            <Menu :items="blockMenu(blockIndex)" align="end" @select="onBlockMenu($event, block, blockIndex)">
                                <IconButton :label="`${blockTitle(block)} block actions`" size="sm"><Ellipsis /></IconButton>
                            </Menu>
                        </template>

                        <Card v-if="frequencyBlockId === block.id">
                            <div class="flex flex-col gap-4">
                                <FrequencyPicker :name="blockTitle(block)" :frequency="block.frequency" :now @save="saveBlockFrequency(block, $event)" />
                                <div class="flex justify-end">
                                    <Button @click="frequencyBlockId = null">Done</Button>
                                </div>
                            </div>
                        </Card>

                        <RoutineItemList
                            v-if="block.type === 'mobility'"
                            :items="block.mobility_items ?? []"
                            :label="blockTitle(block)"
                            :readonly="!canPlan"
                            @change="saveMobility(block, $event)"
                        />

                        <!-- Without write access the heading's summary (type, minutes) is all there is to a cardio block. -->
                        <CardioBlockEditor v-else-if="block.type === 'cardio' && canPlan" :block="block" @save="saveCardio(block, $event)" />

                        <Card v-else-if="block.type === 'lifts'" padding="none">
                            <List v-if="!canPlan && block.exercises?.length">
                                <ListRow v-for="(e, i) in block.exercises" :key="e.ID">
                                    <template #leading><span class="w-5 text-right text-sm tabular-nums">{{ i + 1 }}</span></template>
                                    {{ e.name }}
                                </ListRow>
                            </List>
                            <ReorderList
                                v-else-if="block.exercises?.length"
                                :items="block.exercises"
                                :item-key="(e) => e.ID"
                                :item-label="(e) => e.name"
                                numbered
                                @reorder="(from, to) => moveExercise(block, from, to)"
                            >
                                <template #default="{ item }">{{ item.name }}</template>
                                <template #subtitle="{ item }">{{ frequencySummary(item.frequency, now) }}</template>
                                <template #panel="{ item }">
                                    <FrequencyPicker :name="item.name" :frequency="item.frequency" :now @save="saveExerciseFrequency(block, item, $event)" />
                                </template>
                                <template #actions="{ item }">
                                    <Button v-if="isAdmin" @click="openEdit(item)">
                                        <template #icon-left><Pencil class="size-4" /></template>
                                        Edit exercise
                                    </Button>
                                    <Button variant="danger" @click="remove(block, item)">
                                        <template #icon-left><X class="size-4" /></template>
                                        Remove
                                    </Button>
                                </template>
                                <template #append>
                                    <ListRow @click="openAdd(block)">
                                        <template #leading><Plus class="size-4" aria-hidden="true" /></template>
                                        <span class="text-fg-muted">Add exercise</span>
                                    </ListRow>
                                </template>
                            </ReorderList>
                            <EmptyState
                                v-else
                                :icon="Dumbbell"
                                title="No lifts yet"
                                :description="canPlan ? 'Add the exercises for this block, in the order you do them.' : undefined"
                            >
                                <template v-if="canPlan" #action>
                                    <Button variant="secondary" @click="openAdd(block)">
                                        <template #icon-left><Plus class="size-4" /></template>
                                        Add exercise
                                    </Button>
                                </template>
                            </EmptyState>
                        </Card>
                    </RoutineStep>
                </div>

                <div v-if="canPlan" class="grid grid-cols-[1.5rem_1fr] gap-x-2 lg:gap-x-3">
                    <div class="col-start-2 flex justify-center">
                        <Menu :items="blockTypeItems" align="center" @select="addBlock">
                            <Button variant="primary" :loading="createBlock.isPending.value">
                                <template #icon-left><Plus class="size-4" /></template>
                                Add block
                            </Button>
                        </Menu>
                    </div>
                </div>
            </div>

            <NameDialog
                :open="renameBlockOpen"
                title="Rename block"
                label="Block name"
                :initial="renamingBlock?.label ?? ''"
                :placeholder="renamingBlock ? BLOCK_TYPE_NAMES[renamingBlock.type] : ''"
                optional
                @update:open="renameBlockOpen = $event"
                @submit="onRenameBlock"
            />


            <NameDialog
                v-model:open="renameOpen"
                title="Rename routine"
                label="Routine name"
                :initial="plan.name"
                confirm-text="Rename"
                :loading="renameRoutine.isPending.value"
                @submit="onRename"
            />
        </template>
    </div>
</template>
