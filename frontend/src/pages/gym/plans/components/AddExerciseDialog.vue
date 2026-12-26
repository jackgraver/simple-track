<script setup lang="ts">
import { ref } from "vue";
import type { Exercise, WorkoutPlan } from "~/api/workout/types";
import SearchList from "~/shared/SearchList.vue";
import { useAddBlockExercise } from "~/api/workout/mutations/routines";
import CreateExerciseForm from "./CreateExerciseForm.vue";

const props = defineProps<{
    plan: WorkoutPlan;
    blockId: number;
    onResolve?: (result: boolean) => void;
    onCancel?: () => void;
}>();

const addToPlan = useAddBlockExercise();

const step = ref<"search" | "create">("search");
const typedName = ref("");

/** Optimistic: the row is in the block at once and the dialog closes; a failure rolls back with Retry. */
const addExerciseToPlan = async (exercise: Exercise): Promise<boolean> => {
    addToPlan.mutate({ planId: props.plan.ID, blockId: props.blockId, exercise });
    props.onResolve?.(true);
    return true;
};

const openCreate = async (name: string) => {
    typedName.value = name;
    step.value = "create";
    return false;
};
</script>

<template>
    <CreateExerciseForm
        v-if="step === 'create'"
        :initial-name="typedName"
        @created="addExerciseToPlan"
        @back="step = 'search'"
    />
    <div v-else class="flex max-h-[60vh] min-h-72 flex-col">
        <SearchList
            route="workout/exercises/all"
            :initial-search="typedName"
            :onSelect="addExerciseToPlan"
            :onCreate="openCreate"
            create-label="Create and add"
            :existing="plan.exercises.map((e) => e.ID)"
            auto-focus
        />
    </div>
</template>
