<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useLiftGoals, useProgressWeek } from "~/api/progress/queries";
import type { PhaseInput, PhaseKind, StrengthGoal } from "~/api/progress/types";
import {
    Badge,
    Button,
    Field,
    NumberField,
    SegmentedControl,
} from "~/shared/ui";
import {
    MAX_RATE,
    PACE_PRESETS,
    PHASE_KINDS,
    STRENGTH_GOALS,
    STRENGTH_OPTIONS,
    defaultStrengthFor,
    hasErrors,
    kindForTarget,
    kindLabel,
    phasePreview,
    strengthOutlook,
    validatePhase,
} from "./domain/setup";

defineProps<{ pending?: boolean; cancellable?: boolean }>();
const emit = defineEmits<{ submit: [PhaseInput]; cancel: [] }>();

const week = useProgressWeek("current");
const goals = useLiftGoals();
const trend = computed(() => {
    const t = week.data.value?.summary.weight.trend_lbs;
    return t == null ? null : Math.round(t * 10) / 10;
});

const step = ref<"target" | "plan">("target");
const targetWeight = ref<number | null>(null);
const targetTouched = ref(false);
watch(
    trend,
    (t) => {
        if (t != null && !targetTouched.value) targetWeight.value = t;
    },
    { immediate: true },
);
function editTarget(v: number | null | undefined) {
    targetTouched.value = true;
    targetWeight.value = v ?? null;
}

const pickedKind = ref<PhaseKind>("cut");
const derivedKind = computed(() =>
    kindForTarget(trend.value, targetWeight.value),
);
const kind = computed(() => derivedKind.value ?? pickedKind.value);

const pace = ref("0");
const customPace = ref<number | null>(null);
const strength = ref<StrengthGoal>(defaultStrengthFor(kind.value));
const paceOptions = computed(() => {
    const k = kind.value;
    if (k === "maintain") return [];
    return [
        ...PACE_PRESETS[k].map((r, i) => ({
            value: String(i),
            label: String(Math.abs(r)),
        })),
        { value: "custom", label: "Custom" },
    ];
});
watch(kind, (k) => {
    pace.value = "0";
    customPace.value = null;
    strength.value = defaultStrengthFor(k);
});

const rate = computed<number | null>(() => {
    const k = kind.value;
    if (k === "maintain") return 0;
    if (pace.value !== "custom")
        return PACE_PRESETS[k][Number(pace.value)] ?? null;
    if (customPace.value == null) return null;
    return k === "cut"
        ? -Math.abs(customPace.value)
        : Math.abs(customPace.value);
});

const tried = ref(false);
const errors = computed(() =>
    validatePhase({
        kind: kind.value,
        rate: rate.value,
        targetWeight: targetWeight.value,
    }),
);
const targetHint = computed(() => {
    if (trend.value != null)
        return `Your trend weight is ${trend.value} lb. Leave it there to maintain.`;
    return week.isPending.value
        ? undefined
        : "No weight trend yet. Enter a target, or leave it empty and pick the phase next.";
});
const targetSummary = computed(() => {
    if (targetWeight.value == null) return "No target weight";
    if (derivedKind.value == null || trend.value == null)
        return `Target ${targetWeight.value} lb`;
    const gap =
        Math.round(Math.abs(targetWeight.value - trend.value) * 10) / 10;
    if (derivedKind.value === "maintain")
        return `Hold around ${targetWeight.value} lb`;
    return `${targetWeight.value} lb · ${gap} lb to ${derivedKind.value === "cut" ? "lose" : "gain"}`;
});
const strengthHint = computed(
    () => STRENGTH_GOALS.find((g) => g.value === strength.value)?.hint,
);
const preview = computed(() =>
    phasePreview(kind.value, rate.value, trend.value, targetWeight.value),
);
const outlook = computed(() =>
    strengthOutlook(kind.value, strength.value, goals.data.value?.length ?? 0),
);

