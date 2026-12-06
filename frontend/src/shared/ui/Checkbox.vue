<script setup lang="ts">
// Selection or completion in lists. Reka Checkbox gives role=checkbox, keyboard and indeterminate.
import { useSlots } from "vue";
import { CheckboxIndicator, CheckboxRoot } from "reka-ui";
import { Check, Minus } from "lucide-vue-next";

const model = defineModel<boolean | "indeterminate">({ default: false });
// `label` is always the accessible name. Slot content replaces only the visible
// text, e.g. "Milk" shown while the checkbox is announced as "Complete Milk".
defineProps<{ label: string; disabled?: boolean; dense?: boolean }>();
const slots = useSlots();
</script>

<template>
    <label
        class="flex min-h-touch items-center gap-3 text-base text-fg lg:text-sm"
        :class="[
            dense ? 'lg:min-h-control-sm' : 'lg:min-h-row',
            disabled ? 'cursor-not-allowed opacity-50' : 'cursor-pointer',
        ]"
        :aria-disabled="disabled || undefined"
    >
        <CheckboxRoot
            v-model="model"
            :disabled="disabled"
            :aria-label="slots.default ? label : undefined"
            class="flex size-5 shrink-0 items-center justify-center rounded-control border border-line-strong bg-surface-2 transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent data-[state=checked]:border-accent data-[state=checked]:bg-accent data-[state=indeterminate]:border-accent data-[state=indeterminate]:bg-accent"
        >
            <CheckboxIndicator class="flex text-fg-inverse">
                <Minus v-if="model === 'indeterminate'" aria-hidden="true" class="size-3.5" />
                <Check v-else aria-hidden="true" class="size-3.5" />
            </CheckboxIndicator>
        </CheckboxRoot>
        <span><slot>{{ label }}</slot></span>
    </label>
</template>
