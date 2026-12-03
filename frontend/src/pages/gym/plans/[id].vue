<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useQueryClient } from "@tanstack/vue-query";
import { ArrowDown, ArrowUp, Dumbbell, Ellipsis, GripVertical, HeartPulse, Layers, Pencil, Plus, SearchX, StretchHorizontal, Trash2, X } from "lucide-vue-next";
import { getApiErrorMessage } from "~/api/httpError";
import { workoutKeys } from "~/api/workout/keys";
import { useOnline } from "~/api/online";
import { useWorkoutPrograms } from "~/api/workout/queries";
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
    useUnassignPlanDay,
    useUpdatePlanBlock,
    type CreateBlockVars,
} from "~/api/workout/routines";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import type { BlockType, Exercise, PlanBlock } from "~/types/workout";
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
    Skeleton,
    SkeletonList,
    useDelayedFlag,
    useIsDesktop,
} from "~/shared/ui";
import type { MenuItem } from "~/shared/ui";
import AddExerciseDialog from "./components/AddExerciseDialog.vue";
import CardioBlockEditor from "./components/CardioBlockEditor.vue";
import EditExerciseDialog from "./components/EditExerciseDialog.vue";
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

const route = useRoute();
const router = useRouter();
const queryClient = useQueryClient();
const isDesktop = useIsDesktop();

// --- data -------------------------------------------------------------------------------------
const { data, isPending, isError, error, refetch } = useWorkoutPrograms();
const showSkeleton = useDelayedFlag(() => isPending.value);

const planId = computed(() => parseId(route.params.id));
const programId = computed(() => parseId(route.params.programId));
const found = computed(() => findRoutine(data.value?.programs ?? [], programId.value, planId.value));
const plan = computed(() => found.value?.plan ?? null);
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
    return s === "saved" ? "Saved" : blockSummary(block);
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

