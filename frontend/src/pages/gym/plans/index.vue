<script setup lang="ts">
import { useShareAccess, useSwitcherShown } from "~/composables/sharing/owners";
import ModuleOwnerSwitcher from "~/shared/sharing/ModuleOwnerSwitcher.vue";
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { CalendarDays, ChevronRight, Ellipsis, GripVertical, Pencil, Plus, Trash2 } from "lucide-vue-next";
import { getApiErrorMessage } from "~/api/httpError";
import type { WorkoutPlan } from "~/api/workout/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import {
    Badge,
    Button,
    Card,
    EmptyState,
    ErrorState,
    IconButton,
    List,
    ListRow,
    Menu,
    Page,
    Section,
    Select,
    Skeleton,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";
import type { MenuItem } from "~/shared/ui";
import { offsetToDate } from "~/api/workout/dates";
import { useWorkoutPrograms, useWorkoutSchedule } from "~/api/workout/queries";
import {
    useActivateWorkoutProgram,
    useAssignPlanDay,
    useCreateWorkoutPlan,
    useCreateWorkoutProgram,
    useDeleteWorkoutProgram,
    useRenameWorkoutProgram,
    useUnassignPlanDay,
} from "~/api/workout/mutations/routines";
import DayPicker from "./components/DayPicker.vue";
import NameDialog from "./components/NameDialog.vue";
import {
    type DaySlot,
    DAY_NAMES,
    buildWeek,
    formatWeekSummary,
    isPlanSetUp,
    pickDefaultProgram,
    weekSummary,
} from "./domain/week";
import { cadenceLabel, isWeekdayRoutine, nextDue, routineFacts } from "./domain/cadence";
import { parseId } from "./domain/routine";
import { plural } from "~/pages/gym/blocks/plural";
import { todayDate } from "~/utils/today";

const router = useRouter();
const route = useRoute();

// --- data -------------------------------------------------------------------------------------
const { data, isPending, isError, error, refetch } = useWorkoutPrograms();
const showSkeleton = useDelayedFlag(() => isPending.value);
const programs = computed(() => data.value?.programs ?? []);

// `?program=` (set when leaving a routine page) picks which program shows first.
const selectedProgramId = ref<number | null>(parseId(route.query.program));
const program = computed(
    () => programs.value.find((p) => p.ID === selectedProgramId.value) ?? pickDefaultProgram(programs.value),
);
watch(
    () => program.value?.ID,
    (id) => {
        if (id !== undefined) selectedProgramId.value = id;
    },
    { immediate: true },
);
const programModel = computed({
    get: () => selectedProgramId.value ?? "",
    set: (v: number | "") => {
        selectedProgramId.value = v === "" ? null : v;
    },
});
const programOptions = computed(() =>
    programs.value.map((p) => ({
        // The badge beside the select says "Active" for the shown program; the suffix helps inside the open list.
        label: p.is_active && p.ID !== program.value?.ID ? `${p.name} (active)` : p.name,
        value: p.ID,
    })),
);

const plans = computed(() => program.value?.plans ?? []);
const week = computed(() => buildWeek(plans.value, todayDate().getDay()));
const weekdayPlans = computed(() => plans.value.filter(isWeekdayRoutine));
const dayCountPlans = computed(() => plans.value.filter((p) => !isWeekdayRoutine(p)));

const today = computed(() => offsetToDate(0));
const scheduleRange = computed(() =>
    program.value?.is_active && dayCountPlans.value.length ? { from: today.value, to: offsetToDate(-61) } : null,
);
const schedule = useWorkoutSchedule(scheduleRange);
const NEXT = new Intl.DateTimeFormat(undefined, { weekday: "short", day: "numeric", month: "short" });
const nextText = (plan: WorkoutPlan) => {
    if (!scheduleRange.value) return "";
    const key = nextDue(schedule.data.value?.days, plan.ID, today.value);
    if (!key) return "";
    if (key === today.value) return "today";
    const [y, m, d] = key.split("-").map(Number);
    return NEXT.format(new Date(y, m - 1, d));
};
const dayCountMeta = (plan: WorkoutPlan) => {
    const next = nextText(plan);
    return [cadenceLabel(plan), next && `next ${next}`].filter(Boolean).join(" · ");
};
const summary = computed(() => formatWeekSummary(weekSummary(week.value)));

const failToast = (what: string, err: unknown) =>
    toast.push(`${what}: ${getApiErrorMessage(err, "Something went wrong")}`, "error");

