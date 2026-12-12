<script setup lang="ts">
import { onlineManager } from "@tanstack/vue-query";
import { getApiErrorMessage } from "~/api/httpError";
import type { Exercise, WorkoutPlan } from "~/api/workout/types";
import SearchList from "~/shared/SearchList.vue";
import { toast } from "~/composables/toast/useToast";
import { useAddBlockExercise, useCreateExercise } from "~/api/workout/mutations/routines";

const props = defineProps<{
    plan: WorkoutPlan;
    blockId: number;
    onResolve?: (result: boolean) => void;
    onCancel?: () => void;
}>();

const addToPlan = useAddBlockExercise();
const createExerciseMutation = useCreateExercise();

/** Optimistic: the row is in the block at once and the dialog closes; a failure rolls back with Retry. */
const addExerciseToPlan = async (exercise: Exercise): Promise<boolean> => {
    addToPlan.mutate({ planId: props.plan.ID, blockId: props.blockId, exercise });
    props.onResolve?.(true);
    return true;
};

const createExercise = async (name: string) => {
    if (!name.trim()) return false;
    // A new exercise needs the server (names are unique), so it can't wait in the offline queue.
    if (!onlineManager.isOnline()) {
        toast.push("You're offline. Creating an exercise needs a connection; pick one from the list instead.", "error");
        return false;
    }
    try {
        // Create and add in one step: typing a name that isn't in the library means "this one".
        const created = await createExerciseMutation.mutateAsync({ name: name.trim(), rep_rollover: 10, cues: "" });
        return addExerciseToPlan(created);
    } catch (err: unknown) {
        const message = getApiErrorMessage(err, "Something went wrong");
        toast.push("Failed to create exercise: " + message, "error");
        return false;
    }
};
</script>

<template>
    <div class="flex max-h-[60vh] min-h-72 flex-col">
        <SearchList
            route="workout/exercises/all"
            :onSelect="addExerciseToPlan"
            :onCreate="createExercise"
            create-label="Create and add"
            :existing="plan.exercises.map((e) => e.ID)"
            auto-focus
        />
    </div>
</template>
