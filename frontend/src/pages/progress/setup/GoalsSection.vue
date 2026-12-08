<script setup lang="ts">
import { ArrowDown, ArrowUp, ChevronDown, GripVertical, Trash2, X } from "lucide-vue-next";
import { computed, ref } from "vue";
import { useCreateGoal, useDeleteGoal, useLiftGoals, useReorderGoals, useUpdateGoal } from "~/api/progress/queries";
import type { LiftGoal } from "~/api/progress/types";
import { plateConfigFor } from "~/shared/plates/plates";
import type { ExerciseLoadType } from "~/types/workout";
import { useExerciseSearchPages } from "~/api/workout/queries";
import { toast } from "~/composables/toast/useToast";
import {
    Button,
    Card,
    Combobox,
    EmptyState,
    ErrorState,
    Field,
    IconButton,
    List,
    ListRow,
    NumberField,
    Section,
    SkeletonList,
    Sortable,
    SortableItem,
    useDelayedFlag,
    type ComboboxOption,
} from "~/shared/ui";
import GoalWeightInput from "./GoalWeightInput.vue";
import { goalLabel, hasErrors, movedGoalIds, validateGoal } from "./domain/setup";

const goalsQuery = useLiftGoals();
const showSkeleton = useDelayedFlag(goalsQuery.isPending);
const create = useCreateGoal();
const update = useUpdateGoal();
const remove = useDeleteGoal();
const reorder = useReorderGoals();

const goals = computed(() => [...(goalsQuery.data.value ?? [])].sort((a, b) => a.position - b.position || a.ID - b.ID));

// ---- add
const search = ref("");
const exclude = computed(() => goals.value.map((g) => g.exercise_id));
const catalog = useExerciseSearchPages(search, exclude);
const options = computed<ComboboxOption[]>(() => catalog.items.value.map((ex) => ({ label: ex.name, value: ex.ID })));
const picked = ref<{ id: number; name: string; load_type?: ExerciseLoadType; base_weight?: number | null } | null>(null);
const pickedPlates = computed(() => (picked.value ? plateConfigFor(picked.value) : null));
const weight = ref<number | null>(null);
const reps = ref<number | null>(5);
const tried = ref(false);
const errors = computed(() => validateGoal({ exerciseId: picked.value?.id ?? null, weight: weight.value, reps: reps.value }, { needsExercise: true }));

function pick(o: ComboboxOption) {
    const ex = catalog.items.value.find((e) => e.ID === o.value);
    picked.value = { id: o.value as number, name: o.label, load_type: ex?.load_type, base_weight: ex?.base_weight };
    weight.value = null;
}

function add() {
    tried.value = true;
    if (hasErrors(errors.value) || !picked.value || weight.value == null || reps.value == null) return;
    create.mutate(
        { exercise_id: picked.value.id, weight_lbs: weight.value, reps: reps.value },
        {
            onSuccess: () => {
                picked.value = null;
                weight.value = null;
                reps.value = 5;
                tried.value = false;
                search.value = "";
            },
        },
    );
}

// ---- open row
const openId = ref<number | null>(null);
const editWeight = ref<number | null>(null);
const editReps = ref<number | null>(null);
const editTried = ref(false);
const editErrors = computed(() => validateGoal({ exerciseId: null, weight: editWeight.value, reps: editReps.value }, { needsExercise: false }));

function toggle(g: LiftGoal) {
    if (openId.value === g.ID) {
        openId.value = null;
        return;
    }
    openId.value = g.ID;
    editWeight.value = g.weight_lbs;
    editReps.value = g.reps;
    editTried.value = false;
}

function save(g: LiftGoal) {
    editTried.value = true;
    if (hasErrors(editErrors.value) || editWeight.value == null || editReps.value == null) return;
    update.mutate(
        { id: g.ID, body: { weight_lbs: editWeight.value, reps: editReps.value } },
        { onSuccess: () => (openId.value = null) },
    );
}

function del(g: LiftGoal) {
    remove.mutate(g.ID, {
        onSuccess: () => {
            if (openId.value === g.ID) openId.value = null;
            toast.push(`Removed ${g.exercise_name}`, "success");
        },
    });
}

function move(from: number, to: number) {
    const ids = movedGoalIds(goals.value, from, to);
    if (ids) reorder.mutate({ ids });
}
</script>

