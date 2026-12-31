<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Check, Layers, Moon, Plus, RotateCw, Undo2 } from "lucide-vue-next";
import { useWorkoutPlansAll, useWorkoutPrograms } from "~/api/workout/queries";
import type { WorkoutLogsPreviousResponse, WorkoutPlan } from "~/api/workout/types";
import { planNames } from "~/pages/gym/plans/domain/week";
import { DropdownMenu, MenuAction, MenuDisclosure, MenuLabel, MenuPages, MenuSeparator, MenuSub, useIsDesktop } from "~/shared/ui";
import type { Ymd } from "~/utils/day";
import SwitchPlanMenuItem from "./SwitchPlanMenuItem.vue";
import { useSwitchPreviews } from "./useSwitchPreviews";

const props = defineProps<{
    date: Ymd;
    /** "today", "Friday". */
    dayName: string;
    current: WorkoutPlan[];
    scheduled: WorkoutPlan[];
    programId: number | null;
    align: "start" | "end";
    disabled: boolean;
}>();
const emit = defineEmits<{ pick: [plans: WorkoutPlan[], preview?: WorkoutLogsPreviousResponse] }>();

/** The server works previews out one after another, so a very long program isn't fetched whole. */
const MAX_PREVIEWS = 10;

const isOpen = ref(false);
const showOthers = ref(false);
const openProgram = ref<number | null>(null);
const multiple = ref(false);
const selection = ref<WorkoutPlan[]>([]);
const open = computed({
    get: () => isOpen.value,
    set: (next) => {
        if (next && props.disabled) return;
        if (next) onOpen();
        isOpen.value = next;
    },
});

const programsQuery = useWorkoutPrograms();
const plansQuery = useWorkoutPlansAll(isOpen);
const previews = useSwitchPreviews(() => props.date);

const programs = computed(() => programsQuery.data.value?.programs ?? []);
const programPlans = computed(() => programs.value.find((p) => p.ID === props.programId)?.plans ?? []);
const otherGroups = computed(() => {
    const plans = plansQuery.data.value?.plans ?? [];
    const known = new Set(programs.value.map((p) => p.ID));
    const loose = plans.filter((p) => !p.workout_program_id || !known.has(p.workout_program_id));
    return [
        ...programs.value
            .filter((p) => p.ID !== props.programId)
            .map((p) => ({ id: p.ID, name: p.name, plans: plans.filter((plan) => plan.workout_program_id === p.ID) })),
        { id: 0, name: "No program", plans: loose },
    ].filter((group) => group.plans.length > 0);
});

const idsOf = (plans: WorkoutPlan[]) => plans.map((p) => p.ID);
const has = (plans: WorkoutPlan[], plan: WorkoutPlan) => plans.some((p) => p.ID === plan.ID);
const isCurrent = (plans: WorkoutPlan[]) =>
    plans.length === props.current.length && plans.every((p) => has(props.current, p));

const singlePlanSwitches = (plans: WorkoutPlan[]) => plans.filter((p) => !isCurrent([p])).map((p) => [p.ID]);

/** A deleted plan has no row to untick, and the server refuses it. */
const selectableCurrent = () => props.current.filter((p) => !p.DeletedAt);

function onOpen() {
    showOthers.value = false;
    openProgram.value = null;
    multiple.value = props.current.length > 1;
    selection.value = selectableCurrent();
    previews.dropStale();
    void previews.load([...singlePlanSwitches(programPlans.value.slice(0, MAX_PREVIEWS)), ...(props.current.length ? [[]] : [])]);
}

const openGroup = computed(() => {
    if (!showOthers.value) return undefined;
    const groups = otherGroups.value;
    return groups.length === 1 ? groups[0] : groups.find((g) => g.id === openProgram.value);
});
const isDesktop = useIsDesktop();
const page = computed(() => (isDesktop.value || otherGroups.value.length === 1 ? undefined : openGroup.value));

function setProgram(id: number, on: boolean) {
    if (on) openProgram.value = id;
    else if (openProgram.value === id) openProgram.value = null;
}

watch(showOthers, (on) => {
    if (!on) openProgram.value = null;
});

watch(
    openGroup,
    (group) => void previews.load(singlePlanSwitches(group?.plans.slice(0, MAX_PREVIEWS) ?? [])),
);

