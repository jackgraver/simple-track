<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useId, watch } from "vue";
import type { Frequency } from "~/api/workout/types";
import { Field, NumberField } from "~/shared/ui";
import { MAX_EVERY_N, frequencyOf, sameFrequency, sessionsHint, withEveryN } from "../domain/frequency";

const props = defineProps<{ name: string; frequency: Frequency | undefined }>();
const emit = defineEmits<{ save: [frequency: Frequency] }>();

const draft = ref<Frequency>(frequencyOf(props.frequency));
watch(
    () => frequencyOf(props.frequency),
    (f) => {
        if (!pending) draft.value = f;
    },
);

// The steppers fire once per tap, so save after a pause rather than once per step.
let pending: ReturnType<typeof setTimeout> | undefined;
const flush = () => {
    clearTimeout(pending);
    pending = undefined;
    if (!sameFrequency(draft.value, frequencyOf(props.frequency))) emit("save", draft.value);
};
const change = (next: Frequency, wait: number) => {
    draft.value = next;
    clearTimeout(pending);
    pending = setTimeout(flush, wait);
};
onBeforeUnmount(flush);

const everyN = computed({
    get: () => draft.value.every_n,
    set: (n: number | null | undefined) => {
        if (n) change(withEveryN(draft.value, Math.min(MAX_EVERY_N, Math.max(1, Math.round(n)))), 600);
    },
});
const offset = computed({
    get: () => draft.value.every_offset,
    set: (o: number) => change({ ...draft.value, every_offset: o }, 0),
});

const radioName = useId();
</script>

<template>
    <div class="flex flex-col gap-4">
        <Field label="Comes up every">
            <div class="max-w-60">
                <NumberField v-model="everyN" :label="`sessions for ${name}`" :min="1" :max="MAX_EVERY_N" :unit="everyN === 1 ? 'session' : 'sessions'" />
            </div>
        </Field>
        <fieldset v-if="draft.every_n > 1" class="m-0 flex min-w-0 flex-col gap-1.5 border-0 p-0">
            <legend class="mb-1.5 p-0 text-xs font-medium text-fg-muted">Starts on session</legend>
            <div class="flex flex-wrap gap-2">
                <label
                    v-for="i in draft.every_n"
                    :key="i"
                    class="flex size-touch cursor-pointer items-center justify-center rounded-control border border-line bg-surface-2 text-sm text-fg-muted tabular-nums transition-colors duration-100 hover:bg-surface-3 has-checked:border-accent has-checked:bg-accent-soft has-checked:font-semibold has-checked:text-accent has-focus-visible:ring-2 has-focus-visible:ring-accent lg:size-row"
                >
                    <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio behind a styled label (day-picker pattern, PRIMITIVES.md) -->
                    <input v-model="offset" type="radio" :name="radioName" class="sr-only" :value="i - 1" />
                    {{ i }}
                </label>
            </div>
            <p class="m-0 text-xs text-fg-subtle tabular-nums">{{ sessionsHint(draft) }} of this routine</p>
        </fieldset>
    </div>
</template>
