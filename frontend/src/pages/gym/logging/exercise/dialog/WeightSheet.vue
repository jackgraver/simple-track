<script setup lang="ts">
import { computed, ref } from "vue";
import { Button, Field, NumberField } from "~/shared/ui";
import type { MachineSetting } from "~/api/workout/types";
import { overloadReason, type OverloadStatus } from "../domain/liveLogging";
import { loadFromPlates, type PlateConfig, type PlateCounts } from "~/shared/plates/plates";
import PlatePicker from "~/shared/plates/PlatePicker.vue";

export type WeightChange = { action: "plates"; plates: PlateCounts } | { action: "weight"; weight: number };
/** `edit`: go on to the exercise's own settings, keeping a weight changed here (null: untouched). */
export type WeightSheetResult = WeightChange | { action: "edit"; change: WeightChange | null };

// Weight and everything that depends on it, in one sheet: reachable from the screen, never in the way.
// Plate-loaded lifts are set by their plates only; everything else by typing the weight.
const props = defineProps<{
    weight: number;
    step: number;
    overload: OverloadStatus;
    plateConfig: PlateConfig | null;
    plates: PlateCounts;
    machineSettings: MachineSetting[];
    setupNotes: string;
    cues: string;
    onResolve?: (value: WeightSheetResult) => void;
}>();

const draft = ref(props.weight);
const draftPlates = ref<PlateCounts>({ ...props.plates });
const valid = computed(() => props.plateConfig != null || (Number.isFinite(draft.value) && draft.value >= 0));
const reason = computed(() => overloadReason(props.overload));

const change = (): WeightChange =>
    props.plateConfig ? { action: "plates", plates: draftPlates.value } : { action: "weight", weight: draft.value };
const done = () => {
    if (valid.value) props.onResolve?.(change());
};
const edit = () => {
    const config = props.plateConfig;
    const changed = config
        ? loadFromPlates(config, draftPlates.value) !== loadFromPlates(config, props.plates)
        : draft.value !== props.weight;
    props.onResolve?.({ action: "edit", change: valid.value && changed ? change() : null });
};
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-5">
        <PlatePicker v-if="plateConfig" v-model:plates="draftPlates" :config="plateConfig" />
        <Field v-else label="Weight (lb)">
            <NumberField v-model="draft" label="weight" :step="step" :min="0" :decimals="1" size="lg" unit="lb" />
        </Field>
        <p class="m-0 text-sm text-fg-muted">{{ reason }}</p>
        <section class="flex flex-col gap-2">
            <div class="flex items-center justify-between gap-2">
                <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Machine settings</p>
                <Button variant="ghost" size="sm" @click="edit">Edit exercise</Button>
            </div>
            <dl v-if="machineSettings.length" class="m-0 grid grid-cols-2 gap-2 sm:grid-cols-3">
                <div v-for="s in machineSettings" :key="s.label" class="rounded-control bg-surface-2 px-3 py-2">
                    <dt class="text-2xs tracking-wide text-fg-muted uppercase">{{ s.label }}</dt>
                    <dd class="m-0 text-lg font-semibold text-fg tabular-nums">{{ s.value.trim() || "—" }}</dd>
                </div>
            </dl>
            <p v-if="setupNotes" class="m-0 text-sm break-words whitespace-pre-wrap text-fg-muted">{{ setupNotes }}</p>
            <p v-if="!machineSettings.length && !setupNotes" class="m-0 text-sm text-fg-subtle">None yet.</p>
        </section>
        <section v-if="cues" class="flex flex-col gap-1">
            <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Cues</p>
            <p class="m-0 text-sm whitespace-pre-wrap text-fg-muted">{{ cues }}</p>
        </section>
        <Button variant="primary" size="lg" block :disabled="!valid" @click="done">Done</Button>
    </div>
</template>
