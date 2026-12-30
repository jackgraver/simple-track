<script setup lang="ts">
import { computed, ref } from "vue";
import { Moon, Plus, RotateCw } from "lucide-vue-next";
import { useWorkoutPlansAll, useWorkoutPrograms } from "~/api/workout/queries";
import type { WorkoutPlan } from "~/api/workout/types";
import { DropdownMenu, MenuAction, MenuDisclosure, MenuLabel, MenuSeparator } from "~/shared/ui";
import SwitchPlanMenuItem from "./SwitchPlanMenuItem.vue";

const props = defineProps<{
    current: WorkoutPlan[];
    scheduled: WorkoutPlan[];
    programId: number | null;
    align: "start" | "end";
    disabled: boolean;
}>();
const emit = defineEmits<{ pick: [plans: WorkoutPlan[]] }>();

const isOpen = ref(false);
const showOthers = ref(false);
/** Off, a pick replaces the day's plans; on, it adds or removes that one. */
const combining = ref(false);
const open = computed({
    get: () => isOpen.value,
    set: (next) => {
        if (next && props.disabled) return;
        if (next) showOthers.value = combining.value = false;
        isOpen.value = next;
    },
});

const programsQuery = useWorkoutPrograms();
const plansQuery = useWorkoutPlansAll(isOpen);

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

const isOn = (plan: WorkoutPlan) => props.current.some((p) => p.ID === plan.ID);
const rowProps = (plan: WorkoutPlan) => ({
    plan,
    on: isOn(plan),
    combining: combining.value,
    scheduled: props.scheduled.some((p) => p.ID === plan.ID),
});

function pick(plan: WorkoutPlan) {
    if (!combining.value) {
        if (props.current.length !== 1 || !isOn(plan)) emit("pick", [plan]);
        return;
    }
    emit("pick", isOn(plan) ? props.current.filter((p) => p.ID !== plan.ID) : [...props.current, plan]);
}

function toggleCombining(e: Event) {
    e.preventDefault();
    combining.value = !combining.value;
}

function retry(e: Event) {
    e.preventDefault();
    void plansQuery.refetch();
}
</script>

<template>
    <DropdownMenu v-model:open="open" :align="align" width="md">
        <template #trigger><slot /></template>
        <SwitchPlanMenuItem v-for="p in programPlans" :key="p.ID" v-bind="rowProps(p)" @select="pick(p)" />
        <MenuSeparator v-if="programPlans.length" />
        <MenuAction v-if="current.length" :icon="Moon" @select="emit('pick', [])">Make it a rest day</MenuAction>
        <MenuDisclosure v-model:open="showOthers" label="Other plans" :icon="Plus" :loading="plansQuery.isPending.value">
            <MenuAction v-if="plansQuery.isError.value" :icon="RotateCw" @select="retry">Couldn’t load plans. Retry</MenuAction>
            <div v-for="group in otherGroups" :key="group.id" role="group" :aria-label="group.name">
                <MenuLabel>{{ group.name }}</MenuLabel>
                <SwitchPlanMenuItem v-for="p in group.plans" :key="p.ID" v-bind="rowProps(p)" @select="pick(p)" />
            </div>
            <MenuAction v-if="plansQuery.isSuccess.value && !otherGroups.length" :to="{ name: 'gym-plans' }">
                Create another plan
            </MenuAction>
            <template v-if="current.length">
                <MenuSeparator />
                <MenuAction @select="toggleCombining">
                    <span class="text-sm text-fg-muted">{{ combining ? "Back to switching" : "Add or remove a plan" }}</span>
                </MenuAction>
            </template>
        </MenuDisclosure>
    </DropdownMenu>
</template>
