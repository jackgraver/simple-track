<script setup lang="ts">
import type { Exercise } from "~/types/workout";
import ExerciseProgressionChartPanel from "~/pages/gym/progression/ExerciseProgressionChartPanel.vue";
import { computed, ref, watch } from "vue";
import { Dumbbell } from "lucide-vue-next";
import type { ComboboxOption } from "~/shared/ui";
import { Combobox, EmptyState, ErrorState, PageHeader } from "~/shared/ui";
import { useExerciseSearch } from "~/api/workout/queries";

// The picker searches through the server (ranked, fuzzy). The empty query lists recent/frequent
// exercises, and the most recent one is shown first.
const exerciseSearch = ref("");
const {
    data: results,
    isPending: exercisesLoading,
    isError: exercisesError,
    error: exercisesErr,
    refetch,
    isSlow,
    q,
} = useExerciseSearch(exerciseSearch);

const exercises = computed<Exercise[]>(() => results.value?.exercises ?? []);
const selectedExercise = ref<Exercise | null>(null);
const exerciseId = computed(() => selectedExercise.value?.ID ?? null);

const exerciseOptions = computed<ComboboxOption[]>(() =>
    exercises.value.map((e: Exercise) => ({ label: e.name, value: e.ID })),
);

const onExerciseSelect = (option: ComboboxOption) => {
    selectedExercise.value = exercises.value.find((e) => e.ID === option.value) ?? selectedExercise.value;
};

// Nothing picked yet: start on the first of the recent list.
watch(
    exercises,
    (list) => {
        if (selectedExercise.value == null && !q.value && list.length) selectedExercise.value = list[0]!;
    },
    { immediate: true },
);

/** No exercises at all (not just no match for what's typed). */
const noExercises = computed(() => !exercisesLoading.value && !q.value && exercises.value.length === 0);
</script>

<template>
    <div class="flex flex-col gap-6 py-2 lg:py-4">
        <PageHeader title="Exercise progression" />
        <ErrorState
            v-if="exercisesError && !selectedExercise"
            :error="exercisesErr"
            title="Couldn't load your exercises"
            @retry="refetch()"
        />
        <EmptyState
            v-else-if="noExercises && !selectedExercise"
            :icon="Dumbbell"
            title="No exercises yet"
            description="Create exercises in a workout plan to track progression."
        />
        <template v-else>
            <div class="flex min-w-0 max-w-2xl flex-col gap-2">
                <span class="text-xs font-medium text-fg-muted">Exercise</span>
                <p v-if="selectedExercise" class="m-0 text-base font-medium text-fg">{{ selectedExercise.name }}</p>
                <Combobox
                    :options="exerciseOptions"
                    :filter="false"
                    :stale="isSlow"
                    placeholder="Search exercises…"
                    :loading="exercisesLoading && exerciseOptions.length === 0"
                    :empty-text="exercisesError ? 'Couldn’t search exercises' : 'No matches'"
                    @select="onExerciseSelect"
                    @search="(text: string) => (exerciseSearch = text)"
                />
            </div>
            <ExerciseProgressionChartPanel v-if="exerciseId != null" :exercise-id="exerciseId" />
        </template>
    </div>
</template>
