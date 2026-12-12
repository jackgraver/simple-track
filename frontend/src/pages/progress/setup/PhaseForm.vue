<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { PhaseInput, PhaseKind } from "~/api/progress/types";
import { Button, Field, NumberField, SegmentedControl } from "~/shared/ui";
import {
    MAX_RATE,
    PHASE_KINDS,
    defaultRateFor,
    hasErrors,
    kindLabel,
    rateRuleHint,
    validatePhase,
} from "./domain/setup";

defineProps<{ pending?: boolean }>();
const emit = defineEmits<{ submit: [PhaseInput] }>();

const kind = ref<PhaseKind>("cut");
const rate = ref<number | null>(defaultRateFor("cut"));
const targetWeight = ref<number | null>(null);
const tried = ref(false);

// Picking a kind resets the rate to that kind's default; it stays editable afterwards.
watch(kind, (k) => (rate.value = defaultRateFor(k)));

const errors = computed(() => validatePhase({ kind: kind.value, rate: rate.value, targetWeight: targetWeight.value }));

function submit() {
    tried.value = true;
    if (hasErrors(errors.value) || rate.value == null) return;
    emit("submit", {
        kind: kind.value,
        target_rate_lbs: rate.value,
        ...(targetWeight.value != null ? { target_weight_lbs: targetWeight.value } : {}),
    });
}
</script>

<template>
    <form class="flex flex-col gap-4" novalidate @submit.prevent="submit">
        <SegmentedControl v-model="kind" label="Phase kind" :options="PHASE_KINDS" />
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <Field label="Target rate (lb per week)" :hint="rateRuleHint(kind)" :error="tried ? errors.rate : undefined">
                <NumberField v-model="rate" label="rate" :step="0.05" :min="-MAX_RATE" :max="MAX_RATE" unit="lb/wk" />
            </Field>
            <Field label="Target weight (optional)" :error="tried ? errors.targetWeight : undefined">
                <NumberField v-model="targetWeight" label="target weight" :step="1" :min="0" :max="1500" :decimals="1" unit="lb" />
            </Field>
        </div>
        <div class="flex lg:justify-end">
            <Button type="submit" variant="primary" class="max-lg:w-full" size="lg" :loading="pending">
                Start {{ kindLabel(kind).toLowerCase() }} phase
            </Button>
        </div>
    </form>
</template>
