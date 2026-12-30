<script setup lang="ts">
// Reka NumberField: stepping, clamping, keyboard (arrows, PageUp/Down, Home/End) and wheel
// come from the library. The look and the labelled steppers are ours.
import { Minus, Plus } from "lucide-vue-next";
import { NumberFieldDecrement, NumberFieldIncrement, NumberFieldInput, NumberFieldRoot } from "reka-ui";
import { computed } from "vue";
import { useField } from "./fieldContext";

const model = defineModel<number | null | undefined>({ default: null });

const props = withDefaults(
    defineProps<{
        /** The input's accessible name when there is no surrounding Field, and the noun in "Decrease <label>". */
        label?: string;
        step?: number;
        /** Snap typed values to the step grid. Off for amounts where any value is valid (125 g with a 10 g step). */
        stepSnapping?: boolean;
        min?: number;
        max?: number;
        /** What the first step from an empty field gives, up or down. Default `min`, or 0 without one. */
        startingValue?: number;
        /** Max fraction digits shown. Default 2. */
        decimals?: number;
        /** Unit after the number ("kg", "reps"). */
        unit?: string;
        placeholder?: string;
        size?: "md" | "lg";
        invalid?: boolean;
        disabled?: boolean;
    }>(),
    { step: 1, stepSnapping: true, decimals: 2, size: "md" },
);

const field = useField();
const noun = computed(() => props.label ?? "value");
const formatOptions = computed(() => ({ maximumFractionDigits: props.decimals, useGrouping: false }));

const stepper =
    "flex size-touch shrink-0 cursor-pointer items-center justify-center rounded-control border border-line-strong bg-surface-2 text-fg transition-colors duration-100 select-none enabled:hover:bg-surface-3 enabled:active:bg-line focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:cursor-not-allowed disabled:opacity-50 lg:size-row";
</script>

<template>
    <NumberFieldRoot
        :id="field?.id"
        v-model="model"
        :step="step"
        :step-snapping="stepSnapping"
        :min="min"
        :max="max"
        :starting-value="startingValue"
        :format-options="formatOptions"
        :disabled="disabled"
        :focus-on-change="false"
        class="flex items-center gap-2"
    >
        <NumberFieldDecrement :class="stepper" :aria-label="`Decrease ${noun}`" :title="`Decrease ${noun}`">
            <Minus aria-hidden="true" class="size-5" />
        </NumberFieldDecrement>
        <div
            class="flex min-w-0 flex-1 items-center justify-center gap-2 rounded-control border bg-surface-2 px-3 transition-colors duration-150 focus-within:field-focus"
            :class="[
                'min-h-touch lg:min-h-row',
                props.invalid || field?.invalid()
                    ? 'border-danger outline-danger focus-within:border-danger'
                    : 'border-line-strong outline-accent focus-within:border-accent',
                disabled ? 'cursor-not-allowed opacity-50' : '',
            ]"
            :aria-disabled="disabled || undefined"
        >
            <NumberFieldInput
                inputmode="decimal"
                :aria-label="field ? undefined : label"
                :placeholder="placeholder"
                :aria-invalid="props.invalid || field?.invalid() || undefined"
                :aria-describedby="field?.describedBy()"
                class="w-full min-w-0 flex-1 text-center text-fg tabular-nums outline-none placeholder:text-fg-subtle"
                :class="size === 'lg' ? 'text-lg font-semibold' : 'text-base lg:text-sm'"
                @focus="($event.target as HTMLInputElement).select()"
            />
            <span v-if="unit" class="shrink-0 text-sm text-fg-muted">{{ unit }}</span>
        </div>
        <NumberFieldIncrement :class="stepper" :aria-label="`Increase ${noun}`" :title="`Increase ${noun}`">
            <Plus aria-hidden="true" class="size-5" />
        </NumberFieldIncrement>
    </NumberFieldRoot>
</template>
