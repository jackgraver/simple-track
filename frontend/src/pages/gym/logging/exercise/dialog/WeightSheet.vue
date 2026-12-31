<script setup lang="ts">
import { computed, ref } from "vue";
import { Button, Field, NumberField } from "~/shared/ui";
import { toast } from "~/composables/toast/useToast";
import type { MachineSetting } from "~/api/workout/types";
import { overloadReason, type OverloadStatus } from "../domain/liveLogging";
import type { PlateConfig, PlateCounts } from "~/shared/plates/plates";
import PlatePicker from "~/shared/plates/PlatePicker.vue";
import MachineSettingsEditor from "../../../machineSettings/MachineSettingsEditor.vue";
import { settingsToSave } from "../../../machineSettings/machineSettings";

export type WeightSheetResult = ({ action: "plates"; plates: PlateCounts } | { action: "weight"; weight: number }) & {
    machineSettings: MachineSetting[];
    setupNotes: string;
};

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
const draftSettings = ref(props.machineSettings.map((s) => ({ ...s })));
const draftNotes = ref(props.setupNotes);
const valid = computed(() => props.plateConfig != null || (Number.isFinite(draft.value) && draft.value >= 0));
const reason = computed(() => overloadReason(props.overload));

const done = () => {
    if (!valid.value) return;
    const machineSettings = settingsToSave(draftSettings.value);
    if (!machineSettings) {
        toast.push("Every machine setting needs a label", "error");
        return;
    }
    const setup = { machineSettings, setupNotes: draftNotes.value.trim() };
    props.onResolve?.(
        props.plateConfig
            ? { action: "plates", plates: draftPlates.value, ...setup }
            : { action: "weight", weight: draft.value, ...setup },
    );
};
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-5">
        <PlatePicker v-if="plateConfig" v-model:plates="draftPlates" :config="plateConfig" />
        <Field v-else label="Weight (lb)">
            <NumberField v-model="draft" label="weight" :step="step" :min="0" :decimals="1" size="lg" unit="lb" />
        </Field>
        <p class="m-0 text-sm text-fg-muted">{{ reason }}</p>
        <MachineSettingsEditor v-model:settings="draftSettings" v-model:notes="draftNotes" />
        <section v-if="cues" class="flex flex-col gap-1">
            <p class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">Cues</p>
            <p class="m-0 text-sm whitespace-pre-wrap text-fg-muted">{{ cues }}</p>
        </section>
        <!-- Pinned: a quick weight change shouldn't need a scroll past the settings. Margins cancel the sheet's padding. -->
        <div class="sticky bottom-0 z-raised -mx-4 -mb-4 border-t border-line bg-surface px-4 py-3 lg:-mx-5 lg:-mb-5 lg:px-5">
            <Button variant="primary" size="lg" block :disabled="!valid" @click="done">Done</Button>
        </div>
    </div>
</template>