function submit() {
    if (step.value === "target") {
        if (hasErrors(errors.value) && errors.value.targetWeight) {
            tried.value = true;
            return;
        }
        step.value = "plan";
        return;
    }
    tried.value = true;
    if (hasErrors(errors.value) || rate.value == null) return;
    emit("submit", {
        kind: kind.value,
        target_rate_lbs: rate.value,
        strength_goal: strength.value,
        ...(targetWeight.value != null
            ? { target_weight_lbs: targetWeight.value }
            : {}),
    });
}
</script>

<template>
    <form class="flex flex-col gap-5" novalidate @submit.prevent="submit">
        <Field
            v-if="step === 'target'"
            label="Where do you want your weight to be?"
            :hint="targetHint"
            :error="tried ? errors.targetWeight : undefined"
        >
            <NumberField
                :model-value="targetWeight"
                label="target weight"
                :step="1"
                :min="0"
                :max="1500"
                :decimals="1"
                unit="lb"
                @update:model-value="editTarget"
            />
        </Field>
        <template v-else>
            <div
                class="flex items-center justify-between gap-3 rounded-control bg-surface-2 py-1.5 pr-1.5 pl-3"
            >
                <div class="flex min-w-0 flex-wrap items-center gap-2">
                    <Badge v-if="derivedKind" tone="accent">{{
                        kindLabel(derivedKind)
                    }}</Badge>
                    <span class="text-sm text-fg tabular-nums">{{
                        targetSummary
                    }}</span>
                </div>
                <Button variant="ghost" size="sm" @click="step = 'target'"
                    >Change</Button
                >
            </div>
            <SegmentedControl
                v-if="!derivedKind"
                v-model="pickedKind"
                label="Phase kind"
                :options="PHASE_KINDS"
            />
            <div v-if="paceOptions.length" class="flex flex-col gap-1.5">
                <span
                    aria-hidden="true"
                    class="text-xs font-medium text-fg-muted"
                    >Weight pace (lb per week)</span
                >
                <SegmentedControl
                    v-model="pace"
                    label="Weight pace in lb per week"
                    :options="paceOptions"
                />
            </div>
            <Field
                v-if="pace === 'custom' && kind !== 'maintain'"
                label="Custom pace (lb per week)"
                :error="tried ? errors.rate : undefined"
            >
                <NumberField
                    v-model="customPace"
                    label="pace"
                    :step="0.05"
                    :min="0"
                    :max="MAX_RATE"
                    unit="lb/wk"
                />
            </Field>
            <div class="flex flex-col gap-1.5">
                <span
                    aria-hidden="true"
                    class="text-xs font-medium text-fg-muted"
                    >Strength</span
                >
                <SegmentedControl
                    v-model="strength"
                    label="Strength"
                    :options="STRENGTH_OPTIONS"
                />
                <p class="m-0 text-xs text-fg-muted">{{ strengthHint }}</p>
            </div>
            <div
                v-if="preview.length || outlook"
                class="flex flex-col gap-2 border-t border-line pt-4 text-sm"
            >
                <p
                    v-for="line in preview"
                    :key="line"
                    class="m-0 text-fg tabular-nums"
                >
                    {{ line }}
                </p>
                <p v-if="outlook" class="m-0 text-fg-muted">{{ outlook }}</p>
            </div>
        </template>
        <div class="flex flex-col gap-2 lg:flex-row lg:justify-end">
            <Button
                v-if="cancellable"
                variant="ghost"
                class="max-lg:order-last"
                size="lg"
                @click="emit('cancel')"
                >Cancel</Button
            >
            <Button
                type="submit"
                variant="primary"
                class="max-lg:w-full"
                size="lg"
                :loading="step === 'plan' && pending"
            >
                {{
                    step === "target"
                        ? "Next"
                        : `Start ${kindLabel(kind).toLowerCase()} phase`
                }}
            </Button>
        </div>
    </form>
</template>
