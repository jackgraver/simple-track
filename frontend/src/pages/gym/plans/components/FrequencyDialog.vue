<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { Frequency } from "~/api/workout/types";
import { Button, Field, Overlay, Select } from "~/shared/ui";
import { EVERY_N_CHOICES, frequencyLabel, frequencyOf, ordinal, sessionsHint, withEveryN } from "../domain/frequency";

const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ name: string; initial: Frequency | undefined }>();
const emit = defineEmits<{ submit: [frequency: Frequency] }>();

const draft = ref<Frequency>(frequencyOf(props.initial));
watch(open, (isOpen) => {
    if (isOpen) draft.value = frequencyOf(props.initial);
});

const everyOptions = EVERY_N_CHOICES.map((n) => ({ label: n === 1 ? "Every session" : frequencyLabel({ every_n: n, every_offset: 0 }), value: n }));
const everyModel = computed({
    get: () => draft.value.every_n,
    set: (n: number | "") => {
        if (n) draft.value = withEveryN(draft.value, n);
    },
});
const offsetOptions = computed(() =>
    Array.from({ length: draft.value.every_n }, (_, i) => ({ label: `${ordinal(i + 1)} session`, value: i })),
);
const offsetModel = computed({
    get: () => draft.value.every_offset,
    set: (o: number | "") => {
        if (o !== "") draft.value = { ...draft.value, every_offset: o };
    },
});

const submit = () => emit("submit", draft.value);
</script>

<template>
    <Overlay v-model:open="open" :title="`How often: ${name}`" description="Counted in sessions of this routine, so skipped days don't shift it." size="sm">
        <form id="frequency-dialog-form" class="flex flex-col gap-4" @submit.prevent="submit">
            <Field label="Comes up">
                <Select v-model="everyModel" :options="everyOptions" />
            </Field>
            <Field v-if="draft.every_n > 1" label="Starting with" :hint="sessionsHint(draft)">
                <Select v-model="offsetModel" :options="offsetOptions" />
            </Field>
        </form>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" type="submit" form="frequency-dialog-form">Save</Button>
        </template>
    </Overlay>
</template>