const detailRoute = (plan: WorkoutPlan) => ({
    name: "gym-program-day-detail",
    params: { programId: String(program.value?.ID ?? plan.workout_program_id ?? 0), id: String(plan.ID) },
});

// --- program actions ---------------------------------------------------------------------------
const createProgram = useCreateWorkoutProgram();
const renameProgram = useRenameWorkoutProgram();
const deleteProgram = useDeleteWorkoutProgram();
const activateProgram = useActivateWorkoutProgram();
const createPlan = useCreateWorkoutPlan();

const makeActive = async () => {
    if (!program.value) return;
    try {
        await activateProgram.mutateAsync(program.value.ID);
    } catch (err) {
        failToast("Couldn't make the program active", err);
    }
};

type NameDialogMode = "new-program" | "rename-program" | "new-routine";
const nameDialog = ref<{ mode: NameDialogMode; dow: number | null } | null>(null);
const nameDialogOpen = computed({
    get: () => nameDialog.value !== null,
    set: (v: boolean) => {
        if (!v) nameDialog.value = null;
    },
});
const nameDialogCopy = computed(() => {
    const d = nameDialog.value;
    if (d?.mode === "rename-program")
        return { title: "Rename program", label: "Program name", initial: program.value?.name ?? "", confirm: "Rename", placeholder: "" };
    if (d?.mode === "new-routine")
        return {
            title: d.dow === null ? "New routine" : `New routine for ${DAY_NAMES[d.dow]}`,
            label: "Routine name",
            initial: "",
            confirm: "Create",
            placeholder: "e.g. Push, Upper A",
        };
    return { title: "New program", label: "Program name", initial: "", confirm: "Create", placeholder: "e.g. Push Pull Legs" };
});
const nameDialogLoading = computed(
    () => createProgram.isPending.value || renameProgram.isPending.value || createPlan.isPending.value,
);

const onNameSubmit = async (name: string) => {
    const d = nameDialog.value;
    if (!d) return;
    try {
        if (d.mode === "new-program") {
            const res = await createProgram.mutateAsync(name);
            selectedProgramId.value = res.program.ID;
        } else if (d.mode === "rename-program" && program.value) {
            await renameProgram.mutateAsync({ id: program.value.ID, name });
        } else if (d.mode === "new-routine" && program.value) {
            await createPlan.mutateAsync({ programId: program.value.ID, name, dayOfWeek: d.dow });
        }
        nameDialog.value = null;
    } catch (err) {
        failToast(d.mode === "rename-program" ? "Couldn't rename the program" : `Couldn't create ${name}`, err);
    }
};

const removeProgram = async () => {
    const p = program.value;
    if (!p) return;
    const routines = p.plans.length;
    const ok = await dialogManager.confirm({
        title: `Delete ${p.name}?`,
        message: `${routines ? `Also deletes ${plural(routines, "routine")}. ` : ""}Logged workouts stay. This can't be undone.`,
        confirmText: "Delete program",
        tone: "danger",
    });
    if (!ok) return;
    try {
        await deleteProgram.mutateAsync(p.ID);
        toast.push(`Deleted ${p.name}`, "success");
    } catch (err) {
        failToast(`Couldn't delete ${p.name}`, err);
    }
};

const programMenu = computed<MenuItem[]>(() => [
    { key: "rename", label: "Rename program", icon: Pencil },
    { key: "new", label: "New program", icon: Plus },
    {
        key: "delete",
        label: program.value?.is_active ? "Can't delete the active program" : "Delete program",
        icon: Trash2,
        tone: "danger",
        disabled: program.value?.is_active || deleteProgram.isPending.value,
    },
]);
const onProgramMenu = (key: string) => {
    if (key === "delete") return void removeProgram();
    nameDialog.value = { mode: key === "rename" ? "rename-program" : "new-program", dow: null };
};

// --- scheduling ---------------------------------------------------------------------------------
const assign = useAssignPlanDay();
const unassign = useUnassignPlanDay();
// Assign/unassign patch the programs cache at once and roll back with a Retry toast, so no pending state here.
const putOnDay = (plan: WorkoutPlan, dow: number) => assign.mutate({ planId: plan.ID, dayOfWeek: dow });
const makeRest = (plan: WorkoutPlan, dow: number) => unassign.mutate({ planId: plan.ID, dayOfWeek: dow });
/**
 * Drag from one day to another moves the routine: assign the new day, and clear the old one only once
 * that succeeded, so a failed assign (rolled back, toasted) leaves the routine where it was.
 */
