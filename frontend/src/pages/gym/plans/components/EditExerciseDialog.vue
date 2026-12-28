<script setup lang="ts">
import { getApiErrorMessage } from "~/api/httpError";
import {
    DEFAULT_EXERCISE_LOAD_TYPE,
    type Exercise,
    type ExerciseLoadType,
    type MachineSetting,
} from "~/api/workout/types";
import { toast } from "~/composables/toast/useToast";
import { useSaveExerciseSettings, useUpdateExercise } from "~/api/workout/mutations/routines";
import { Button, Field, IconButton, Input, NumberField, Reveal, useSavedFlash } from "~/shared/ui";
import { Plus, X } from "lucide-vue-next";
import { computed, ref, watch } from "vue";
import { DEFAULT_WEIGHT_STEP_LBS, defaultBaseWeight, isPlateLoaded } from "~/shared/plates/plates";
import ExerciseFields from "./ExerciseFields.vue";

const props = defineProps<{
    exercise: Exercise;
    onResolve?: (ok: boolean) => void;
}>();

const updateExercise = useUpdateExercise();
const saveSettings = useSaveExerciseSettings();
// The exercise is shared: only its creator (or an admin) may change it. Machine settings are the
// caller's own, so anyone can edit those.
const canEdit = computed(() => props.exercise.can_edit !== false);
const settings = ref<MachineSetting[]>([]);
const name = ref("");
const repRollover = ref<number | null>(10);
const cues = ref("");
const unilateral = ref(false);
const loadType = ref<ExerciseLoadType>(DEFAULT_EXERCISE_LOAD_TYPE);
/** Empty (null) means the default, shown as the placeholder. */
const baseWeight = ref<number | null>(null);
const weightStep = ref<number | null>(null);
const plateLoaded = computed(() => isPlateLoaded(loadType.value));
const submitting = ref(false);
const saved = useSavedFlash();

watch(
    () => props.exercise,
    (e) => {
        name.value = e.name;
        repRollover.value = e.rep_rollover || 10;
        cues.value = e.cues ?? "";
        loadType.value = e.load_type ?? DEFAULT_EXERCISE_LOAD_TYPE;
        unilateral.value = e.unilateral ?? false;
        settings.value = (e.machine_settings ?? []).map((m) => ({ ...m }));
        baseWeight.value = e.base_weight ?? null;
        weightStep.value = e.weight_step ?? null;
    },
    { immediate: true },
);

const submit = async () => {
    if (submitting.value || saved.isSaved()) return;
    const n = name.value.trim();
    if (!n) {
        toast.push("Name is required", "error");
        return;
    }
    const rows = settings.value.filter((m) => m.label.trim() || m.value.trim());
    if (rows.some((m) => !m.label.trim())) {
        toast.push("Every machine setting needs a label", "error");
        return;
    }
    submitting.value = true;
    try {
        if (canEdit.value) {
            await updateExercise.mutateAsync({
                id: props.exercise.ID,
                name: n,
                rep_rollover: repRollover.value || 10,
                cues: cues.value.trim(),
                load_type: loadType.value,
                unilateral: unilateral.value,
            });
        }
        await saveSettings.mutateAsync({
            id: props.exercise.ID,
            machine_settings: rows,
            ...(plateLoaded.value && { base_weight: baseWeight.value != null && baseWeight.value >= 0 ? baseWeight.value : null }),
            weight_step: weightStep.value != null && weightStep.value > 0 ? weightStep.value : null,
        });
    } catch (err: unknown) {
        const message = getApiErrorMessage(err, "Something went wrong");
        toast.push(message, "error");
        return;
    } finally {
        submitting.value = false;
    }
    if (await saved.hold(`Updated ${n}`)) props.onResolve?.(true);
};
</script>

<template>
    <form class="flex flex-col gap-4" @submit.prevent="submit">
        <p v-if="!canEdit" class="m-0 text-sm text-fg-muted">
            This exercise is shared with everyone, and only the person who added it (or an admin) can change it. Your machine settings below are yours alone.
        </p>
        <ExerciseFields
            v-model:name="name"
            v-model:rep-rollover="repRollover"
            v-model:load-type="loadType"
            v-model:unilateral="unilateral"
            v-model:cues="cues"
            :disabled="!canEdit"
        />
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <Reveal>
                <Field v-if="plateLoaded" label="Your bar / base weight (lb)" hint="Loaded before any plates. 0 when the bar or sled isn't counted.">
                    <NumberField
                        v-model="baseWeight"
                        label="base weight"
                        :min="0"
                        :step="5"
                        :decimals="1"
                        unit="lb"
                        :placeholder="`${defaultBaseWeight(loadType)} (default)`"
                    />
                </Field>
            </Reveal>
            <Field
                label="Your weight increase (lb)"
                :hint="
                    plateLoaded
                        ? `Added when every set hits the rollover. Empty uses ${DEFAULT_WEIGHT_STEP_LBS}; 10 is 5 a side on a barbell.`
                        : `Added when every set hits the rollover, and the +/− step. Empty uses ${DEFAULT_WEIGHT_STEP_LBS}.`
                "
            >
                <NumberField
                    v-model="weightStep"
                    label="weight increase"
                    :min="0"
                    :step="2.5"
                    :decimals="1"
                    unit="lb"
                    :placeholder="`${DEFAULT_WEIGHT_STEP_LBS} (default)`"
                />
            </Field>
        </div>
        <div class="flex flex-col gap-2">
            <span class="text-sm font-medium text-fg">Your machine settings</span>
            <p v-if="!settings.length" class="m-0 text-sm text-fg-muted">Seat, pad, pulley… shown while you log this exercise.</p>
            <div v-for="(m, i) in settings" :key="i" class="flex items-center gap-2">
                <div class="min-w-0 flex-1"><Input v-model="m.label" placeholder="Label (e.g. Seat)" aria-label="Setting label" autocomplete="off" /></div>
                <div class="min-w-0 flex-1"><Input v-model="m.value" placeholder="Value (e.g. 4)" aria-label="Setting value" autocomplete="off" /></div>
                <IconButton label="Remove setting" @click="settings.splice(i, 1)"><X /></IconButton>
            </div>
            <div>
                <Button size="sm" variant="secondary" @click="settings.push({ label: '', value: '' })">
                    <Plus class="size-4" aria-hidden="true" /> Add setting
                </Button>
            </div>
        </div>
        <div class="flex flex-col gap-2 lg:flex-row lg:justify-end">
            <Button type="submit" variant="primary" :loading="submitting" :done="saved.isSaved()">
                {{ saved.isSaved() ? "Saved" : submitting ? "Saving…" : "Save" }}
            </Button>
        </div>
    </form>
</template>
