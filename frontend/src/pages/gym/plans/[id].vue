<script setup lang="ts">
import { type Component, computed, ref, useTemplateRef } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowDown, ArrowUp, Ellipsis, Layers, Pencil, Plus, Repeat, SearchX, Trash2 } from "lucide-vue-next";
import { getApiErrorMessage } from "~/api/httpError";
import { useOnline } from "~/api/online";
import { offsetToDate } from "~/utils/today";
import { usePlanSessions, useWorkoutPrograms } from "~/api/workout/queries";
import {
    useAssignPlanDay,
    useCreatePlanBlock,
    useDeletePlanBlock,
    useDeleteRoutine,
    useReorderPlanBlocks,
    useRenameRoutine,
    useRestoreRoutine,
    useSetRoutineSchedule,
    useUnassignPlanDay,
    useUpdatePlanBlock,
    type CreateBlockVars,
} from "~/api/workout/mutations/routines";
import { useShareAccess } from "~/composables/sharing/owners";
import { toast } from "~/composables/toast/useToast";
import type { BlockType, PlanBlock, PlanBlockConfig, PlanSchedule } from "~/api/workout/types";
import {
    Button,
    Card,
    EmptyState,
    ErrorState,
    IconButton,
    Menu,
    PageHeader,
    Skeleton,
    SkeletonList,
    Sortable,
    SortableItem,
    useDelayedFlag,
} from "~/shared/ui";
import type { MenuItem, MenuItemGroup } from "~/shared/ui";
import CardioPlanEditor from "~/pages/gym/blocks/cardio/PlanEditor.vue";
import { BLOCK_KINDS, blockPickerItems } from "~/pages/gym/blocks/kinds";
import LiftsPlanEditor from "~/pages/gym/blocks/lifts/PlanEditor.vue";
import MobilityPlanEditor from "~/pages/gym/blocks/mobility/PlanEditor.vue";
import CadenceEditor from "./components/CadenceEditor.vue";
import FrequencyPicker from "./components/FrequencyPicker.vue";
import NameDialog from "./components/NameDialog.vue";
import RoutineStep from "./components/RoutineStep.vue";
import { useFoldWhileDragging } from "./components/useFoldWhileDragging";
import {
    type DayToggle,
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

const addBlock = (type: string) => {
    const p = plan.value;
    if (!p) return;
    createBlock.mutate({ planId: p.ID, type: type as BlockType });
};

const { folded, hold } = useFoldWhileDragging(useTemplateRef("blockList"));

const moveAnnouncement = ref("");
const moveBlock = (from: number, to: number) => {
    const p = plan.value;
    if (!p) return;
    const next = moveItem(blocks.value, from, to);
    const moved = blocks.value[from];
    if (next === blocks.value || !moved) return;
    moveAnnouncement.value = `${blockTitle(moved)} moved to number ${to + 1}`;
    reorderBlocks.mutate({ planId: p.ID, blockIds: next.map((b) => b.id) });
};

/** Gone at once, with Undo straight away: Undo recreates the block in its place, queued behind the delete. */
const removeBlock = (block: PlanBlock) => {
    const p = plan.value;
    if (!p) return;
    const position = blocks.value.findIndex((b) => b.id === block.id);
    const recreate: CreateBlockVars = {
        ...BLOCK_KINDS[block.type].recreateFields(block),
        planId: p.ID,
        type: block.type,
        label: block.label,
        position,
    };
    if (block.frequency) recreate.frequency = block.frequency;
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

const blockMenu = (index: number): MenuItemGroup[] => [
    {
        items: [
            { key: "rename", label: "Rename block", icon: Pencil },
            { key: "frequency", label: "How often", icon: Repeat },
        ],
    },
    {
        items: [
            { key: "up", label: "Move up", icon: ArrowUp, disabled: index === 0 },
            { key: "down", label: "Move down", icon: ArrowDown, disabled: index === blocks.value.length - 1 },
        ],
    },
    { items: [{ key: "delete", label: "Delete block", icon: Trash2, tone: "danger" }] },
];
const onBlockMenu = (key: string, block: PlanBlock, index: number) => {
    if (key === "rename") renamingBlock.value = block;
    if (key === "frequency") frequencyBlockId.value = frequencyBlockId.value === block.id ? null : block.id;
    if (key === "up") moveBlock(index, index - 1);
    if (key === "down") moveBlock(index, index + 1);
    if (key === "delete") removeBlock(block);
};

const PLAN_EDITORS: Record<BlockType, Component> = {
    mobility: MobilityPlanEditor,
    lifts: LiftsPlanEditor,
    cardio: CardioPlanEditor,
};

const saveBlock = (block: PlanBlock, config: PlanBlockConfig) => {
    const p = plan.value;
    if (!p) return;
    saving(block.id, () => updateBlock.mutateAsync({ planId: p.ID, blockId: block.id, ...config }));
};

const frequencyBlockId = ref<number | null>(null);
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
                        <Menu :items="blockPickerItems" align="center" @select="addBlock">
                            <Button variant="primary" :loading="createBlock.isPending.value">
                                <template #icon-left><Plus class="size-4" /></template>
                                Add first block
                            </Button>
                        </Menu>
                    </template>
                </EmptyState>
            </Card>

            <div v-else class="flex flex-col gap-6">
                <p class="sr-only" aria-live="polite">{{ moveAnnouncement }}</p>
                <Sortable @reorder="moveBlock">
                    <div ref="blockList" class="flex flex-col [overflow-anchor:none]" :class="{ '-mx-2': folded }">
                        <SortableItem
                            v-for="(block, blockIndex) in blocks"
                            v-slot="{ position }"
                            :id="block.id"
                            :key="block.id"
                            :index="blockIndex"
                            :disabled="!canPlan"
                            as-child
                            variant="row"
                            handle="[data-step-handle]"
                            @held="hold"
                        >
                            <RoutineStep
                                :step="position + 1"
                                :title="blockTitle(block)"
                                :meta="blockMeta(block)"
                                :last="position === blocks.length - 1"
                                :movable="canPlan"
                                :folded
                            >
                                <template v-if="canPlan" #actions>
                                    <Menu :items="blockMenu(blockIndex)" align="end" @select="onBlockMenu($event, block, blockIndex)">
                                        <IconButton :label="`${blockTitle(block)} block actions`" size="sm"><Ellipsis /></IconButton>
                                    </Menu>
                                </template>

                                <Card v-if="frequencyBlockId === block.id">
                                    <div class="flex flex-col gap-4">
                                        <FrequencyPicker :name="blockTitle(block)" :frequency="block.frequency" :now @save="saveBlock(block, { frequency: $event })" />
                                        <div class="flex justify-end">
                                            <Button @click="frequencyBlockId = null">Done</Button>
                                        </div>
                                    </div>
                                </Card>

                                <component
                                    :is="PLAN_EDITORS[block.type]"
                                    :plan
                                    :block
                                    :now
                                    :readonly="!canPlan"
                                    @save="saveBlock(block, $event)"
                                />
                            </RoutineStep>
                        </SortableItem>
                    </div>
                </Sortable>

                <div v-if="canPlan" class="grid grid-cols-[1.5rem_1fr] gap-x-2 lg:gap-x-3">
                    <div class="col-start-2 flex justify-center">
                        <Menu :items="blockPickerItems" align="center" @select="addBlock">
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
                :placeholder="renamingBlock ? BLOCK_KINDS[renamingBlock.type].label : ''"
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