const moveDay = (plan: WorkoutPlan, from: number, to: number) => {
    assign
        .mutateAsync({ planId: plan.ID, dayOfWeek: to })
        .then(
            () => unassign.mutate({ planId: plan.ID, dayOfWeek: from }),
            () => {}, // the helper already rolled back and toasted
        );
};

const onDay = (slot: DaySlot, plan: WorkoutPlan) => slot.plans.some((p) => p.ID === plan.ID);
const slotTitle = (slot: DaySlot) => slot.plans.map((p) => p.name).join(" + ");
const slotMeta = (slot: DaySlot) => slot.plans.flatMap(routineFacts).join(" · ");
const slotNeedsSetup = (slot: DaySlot) => slot.plans.some((p) => !isPlanSetUp(p));
const slotLabel = (slot: DaySlot) => `${slot.name}: ${slot.plans.length ? slotTitle(slot) : "rest day"}${canPlan.value ? ". Choose routine" : ""}`;

// The picker stays open so a day can take several routines.
const pickerDow = ref<number | null>(null);
const pickerSlot = computed(() => (pickerDow.value === null ? null : (week.value[pickerDow.value] ?? null)));
const openPicker = (dow: number) => {
    if (canPlan.value) pickerDow.value = dow;
};
const pickerOpen = computed({
    get: () => pickerDow.value !== null,
    set: (v: boolean) => {
        if (!v) pickerDow.value = null;
    },
});
const onPickToggle = (plan: WorkoutPlan) => {
    const slot = pickerSlot.value;
    if (!slot) return;
    void (onDay(slot, plan) ? makeRest(plan, slot.dow) : putOnDay(plan, slot.dow));
};
const onPickRest = () => {
    const slot = pickerSlot.value;
    pickerDow.value = null;
    if (slot) for (const p of slot.plans) void makeRest(p, slot.dow);
};
const onPickCreate = () => {
    const dow = pickerDow.value;
    pickerDow.value = null;
    nameDialog.value = { mode: "new-routine", dow };
};

// Drag and drop (desktop only: the columns only render at lg).
const dragging = ref<{ plan: WorkoutPlan; from: number | null } | null>(null);
const dropTarget = ref<number | "pool" | null>(null);

const onDragStart = (e: DragEvent, plan: WorkoutPlan, from: number | null) => {
    dragging.value = { plan, from };
    e.dataTransfer?.setData("text/plain", String(plan.ID));
    if (e.dataTransfer) e.dataTransfer.effectAllowed = "move";
};
const onDragEnd = () => {
    dragging.value = null;
    dropTarget.value = null;
};
const onDragOver = (e: DragEvent, target: number | "pool") => {
    if (!dragging.value) return;
    e.preventDefault();
    dropTarget.value = target;
};
const onDropDay = (dow: number) => {
    const d = dragging.value;
    onDragEnd();
    if (!d || d.from === dow) return;
    if (!isWeekdayRoutine(d.plan)) {
        toast.push(`${d.plan.name} runs ${cadenceLabel(d.plan).toLowerCase()}. Change that in the routine to put it on a weekday.`);
        return;
    }
    const target = week.value[dow];
    if (target && onDay(target, d.plan)) return;
    void (d.from === null ? putOnDay(d.plan, dow) : moveDay(d.plan, d.from, dow));
};
const onDropPool = () => {
    const d = dragging.value;
    onDragEnd();
    if (d && d.from !== null) void makeRest(d.plan, d.from);
};

const goDetail = (plan: WorkoutPlan) => router.push(detailRoute(plan));
const access = useShareAccess();
const canPlan = computed(() => access.can("gym.plans"));
const switcherShown = useSwitcherShown();
</script>

