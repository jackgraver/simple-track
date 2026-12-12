<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useLiftGoals, useProgressWeek } from "~/api/progress/queries";
import type { PhaseInput, PhaseKind } from "~/api/progress/types";
import { Badge, Button, Field, NumberField, SegmentedControl } from "~/shared/ui";
import {
    MAX_RATE,
    PACE_PRESETS,
    PHASE_KINDS,
    hasErrors,
    kindForTarget,
    kindLabel,
    phasePreview,
    strengthOutlook,
    validatePhase,
} from "./domain/setup";

defineProps<{ pending?: boolean }>();
const emit = defineEmits<{ submit: [PhaseInput] }>();

const week = useProgressWeek("current");
const goals = useLiftGoals();
const trend = computed(() => {
    const t = week.data.value?.summary.weight.trend_lbs;
    return t == null ? null : Math.round(t * 10) / 10;
});

const targetWeight = ref<number | null>(null);
const pickedKind = ref<PhaseKind>("cut");
const derivedKind = computed(() => kindForTarget(trend.value, targetWeight.value));
const kind = computed(() => derivedKind.value ?? pickedKind.value);

const pace = ref("0");
const customPace = ref<number | null>(null);
const paceOptions = computed(() => {
    const k = kind.value;
    if (k === "maintain") return [];
    return [...PACE_PRESETS[k].map((r, i) => ({ value: String(i), label: `${Math.abs(r)} lb/wk` })), { value: "custom", label: "Custom" }];
});
watch(kind, () => {
    pace.value = "0";
    customPace.value = null;
});

const rate = computed<number | null>(() => {
    const k = kind.value;
    if (k === "maintain") return 0;
    if (pace.value !== "custom") return PACE_PRESETS[k][Number(pace.value)] ?? null;
    if (customPace.value == null) return null;
    return k === "cut" ? -Math.abs(customPace.value) : Math.abs(customPace.value);
});

const tried = ref(false);
const errors = computed(() => validatePhase({ kind: kind.value, rate: rate.value, targetWeight: targetWeight.value }));
const targetHint = computed(() => {
    if (trend.value != null) return `Your trend weight is ${trend.value} lb.`;
    return week.isPending.value ? undefined : "No weight trend yet, so pick the phase below.";
});
const gapText = computed(() => {
    if (derivedKind.value == null || trend.value == null || targetWeight.value == null) return null;
    const gap = Math.round(Math.abs(targetWeight.value - trend.value) * 10) / 10;
    if (derivedKind.value === "maintain") return "Within a couple of pounds of your trend";
    return `${gap} lb to ${derivedKind.value === "cut" ? "lose" : "gain"}`;
});
const preview = computed(() => phasePreview(kind.value, rate.value, trend.value, targetWeight.value));
const outlook = computed(() => strengthOutlook(kind.value, goals.data.value?.length ?? 0));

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
        <Field label="Where do you want your weight to be? (optional)" :hint="targetHint" :error="tried ? errors.targetWeight : undefined">
            <NumberField v-model="targetWeight" label="target weight" :step="1" :min="0" :max="1500" :decimals="1" unit="lb" />
        </Field>
        <div v-if="derivedKind" class="flex flex-wrap items-center gap-2">
            <Badge tone="accent">{{ kindLabel(derivedKind) }}</Badge>
            <span class="text-sm text-fg-muted">{{ gapText }}</span>
        </div>
        <SegmentedControl v-else v-model="pickedKind" label="Phase kind" :options="PHASE_KINDS" />
        <div v-if="paceOptions.length" class="flex flex-col gap-1.5">
            <span aria-hidden="true" class="text-xs font-medium text-fg-muted">Pace</span>
            <SegmentedControl v-model="pace" label="Pace" :options="paceOptions" />
        </div>
        <Field v-if="pace === 'custom' && kind !== 'maintain'" label="Custom pace (lb per week)" :error="tried ? errors.rate : undefined">
            <NumberField v-model="customPace" label="pace" :step="0.05" :min="0" :max="MAX_RATE" unit="lb/wk" />
        </Field>
        <div v-if="preview.length || outlook" class="flex flex-col gap-1 rounded-control bg-surface-2 px-3 py-2.5 text-sm">
            <p v-for="line in preview" :key="line" class="m-0 text-fg tabular-nums">{{ line }}</p>
            <p v-if="outlook" class="m-0 text-fg-muted">{{ outlook }}</p>
        </div>
        <div class="flex lg:justify-end">
            <Button type="submit" variant="primary" class="max-lg:w-full" size="lg" :loading="pending">
                Start {{ kindLabel(kind).toLowerCase() }} phase
            </Button>
        </div>
    </form>
</template>
