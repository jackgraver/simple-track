<script setup lang="ts">
import { computed, ref } from "vue";
import { Button, NumberField } from "~/shared/ui";
import { loadFromPlates, type PlateConfig, type PlateCounts } from "~/shared/plates/plates";
import PlatePicker from "~/shared/plates/PlatePicker.vue";

export type WeightChange = { action: "plates"; plates: PlateCounts } | { action: "weight"; weight: number };
/** `edit`: go on to the exercise's own settings, keeping a weight changed here (null: untouched). */
export type WeightSheetResult = WeightChange | { action: "edit"; change: WeightChange | null };

// Just today's weight. Machine settings and cues are read on the setup card and changed in Edit exercise.
// Plate-loaded lifts are set by their plates only; everything else by typing the weight.
const props = defineProps<{
    weight: number;
    step: number;
    plateConfig: PlateConfig | null;
    plates: PlateCounts;
    onResolve?: (value: WeightSheetResult) => void;
}>();

const draft = ref(props.weight);
const draftPlates = ref<PlateCounts>({ ...props.plates });
const valid = computed(() => props.plateConfig != null || (Number.isFinite(draft.value) && draft.value >= 0));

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
        <PlatePicker v-if="plateConfig" v-model:plates="draftPlates" :config="plateConfig" />
        <NumberField v-else v-model="draft" label="weight" :step="step" :min="0" :decimals="1" size="lg" unit="lb" />
        <!-- Pinned on short screens. The offsets cancel the dialog's padding. -->
        <div class="sticky -bottom-4 z-raised -mx-4 -mb-4 flex justify-between gap-2 border-t border-line bg-surface px-4 py-3 lg:-bottom-5 lg:-mx-5 lg:-mb-5 lg:px-5">
            <Button @click="edit">Edit exercise</Button>
            <Button type="submit" variant="primary" class="flex-1 lg:flex-none" :disabled="!valid">Done</Button>
        </div>
    </form>
</template>