const toggleDay = async (t: DayToggle) => {
    const p = plan.value;
    if (!p) return;
    if (!t.on && t.takenBy) {
        const ok = await dialogManager.confirm({
            title: `Move ${t.name} to ${p.name}?`,
            message: `${t.name} is ${t.takenBy.name} now. ${t.takenBy.name} keeps its other days.`,
            confirmText: `Move to ${p.name}`,
            cancelText: "Cancel",
        });
        if (!ok) return;
    }
    if (t.on) unassign.mutate({ planId: p.ID, dayOfWeek: t.dow });
    else assign.mutate({ planId: p.ID, dayOfWeek: t.dow });
};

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
    if (block.type === "lifts") recreate.exercise_ids = (block.exercises ?? []).map((e) => e.ID);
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
    { key: "up", label: "Move up", icon: ArrowUp, disabled: index === 0 },
    { key: "down", label: "Move down", icon: ArrowDown, disabled: index === blocks.value.length - 1 },
    { key: "delete", label: "Delete block", icon: Trash2, tone: "danger" },
];
const onBlockMenu = (key: string, block: PlanBlock, index: number) => {
    if (key === "rename") renamingBlock.value = block;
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

const rowMenu = (block: PlanBlock, index: number): MenuItem[] => [
    { key: "edit", label: "Edit exercise", icon: Pencil },
    { key: "up", label: "Move up", icon: ArrowUp, disabled: index === 0 },
    { key: "down", label: "Move down", icon: ArrowDown, disabled: index === (block.exercises?.length ?? 0) - 1 },
    { key: "remove", label: "Remove from block", icon: X, tone: "danger" },
];
const onRowMenu = (key: string, block: PlanBlock, exercise: Exercise, index: number) => {
    if (key === "edit") openEdit(exercise);
    if (key === "up") moveExercise(block, index, index - 1);
    if (key === "down") moveExercise(block, index, index + 1);
    if (key === "remove") remove(block, exercise);
};

// Drag to reorder inside one block (desktop; the row menu covers keyboard and touch).
const dragBlock = ref<number | null>(null);
const dragFrom = ref<number | null>(null);
const dragOver = ref<number | null>(null);
const onDragStart = (e: DragEvent, block: PlanBlock, index: number) => {
    dragBlock.value = block.id;
    dragFrom.value = index;
    if (e.dataTransfer) {
        e.dataTransfer.effectAllowed = "move";
        e.dataTransfer.setData("text/plain", String(index));
    }
};
const onDragOver = (e: DragEvent, block: PlanBlock, index: number) => {
    if (dragFrom.value === null || dragBlock.value !== block.id) return;
    e.preventDefault();
    dragOver.value = index;
};
const onDragEnd = () => {
    dragBlock.value = null;
    dragFrom.value = null;
    dragOver.value = null;
};
const onDrop = (block: PlanBlock, index: number) => {
    const from = dragBlock.value === block.id ? dragFrom.value : null;
    onDragEnd();
    if (from !== null) moveExercise(block, from, index);
};
const rowDragClass = (block: PlanBlock, index: number) => {
    if (dragBlock.value !== block.id) return "";
    if (dragFrom.value === index) return "opacity-60";
    return dragOver.value === index ? "bg-surface-2" : "";
};
</script>

<template>
    <div class="flex w-full max-w-3xl flex-col gap-6 pb-8 pt-2">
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
            <PageHeader :title="plan.name" inline>
                <template #meta>{{ routineMeta(program, plan) }}</template>
                <template #actions>
                    <Menu :items="routineMenu" align="end" @select="onRoutineMenu">
                        <IconButton label="Routine actions"><Ellipsis /></IconButton>
                    </Menu>
                </template>
            </PageHeader>

            <!-- Days: which weekdays this routine is on. -->
            <section aria-labelledby="routine-days" class="flex flex-col gap-2">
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
                        :aria-label="t.takenBy && !t.on ? `${t.name} (${t.takenBy.name})` : t.name"
                        :title="t.takenBy && !t.on ? `${t.name}: ${t.takenBy.name}` : t.name"
                        class="px-0 aria-pressed:border-accent aria-pressed:text-accent lg:w-14"
                        @click="toggleDay(t)"
                    >
                        {{ t.short }}
                    </Button>
                </div>
                <p v-if="otherDays" class="m-0 text-xs text-fg-subtle">Other routines: {{ otherDays }}</p>
            </section>

            <Card v-if="!blocks.length" padding="none">
                <EmptyState
                    :icon="Layers"
                    title="No blocks yet"
                    description="Build the session from blocks: mobility, lifts and cardio, in the order you do them."
                >
                    <template #action>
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
                        <template #actions>
                            <Button
                                v-if="block.type === 'lifts'"
                                variant="primary"
                                size="sm"
                                class="max-lg:hidden"
                                @click="openAdd(block)"
                            >
                                <template #icon-left><Plus class="size-4" /></template>
                                Add exercise
                            </Button>
                            <Menu :items="blockMenu(blockIndex)" align="end" @select="onBlockMenu($event, block, blockIndex)">
                                <IconButton :label="`${blockTitle(block)} block actions`" size="sm"><Ellipsis /></IconButton>
                            </Menu>
                        </template>

                        <RoutineItemList
                            v-if="block.type === 'mobility'"
                            :items="block.mobility_items ?? []"
                            :label="blockTitle(block)"
                            placeholder="Add a move…"
                            @change="saveMobility(block, $event)"
                        />

                        <CardioBlockEditor v-else-if="block.type === 'cardio'" :block="block" @save="saveCardio(block, $event)" />

                        <template v-else>
                            <Card padding="none">
                                <List v-if="block.exercises?.length">
                                    <ListRow
                                        v-for="(exercise, index) in block.exercises"
                                        :key="exercise.ID"
                                        :draggable="isDesktop ? 'true' : 'false'"
                                        :class="rowDragClass(block, index)"
                                        @click="openEdit(exercise)"
                                        @dragstart="onDragStart($event, block, index)"
                                        @dragover="onDragOver($event, block, index)"
                                        @drop.prevent="onDrop(block, index)"
                                        @dragend="onDragEnd"
                                    >
                                        <template #leading>
                                            <GripVertical class="hidden size-4 cursor-grab text-fg-subtle lg:block" aria-hidden="true" />
                                            <span class="w-5 text-right text-sm text-fg-muted tabular-nums">{{ index + 1 }}</span>
                                        </template>
                                        {{ exercise.name }}
                                        <template #end>
                                            <Menu
                                                :items="rowMenu(block, index)"
                                                align="end"
                                                @select="onRowMenu($event, block, exercise, index)"
                                            >
                                                <IconButton :label="`${exercise.name} actions`" size="sm"><Ellipsis /></IconButton>
                                            </Menu>
                                        </template>
                                    </ListRow>
                                </List>
                                <EmptyState
                                    v-else
                                    :icon="Dumbbell"
                                    title="No lifts yet"
                                    description="Add the exercises for this block, in the order you do them."
                                />
                            </Card>
                            <Button variant="primary" block class="lg:hidden" @click="openAdd(block)">
                                <template #icon-left><Plus class="size-4" /></template>
                                Add exercise
                            </Button>
                        </template>
                    </RoutineStep>
                </div>

                <Menu :items="blockTypeItems" align="start" @select="addBlock">
                    <Button variant="secondary" class="max-lg:w-full lg:self-start" :loading="createBlock.isPending.value">
                        <template #icon-left><Plus class="size-4" /></template>
                        Add block
                    </Button>
                </Menu>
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
