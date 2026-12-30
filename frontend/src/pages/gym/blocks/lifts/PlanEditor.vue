<script setup lang="ts">
import { useQueryClient } from "@tanstack/vue-query";
import { Dumbbell, Pencil, Plus, X } from "lucide-vue-next";
import { workoutKeys } from "~/api/workout/keys";
import {
    useAddBlockExercise,
    useRemoveBlockExercise,
    useReorderBlockExercises,
    useSetPlanExerciseFrequency,
} from "~/api/workout/mutations/routines";
import type { Exercise, Frequency } from "~/api/workout/types";
import { isAdmin } from "~/composables/auth/session";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import AddExerciseDialog from "~/pages/gym/plans/components/AddExerciseDialog.vue";
import EditExerciseDialog from "~/pages/gym/plans/components/EditExerciseDialog.vue";
import FrequencyPicker from "~/pages/gym/plans/components/FrequencyPicker.vue";
import { frequencySummary } from "~/pages/gym/plans/domain/frequency";
import type { PlanEditorEmits, PlanEditorProps } from "~/pages/gym/plans/domain/planEditor";
import { blockTitle, moveItem } from "~/pages/gym/plans/domain/routine";
import { Button, Card, EmptyState, List, ListRow, ReorderList } from "~/shared/ui";

const props = defineProps<PlanEditorProps>();
defineEmits<PlanEditorEmits>();

const queryClient = useQueryClient();
const reorderExercises = useReorderBlockExercises();
const removeExercise = useRemoveBlockExercise();
const addExercise = useAddBlockExercise();
const setExerciseFrequency = useSetPlanExerciseFrequency();

const ids = () => ({ planId: props.plan.ID, blockId: props.block.id });

const saveFrequency = (exercise: Exercise, frequency: Frequency) =>
    setExerciseFrequency.mutate({ ...ids(), exerciseId: exercise.ID, frequency });

const move = (from: number, to: number) => {
    const list = props.block.exercises ?? [];
    const next = moveItem(list, from, to);
    if (next === list) return;
    reorderExercises.mutate({ ...ids(), exerciseIds: next.map((e) => e.ID) });
};

/**
 * Remove now, with Undo straight away (not on success: offline the request waits, and per-call
 * callbacks only fire for the latest call). Undo queues behind the remove (same routine scope) and
 * puts the exercise back in its place. A failed remove rolls back with its own toast.
 */
const remove = (exercise: Exercise) => {
    const target = ids();
    const index = (props.block.exercises ?? []).findIndex((e) => e.ID === exercise.ID);
    removeExercise.mutate({ ...target, exerciseId: exercise.ID });
    toast.push({
        message: `Removed ${exercise.name}`,
        action: {
            label: "Undo",
            onClick: () => addExercise.mutate({ ...target, exercise, index }),
        },
    });
};

const openAdd = () => {
    void dialogManager.custom<boolean>({
        title: `Add to ${blockTitle(props.block)}`,
        component: AddExerciseDialog,
        componentProps: { plan: props.plan, blockId: props.block.id },
    });
};
const openEdit = (exercise: Exercise) => {
    void dialogManager
        .custom<boolean>({ title: `Edit ${exercise.name}`, component: EditExerciseDialog, componentProps: { exercise } })
        .then((ok) => {
            if (ok) void queryClient.invalidateQueries({ queryKey: workoutKeys.programs });
        });
};
</script>

<template>
    <Card padding="none">
        <List v-if="readonly && block.exercises?.length">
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
            @reorder="move"
        >
            <template #default="{ item }">{{ item.name }}</template>
            <template #subtitle="{ item }">{{ frequencySummary(item.frequency, now) }}</template>
            <template #panel="{ item }">
                <FrequencyPicker :name="item.name" :frequency="item.frequency" :now @save="saveFrequency(item, $event)" />
            </template>
            <template #actions="{ item }">
                <Button v-if="isAdmin" @click="openEdit(item)">
                    <template #icon-left><Pencil class="size-4" /></template>
                    Edit exercise
                </Button>
                <Button variant="danger" @click="remove(item)">
                    <template #icon-left><X class="size-4" /></template>
                    Remove
                </Button>
            </template>
            <template #append>
                <ListRow @click="openAdd">
                    <template #leading><Plus class="size-4" aria-hidden="true" /></template>
                    <span class="text-fg-muted">Add exercise</span>
                </ListRow>
            </template>
        </ReorderList>
        <EmptyState
            v-else
            :icon="Dumbbell"
            title="No lifts yet"
            :description="readonly ? undefined : 'Add the exercises for this block, in the order you do them.'"
        >
            <template v-if="!readonly" #action>
                <Button variant="secondary" @click="openAdd">
                    <template #icon-left><Plus class="size-4" /></template>
                    Add exercise
                </Button>
            </template>
        </EmptyState>
    </Card>
</template>
