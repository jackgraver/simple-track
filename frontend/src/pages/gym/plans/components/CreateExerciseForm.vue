<script setup lang="ts">
import { onlineManager } from "@tanstack/vue-query";
import { onMounted, ref, useTemplateRef, watch } from "vue";
import { getApiErrorMessage, httpStatus } from "~/api/httpError";
import { useCreateExercise } from "~/api/workout/mutations/routines";
import { DEFAULT_EXERCISE_LOAD_TYPE, type Exercise, type ExerciseLoadType } from "~/api/workout/types";
import { toast } from "~/composables/toast/useToast";
import { Button } from "~/shared/ui";
import CuesField from "./CuesField.vue";
import ExerciseFields from "./ExerciseFields.vue";
import RepRolloverField from "./RepRolloverField.vue";

const props = defineProps<{ initialName: string }>();
const emit = defineEmits<{ created: [exercise: Exercise]; back: [] }>();

const { mutateAsync, isPending } = useCreateExercise();

const name = ref(props.initialName.trim());
const repRollover = ref<number | null>(10);
const loadType = ref<ExerciseLoadType>(DEFAULT_EXERCISE_LOAD_TYPE);
const unilateral = ref(false);
const cues = ref("");
const nameError = ref("");
watch(name, () => (nameError.value = ""));

const form = useTemplateRef("form");
const focusName = () => form.value?.querySelector("input")?.focus();
onMounted(focusName);

const submit = async () => {
    if (isPending.value) return;
    const trimmed = name.value.trim();
    if (!trimmed) {
        nameError.value = "Enter a name";
        focusName();
        return;
    }
    // A new exercise needs the server (names are unique), so it can't wait in the offline queue.
    if (!onlineManager.isOnline()) {
        toast.push("You're offline. Creating an exercise needs a connection.", "error");
        return;
    }
    try {
        const created = await mutateAsync({
            name: trimmed,
            rep_rollover: repRollover.value || 10,
            cues: cues.value.trim(),
            load_type: loadType.value,
            unilateral: unilateral.value,
        });
        emit("created", created);
    } catch (err: unknown) {
        if (httpStatus(err) === 409) {
            nameError.value = "An exercise with this name already exists";
            focusName();
            return;
        }
        toast.push("Failed to create exercise: " + getApiErrorMessage(err, "Something went wrong"), "error");
    }
};
</script>

<template>
    <form ref="form" class="flex flex-col gap-4" @submit.prevent="submit">
        <ExerciseFields
            v-model:name="name"
            v-model:load-type="loadType"
            v-model:unilateral="unilateral"
            :name-error="nameError"
        >
            <RepRolloverField v-model="repRollover" />
        </ExerciseFields>
        <CuesField v-model="cues" />
        <div class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-end">
            <Button variant="ghost" :disabled="isPending" @click="emit('back')">Back</Button>
            <Button type="submit" variant="primary" :loading="isPending">Create and add</Button>
        </div>
    </form>
</template>
