<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useId, watch } from "vue";
import type { Frequency, FrequencyUnit } from "~/api/workout/types";
import { Field, NumberField, Reveal, Select } from "~/shared/ui";
import { MAX_EVERY_N, PRESETS, type Now, type PresetKey, frequencyOf, nextText, presetOf, sameFrequency, startChoices, withRule } from "../domain/frequency";

const props = defineProps<{ name: string; frequency: Frequency | undefined; now: Now }>();
const emit = defineEmits<{ save: [frequency: Frequency] }>();

const draft = ref<Frequency>(frequencyOf(props.frequency));
const custom = ref(presetOf(draft.value) === "custom");
watch(
    () => frequencyOf(props.frequency),
    (f) => {
        if (pending) return;
        draft.value = f;
        if (presetOf(f) === "custom") custom.value = true;
    },
);

// The steppers fire once per tap, so a count saves after a pause; a choice saves at once.
let pending: ReturnType<typeof setTimeout> | undefined;
const flush = () => {
    clearTimeout(pending);
    pending = undefined;
    if (!sameFrequency(draft.value, frequencyOf(props.frequency))) emit("save", draft.value);
};
const change = (next: Frequency, wait = 0) => {
    draft.value = next;
    clearTimeout(pending);
    pending = setTimeout(flush, wait);
};
onBeforeUnmount(flush);

const unit = computed(() => draft.value.every_unit ?? "session");
const preset = computed<PresetKey>(() => (custom.value ? "custom" : presetOf(draft.value)));
const pickPreset = (key: PresetKey) => {
    custom.value = key === "custom";
    const p = PRESETS.find((x) => x.key === key);
    if (p) change(withRule(p.unit, p.n, props.now));
};

const everyN = computed({
    get: () => draft.value.every_n,
    set: (n: number | null | undefined) => {
        if (!n) return;
        change(withRule(unit.value, Math.min(MAX_EVERY_N[unit.value], Math.max(1, Math.round(n))), props.now), 600);
    },
});
const unitOptions = computed(() => {
    const s = draft.value.every_n === 1 ? "" : "s";
    return (["session", "week", "month"] as const).map((u) => ({ label: `${u}${s}`, value: u }));
});
const unitModel = computed({
    get: () => unit.value,
    set: (u: FrequencyUnit | "") => {
        if (u) change(withRule(u, Math.min(draft.value.every_n, MAX_EVERY_N[u]), props.now));
    },
});

const choices = computed(() => startChoices(draft.value, props.now));
const startModel = computed({
    get: () => draft.value.every_offset,
    set: (o: number | "") => {
        if (o !== "") change({ ...draft.value, every_offset: o });
    },
});
// Coming up "this week" after the routine was already trained this week really means the next round.
const startHint = computed(() => {
    const picked = choices.value.find((c) => c.value === draft.value.every_offset)?.label.toLowerCase();
    const next = nextText(draft.value, props.now);
    if (!next || !picked || next === picked) return undefined;
    return `Already trained ${picked}, so it next comes up ${next.startsWith("week of") ? `the ${next}` : next}.`;
});

const radioName = useId();
</script>

<template>
    <div class="flex flex-col gap-4">
        <fieldset class="m-0 flex min-w-0 flex-col gap-2 border-0 p-0">
            <legend class="mb-2 p-0 text-xs font-medium text-fg-muted">How often {{ name }} comes up</legend>
            <div class="flex flex-wrap gap-2">
                <label
                    v-for="p in [...PRESETS, { key: 'custom' as const, label: 'Custom' }]"
                    :key="p.key"
                    class="flex min-h-touch cursor-pointer items-center rounded-full border border-line bg-surface-2 px-3 text-sm text-fg transition-colors duration-100 hover:bg-surface-3 has-checked:border-accent has-checked:bg-accent-soft has-checked:text-accent has-focus-visible:ring-2 has-focus-visible:ring-accent lg:min-h-row"
                >
                    <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio behind a styled chip (radio-card pattern, PRIMITIVES.md) -->
                    <input type="radio" :name="radioName" class="sr-only" :value="p.key" :checked="preset === p.key" @change="pickPreset(p.key)" />
                    {{ p.label }}
                </label>
            </div>
        </fieldset>

        <Reveal>
            <div v-if="preset === 'custom'" class="flex flex-wrap items-end gap-2">
                <Field label="Every" class="w-40">
                    <NumberField v-model="everyN" :label="`count for ${name}`" :min="1" :max="MAX_EVERY_N[unit]" />
                </Field>
                <Field label="Unit" class="w-32">
                    <Select v-model="unitModel" :options="unitOptions" />
                </Field>
            </div>
        </Reveal>

        <Reveal>
            <Field v-if="choices.length > 1" label="Next time" :hint="startHint" class="max-w-xs">
                <Select v-model="startModel" :options="choices" />
            </Field>
        </Reveal>
    </div>
</template>