const onPlans = computed(() => (multiple.value ? selection.value : props.current));

const rowProps = (plan: WorkoutPlan) => ({
    plan,
    on: has(onPlans.value, plan),
    multiple: multiple.value,
    planned: has(props.scheduled, plan) ? `Planned for ${props.dayName}` : undefined,
});

function countNote(plans: WorkoutPlan[]) {
    const on = plans.filter((p) => has(onPlans.value, p)).length;
    if (on) return multiple.value ? `${on} selected` : "Current";
    return `${plans.length} ${plans.length === 1 ? "plan" : "plans"}`;
}

const choose = (plans: WorkoutPlan[]) => emit("pick", plans, previews.get(idsOf(plans)));

function onRow(e: Event, plan: WorkoutPlan) {
    if (!multiple.value) {
        if (!isCurrent([plan])) choose([plan]);
        return;
    }
    e.preventDefault();
    selection.value = has(selection.value, plan)
        ? selection.value.filter((p) => p.ID !== plan.ID)
        : [...selection.value, plan];
    if (!isCurrent(selection.value)) void previews.load([idsOf(selection.value)]);
}

function setMultiple(e: Event, on: boolean) {
    e.preventDefault();
    multiple.value = on;
    selection.value = selectableCurrent();
}

function retry(e: Event) {
    e.preventDefault();
    void plansQuery.refetch();
}
</script>

<template>
    <DropdownMenu v-model:open="open" :align="align" width="md">
        <template #trigger><slot /></template>
        <MenuPages :open="!!page" :label="page?.name" @back="openProgram = null">
            <MenuLabel v-if="multiple">Plans for {{ dayName }}</MenuLabel>
            <SwitchPlanMenuItem v-for="p in programPlans" :key="p.ID" v-bind="rowProps(p)" @select="(e) => onRow(e, p)" />
            <MenuSeparator v-if="programPlans.length" />
            <MenuAction v-if="current.length && !multiple" :icon="Moon" @select="choose([])">Make it a rest day</MenuAction>
            <MenuDisclosure
                v-model:open="showOthers"
                label="Other plans"
                :icon="Plus"
                :loading="plansQuery.isPending.value"
                :style="{ '--menu-footer-height': multiple ? '6.25rem' : '0px' }"
            >
                <MenuAction v-if="plansQuery.isError.value" :icon="RotateCw" @select="retry">Couldn’t load plans. Retry</MenuAction>
                <template v-for="group in otherGroups" :key="group.id">
                    <div v-if="otherGroups.length === 1" role="group" :aria-label="group.name">
                        <MenuLabel>{{ group.name }}</MenuLabel>
                        <SwitchPlanMenuItem v-for="p in group.plans" :key="p.ID" v-bind="rowProps(p)" @select="(e) => onRow(e, p)" />
                    </div>
                    <MenuSub
                        v-else
                        :label="group.name"
                        :note="countNote(group.plans)"
                        :open="openProgram === group.id"
                        @update:open="(on) => setProgram(group.id, on)"
                    >
                        <SwitchPlanMenuItem v-for="p in group.plans" :key="p.ID" v-bind="rowProps(p)" @select="(e) => onRow(e, p)" />
                    </MenuSub>
                </template>
                <MenuAction v-if="plansQuery.isSuccess.value && !otherGroups.length" :to="{ name: 'gym-plans' }">
                    Create another plan
                </MenuAction>
            </MenuDisclosure>
            <MenuAction v-if="!multiple" :icon="Layers" @select="(e: Event) => setMultiple(e, true)">Do multiple plans</MenuAction>
            <template #page>
                <SwitchPlanMenuItem v-for="p in page?.plans" :key="p.ID" v-bind="rowProps(p)" @select="(e) => onRow(e, p)" />
            </template>
        </MenuPages>
        <div v-if="multiple" class="sticky -bottom-1 -mx-1 mt-1 -mb-1 border-t border-line bg-surface p-1">
            <MenuAction :icon="Undo2" @select="(e: Event) => setMultiple(e, false)">Pick just one</MenuAction>
            <MenuAction :icon="Check" :disabled="isCurrent(selection)" @select="choose(selection)">
                <span class="font-medium">{{ selection.length ? `Use ${planNames(selection)}` : "Make it a rest day" }}</span>
            </MenuAction>
        </div>
    </DropdownMenu>
</template>
