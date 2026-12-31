<script setup lang="ts">
import { computed, ref } from "vue";
import { Button, NumberField, Section } from "~/shared/ui";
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
    <form class="flex w-full min-w-0 flex-col gap-6" @submit.prevent="done">
        <div class="flex flex-col gap-3">
            <PlatePicker v-if="plateConfig" v-model:plates="draftPlates" :config="plateConfig" />
            <NumberField v-else v-model="draft" label="weight" :step="step" :min="0" :decimals="1" size="lg" unit="lb" />
            <p class="m-0 text-sm text-fg-muted">{{ reason }}</p>
        </div>
        <Section title="Machine settings">
            <template #actions>
                <!-- Pulled out by its padding, so the text ends on the sheet's right edge. -->
                <Button variant="ghost" size="sm" class="-my-2 -mr-3" @click="edit">Edit exercise</Button>
            </template>
            <dl v-if="machineSettings.length" class="m-0 grid grid-cols-2 gap-2 sm:grid-cols-3">
                <div v-for="s in machineSettings" :key="s.label" class="rounded-control bg-surface-2 px-3 py-2">
                    <dt class="text-2xs tracking-wide text-fg-muted uppercase">{{ s.label }}</dt>
                    <dd class="m-0 text-lg font-semibold text-fg tabular-nums">{{ s.value.trim() || "—" }}</dd>
                </div>
            </dl>
            <p v-else class="m-0 text-sm text-fg-subtle">None yet.</p>
        </Section>
        <div v-if="cues" class="flex flex-col gap-1">
            <p class="m-0 text-xs font-medium text-fg-muted">Cues</p>
            <p class="m-0 text-sm wrap-break-word whitespace-pre-wrap text-fg">{{ cues }}</p>
        </div>
        <!-- Pinned: long cues scroll. The offsets cancel the dialog's padding. -->
        <div class="sticky -bottom-4 z-raised -mx-4 -mb-4 flex flex-col gap-2 border-t border-line bg-surface px-4 py-3 lg:-bottom-5 lg:-mx-5 lg:-mb-5 lg:flex-row lg:justify-end lg:px-5">
            <Button type="submit" variant="primary" :disabled="!valid">Done</Button>
        </div>
    </form>
</template>