<template>
    <Page title="Schedule" class="pb-8">
        <template v-if="program" #meta>{{ summary }}</template>
        <template v-if="switcherShown || (program && canPlan)" #actions>
            <ModuleOwnerSwitcher />
            <Button v-if="program && canPlan" variant="primary" class="max-lg:hidden" @click="nameDialog = { mode: 'new-routine', dow: null }">
                <template #icon-left><Plus class="size-4" /></template>
                New routine
            </Button>
        </template>

        <ErrorState v-if="isError" :error="error" title="Couldn't load your programs" @retry="refetch()" />

        <template v-else-if="isPending">
            <div v-if="showSkeleton" class="flex flex-col gap-6" role="status" aria-busy="true">
                <Skeleton height="2.75rem" width="20rem" />
                <SkeletonList :rows="7" class="lg:hidden" />
                <div class="hidden grid-cols-7 gap-3 lg:grid">
                    <Skeleton v-for="n in 7" :key="n" shape="block" height="9rem" />
                </div>
            </div>
        </template>

        <EmptyState
            v-else-if="!program"
            :icon="CalendarDays"
            title="No programs yet"
            description="A program is a set of routines laid out over the week, like Push Pull Legs."
        >
            <template v-if="canPlan" #action>
                <Button variant="primary" @click="nameDialog = { mode: 'new-program', dow: null }">Create a program</Button>
            </template>
        </EmptyState>

        <template v-else>
            <!-- Program bar -->
            <div class="flex items-center gap-2">
                <div class="min-w-0 flex-1 lg:max-w-xs">
                    <Select v-model="programModel" :options="programOptions" aria-label="Program" />
                </div>
                <Badge v-if="program.is_active" tone="success" size="md">Active</Badge>
                <Button v-else-if="canPlan" :loading="activateProgram.isPending.value" @click="makeActive">Make active</Button>
                <Menu v-if="canPlan" :items="programMenu" align="end" @select="onProgramMenu">
                    <IconButton label="Program actions"><Ellipsis /></IconButton>
                </Menu>
            </div>

            <Section title="This week">
                <Card padding="none" class="lg:hidden">
                    <List>
                        <ListRow
                            v-for="slot in week"
                            :key="slot.dow"
                            v-on="canPlan ? { click: () => (pickerDow = slot.dow) } : {}"
                        >
                            <template #leading>
                                <span
                                    class="w-9 text-sm font-medium"
                                    :class="slot.isToday ? 'text-accent' : 'text-fg-muted'"
                                >{{ slot.short }}</span>
                            </template>
                            <span v-if="slot.plans.length" class="font-medium">{{ slotTitle(slot) }}</span>
                            <span v-else class="text-fg-subtle">Rest</span>
                            <template v-if="slot.plans.length" #subtitle>
                                <Badge v-if="slotNeedsSetup(slot)" tone="warn">Not set up</Badge>
                                <template v-else>{{ slotMeta(slot) }}</template>
                            </template>
                            <template #trailing>
                                <Badge v-if="slot.isToday" tone="accent">Today</Badge>
                                <ChevronRight v-if="canPlan && slot.plans.length" class="size-4 text-fg-subtle" aria-hidden="true" />
                                <Plus v-else-if="canPlan" class="size-4 text-fg-subtle" aria-hidden="true" />
                            </template>
                        </ListRow>
                    </List>
                </Card>

                <div class="hidden grid-cols-7 gap-2 lg:grid">
                    <Card
                        v-for="slot in week"
                        :key="slot.dow"
                        padding="sm"
                        fill
                        :role="canPlan ? 'button' : 'group'"
                        :tabindex="canPlan ? 0 : undefined"
                        :aria-label="slotLabel(slot)"
                        class="min-h-36 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                        :class="[
                            canPlan ? 'cursor-pointer' : '',
                            slot.plans.length ? '' : 'border-dashed',
                            dropTarget === slot.dow ? 'outline-2 outline-accent' : '',
                        ]"
                        @click="openPicker(slot.dow)"
                        @keydown.enter.prevent="openPicker(slot.dow)"
                        @keydown.space.prevent="openPicker(slot.dow)"
                        @dragover="onDragOver($event, slot.dow)"
                        @dragleave="dropTarget === slot.dow && (dropTarget = null)"
                        @drop.prevent="onDropDay(slot.dow)"
                    >
                        <div class="flex flex-1 flex-col gap-2">
                            <div class="flex items-center justify-between gap-1">
                                <span class="text-xs font-medium" :class="slot.isToday ? 'text-accent' : 'text-fg-muted'">
                                    {{ slot.short }}
                                </span>
                                <Badge v-if="slot.isToday" tone="accent">Today</Badge>
                            </div>
                            <div
                                v-for="p in slot.plans"
                                :key="p.ID"
                                :draggable="canPlan"
                                class="-mx-1.5 flex items-start gap-1.5 rounded-control px-1.5 py-1 transition-colors duration-100"
                                :class="[
                                    canPlan ? 'cursor-grab hover:bg-surface-3 active:cursor-grabbing' : '',
                                    dragging?.plan.ID === p.ID && dragging.from === slot.dow ? 'opacity-60' : '',
                                ]"
                                @dragstart.stop="onDragStart($event, p, slot.dow)"
                                @dragend="onDragEnd"
                            >
                                <GripVertical v-if="canPlan" class="mt-0.5 size-4 shrink-0 text-fg-subtle" aria-hidden="true" />
                                <div class="flex min-w-0 flex-col gap-1">
                                    <span class="text-sm font-semibold break-words text-fg">{{ p.name }}</span>
                                    <Badge v-if="!isPlanSetUp(p)" tone="warn" class="self-start">Not set up</Badge>
                                    <span v-else class="flex flex-col gap-0.5 text-xs text-fg-muted">
                                        <span v-for="m in routineFacts(p)" :key="m">{{ m }}</span>
                                    </span>
                                </div>
                            </div>
                            <span v-if="!slot.plans.length" class="flex flex-1 items-center justify-center text-xs text-fg-subtle">Rest</span>
                        </div>
                    </Card>
                </div>
            </Section>

            <Section v-if="dayCountPlans.length" title="Every few days">
                <Card padding="none">
                    <List>
                        <ListRow v-for="p in dayCountPlans" :key="p.ID" @click="goDetail(p)">
                            <span class="font-medium">{{ p.name }}</span>
                            <template #subtitle>
                                <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                                    <Badge v-if="!isPlanSetUp(p)" tone="warn">Not set up</Badge>
                                    <span>{{ dayCountMeta(p) }}</span>
                                </span>
                            </template>
                            <template #trailing>
                                <ChevronRight class="size-4 text-fg-subtle" aria-hidden="true" />
                            </template>
                        </ListRow>
                    </List>
                </Card>
            </Section>

            <!-- The program's routine library. A routine can be on several days: drag one onto a day to add
                 that day (desktop), or pick it from a day's sheet. Drop a day here to clear that day. -->
            <Section title="Routines">
                <template v-if="plans.length && canPlan" #actions>
                    <span class="text-xs text-fg-subtle max-lg:hidden">Drag onto a day to add it</span>
                </template>
                <Card
                    padding="none"
                    :class="dropTarget === 'pool' ? 'outline-2 outline-accent' : ''"
                    @dragover="onDragOver($event, 'pool')"
                    @dragleave="dropTarget === 'pool' && (dropTarget = null)"
                    @drop.prevent="onDropPool"
                >
                    <div v-if="plans.length" class="flex flex-wrap content-start gap-2 p-3">
                        <div
                            v-for="p in plans"
                            :key="p.ID"
                            role="button"
                            tabindex="0"
                            :draggable="canPlan"
                            :aria-label="`Open ${p.name}`"
                            class="flex min-h-touch min-w-36 cursor-pointer items-start gap-2 rounded-control border border-line bg-surface-2 px-3 py-2 text-left transition-colors duration-100 hover:bg-surface-3 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                            :class="[
                                canPlan ? 'lg:cursor-grab lg:active:cursor-grabbing' : '',
                                dragging?.plan.ID === p.ID && dragging.from === null ? 'opacity-60' : '',
                            ]"
                            @click="goDetail(p)"
                            @keydown.enter.prevent="goDetail(p)"
                            @dragstart="onDragStart($event, p, null)"
                            @dragend="onDragEnd"
                        >
                            <GripVertical v-if="canPlan" class="mt-0.5 hidden size-4 shrink-0 text-fg-subtle lg:block" aria-hidden="true" />
                            <span class="flex min-w-0 flex-col items-start gap-0.5">
                                <span class="max-w-full truncate text-sm font-medium text-fg">{{ p.name }}</span>
                                <Badge v-if="!isPlanSetUp(p)" tone="warn">Not set up</Badge>
                                <span v-else class="text-xs text-fg-muted">{{ routineFacts(p).join(" · ") }}</span>
                            </span>
                        </div>
                    </div>
                    <EmptyState
                        v-else
                        title="No routines in this program"
                        :description="canPlan ? 'Create a routine, then put it on a day.' : undefined"
                    />
                </Card>
            </Section>

            <Button v-if="canPlan" variant="primary" size="lg" block class="lg:hidden" @click="nameDialog = { mode: 'new-routine', dow: null }">
                <template #icon-left><Plus class="size-4" /></template>
                New routine
            </Button>
        </template>

        <DayPicker
            v-model:open="pickerOpen"
            :day="pickerSlot"
            :plans="weekdayPlans"
            :program-id="program?.ID ?? null"
            @toggle="onPickToggle"
            @rest="onPickRest"
            @create="onPickCreate"
        />
        <NameDialog
            v-model:open="nameDialogOpen"
            :title="nameDialogCopy.title"
            :label="nameDialogCopy.label"
            :initial="nameDialogCopy.initial"
            :placeholder="nameDialogCopy.placeholder"
            :confirm-text="nameDialogCopy.confirm"
            :loading="nameDialogLoading"
            @submit="onNameSubmit"
        />
    </Page>
</template>
