<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Check, Layers, Moon, Plus, RotateCw, Undo2 } from "lucide-vue-next";
import { useWorkoutPlansAll, useWorkoutPrograms } from "~/api/workout/queries";
import type { WorkoutLogsPreviousResponse, WorkoutPlan } from "~/api/workout/types";
import { planNames } from "~/pages/gym/plans/domain/week";
import { DropdownMenu, MenuAction, MenuDisclosure, MenuLabel, MenuSeparator } from "~/shared/ui";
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

/** Previews lock the day one at a time on the server, so a long list isn't fetched whole. */
const MAX_OTHER_PREVIEWS = 6;

const isOpen = ref(false);
const showOthers = ref(false);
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

function onOpen() {
    showOthers.value = false;
    multiple.value = props.current.length > 1;
    selection.value = [...props.current];
    previews.reset();
    for (const plan of programPlans.value) if (!isCurrent([plan])) previews.load([plan.ID]);
    if (props.current.length) previews.load([]);
}

watch(
    () => showOthers.value && otherGroups.value,
    (groups) => {
        if (!groups) return;
        for (const plan of groups.flatMap((g) => g.plans).slice(0, MAX_OTHER_PREVIEWS)) previews.load([plan.ID]);
    },
);

const rowProps = (plan: WorkoutPlan) => ({
    plan,
    on: has(multiple.value ? selection.value : props.current, plan),
    multiple: multiple.value,
    planned: has(props.scheduled, plan) ? `Planned for ${props.dayName}` : undefined,
});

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
    if (!isCurrent(selection.value)) previews.load(idsOf(selection.value));
}

function setMultiple(e: Event, on: boolean) {
    e.preventDefault();
    multiple.value = on;
    selection.value = [...props.current];
}

function retry(e: Event) {
    e.preventDefault();
    void plansQuery.refetch();
}
</script>

<template>
    <DropdownMenu v-model:open="open" :align="align" width="md">
        <template #trigger><slot /></template>
        <MenuLabel v-if="multiple">Plans for {{ dayName }}</MenuLabel>
        <SwitchPlanMenuItem v-for="p in programPlans" :key="p.ID" v-bind="rowProps(p)" @select="(e) => onRow(e, p)" />
        <MenuSeparator v-if="programPlans.length" />
        <MenuAction v-if="current.length && !multiple" :icon="Moon" @select="choose([])">Make it a rest day</MenuAction>
        <MenuDisclosure v-model:open="showOthers" label="Other plans" :icon="Plus" :loading="plansQuery.isPending.value">
            <MenuAction v-if="plansQuery.isError.value" :icon="RotateCw" @select="retry">Couldn’t load plans. Retry</MenuAction>
            <div v-for="group in otherGroups" :key="group.id" role="group" :aria-label="group.name">
                <MenuLabel>{{ group.name }}</MenuLabel>
                <SwitchPlanMenuItem v-for="p in group.plans" :key="p.ID" v-bind="rowProps(p)" @select="(e) => onRow(e, p)" />
            </div>
            <MenuAction v-if="plansQuery.isSuccess.value && !otherGroups.length" :to="{ name: 'gym-plans' }">
                Create another plan
            </MenuAction>
        </MenuDisclosure>
        <MenuAction v-if="!multiple" :icon="Layers" @select="(e: Event) => setMultiple(e, true)">Do multiple plans</MenuAction>
        <div v-else class="sticky -bottom-1 -mx-1 mt-1 -mb-1 border-t border-line bg-surface p-1">
            <MenuAction :icon="Undo2" @select="(e: Event) => setMultiple(e, false)">Pick just one</MenuAction>
            <MenuAction :icon="Check" :disabled="isCurrent(selection)" @select="choose(selection)">
                <span class="font-medium">{{ selection.length ? `Use ${planNames(selection)}` : "Make it a rest day" }}</span>
            </MenuAction>
        </div>
    </DropdownMenu>
</template>