<template>
    <Section title="Goal lifts">
        <ErrorState v-if="goalsQuery.isError.value" title="Couldn't load goals" :error="goalsQuery.error.value" @retry="goalsQuery.refetch()" />
        <template v-else-if="goalsQuery.isPending.value">
            <SkeletonList v-if="showSkeleton" :rows="3" />
        </template>
        <template v-else>
            <Card v-if="goals.length" padding="none">
                <List>
                    <Sortable @reorder="move">
                        <SortableItem
                            v-for="(g, i) in goals"
                            :id="g.ID"
                            :key="g.ID"
                            :index="i"
                            :disabled="openId === g.ID"
                            as-child
                            variant="row"
                        >
                            <ListRow
                                :selected="openId === g.ID"
                                :pending="remove.isPending.value && remove.variables.value === g.ID"
                                :aria-expanded="openId === g.ID"
                                @click="toggle(g)"
                            >
                                <template #leading>
                                    <GripVertical class="hidden size-4 cursor-grab text-fg-subtle lg:block" aria-hidden="true" />
                                </template>
                                {{ g.exercise_name }}
                                <template #trailing>
                                    {{ goalLabel(g.weight_lbs, g.reps) }}
                                    <ChevronDown
                                        class="size-4 text-fg-subtle transition-transform duration-150 ease-out"
                                        :class="{ 'rotate-180': openId === g.ID }"
                                        aria-hidden="true"
                                    />
                                </template>
                                <template v-if="openId === g.ID" #below>
                                    <form class="flex flex-col gap-4 px-1 pt-2 pb-1 lg:px-2" novalidate @submit.prevent="save(g)">
                                        <div class="grid grid-cols-1 gap-4" :class="{ 'lg:grid-cols-2': !plateConfigFor(g) }">
                                            <GoalWeightInput
                                                v-model="editWeight"
                                                :config="plateConfigFor(g)"
                                                :label="`${g.exercise_name} goal weight`"
                                                :error="editTried ? editErrors.weight : undefined"
                                            />
                                            <Field label="Reps" :error="editTried ? editErrors.reps : undefined">
                                                <NumberField v-model="editReps" :label="`${g.exercise_name} goal reps`" :step="1" :min="1" :max="12" :decimals="0" />
                                            </Field>
                                        </div>
                                        <div class="flex items-center gap-2">
                                            <Button variant="danger" :loading="remove.isPending.value" @click="del(g)">
                                                <template #icon-left><Trash2 class="size-4" /></template>
                                                Delete
                                            </Button>
                                            <IconButton :label="`Move ${g.exercise_name} up`" :disabled="i === 0" @click="move(i, i - 1)"><ArrowUp /></IconButton>
                                            <IconButton :label="`Move ${g.exercise_name} down`" :disabled="i === goals.length - 1" @click="move(i, i + 1)">
                                                <ArrowDown />
                                            </IconButton>
                                            <Button type="submit" variant="primary" class="ml-auto" :loading="update.isPending.value">Save</Button>
                                        </div>
                                    </form>
                                </template>
                            </ListRow>
                        </SortableItem>
                    </Sortable>
                </List>
            </Card>
            <Card v-else>
                <EmptyState title="No goal lifts yet" description="Pick the lifts you are working toward and a weight × reps for each." />
            </Card>

            <Card>
                <div class="flex flex-col gap-4">
                    <h3 class="m-0 text-base font-semibold text-fg">Add a goal</h3>
                    <form class="flex flex-col gap-4" novalidate @submit.prevent="add">
                        <Field label="Exercise" :error="tried ? errors.exercise : undefined">
                            <div v-if="picked" class="flex items-center justify-between gap-2 rounded-control border border-line-strong bg-surface-2 px-3 py-2 text-base text-fg lg:text-sm">
                                <span class="truncate">{{ picked.name }}</span>
                                <IconButton label="Choose a different exercise" size="sm" @click="picked = null"><X /></IconButton>
                            </div>
                            <Combobox
                                v-else
                                :options="options"
                                :filter="false"
                                :has-more="catalog.hasNextPage.value ?? false"
                                :loading="catalog.isFetchingNextPage.value || (catalog.isPending.value && !options.length)"
                                :stale="catalog.isSlow.value"
                                placeholder="Search exercises…"
                                @select="pick"
                                @load-more="() => catalog.hasNextPage.value && catalog.fetchNextPage()"
                                @search="(q: string) => (search = q)"
                            />
                        </Field>
                        <div class="grid grid-cols-1 gap-4" :class="{ 'lg:grid-cols-2': !pickedPlates }">
                            <GoalWeightInput
                                :key="picked?.id ?? 0"
                                v-model="weight"
                                :config="pickedPlates"
                                label="goal weight"
                                :error="tried ? errors.weight : undefined"
                            />
                            <Field label="Reps" :error="tried ? errors.reps : undefined">
                                <NumberField v-model="reps" label="goal reps" :step="1" :min="1" :max="12" :decimals="0" />
                            </Field>
                        </div>
                        <div class="flex lg:justify-end">
                            <Button type="submit" variant="primary" size="lg" class="max-lg:w-full" :loading="create.isPending.value">Add goal</Button>
                        </div>
                    </form>
                </div>
            </Card>
        </template>
    </Section>
</template>
