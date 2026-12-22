<script setup lang="ts">
// Sample of the shared/ui wrapper pattern: Reka supplies the behaviour (role=switch, keyboard,
// aria-checked), the look is ours (tokens only). Only shared/ui/ may import "reka-ui".
import { computed, ref } from "vue";
import { SwitchRoot } from "reka-ui";
import { motion } from "motion-v";
import { squeezeTransition, toggle, toggleReleaseTransition } from "./motion";

const model = defineModel<boolean>({ default: false });
const props = defineProps<{ label: string; disabled?: boolean }>();

const TRACK = 44;
const THUMB = 20;
const INSET = 2;

const pressed = ref(false);
const press = () => {
    if (!props.disabled) pressed.value = true;
};
const release = () => {
    pressed.value = false;
};

const width = computed(() => THUMB + (pressed.value ? toggle.stretch : 0));
// The squash scales from the centre, so shift the thumb inward to keep its wider shape on the track.
const squashShift = computed(() => (pressed.value ? Math.max(0, ((toggle.squashX - 1) * width.value) / 2) : 0));
const x = computed(() =>
    model.value ? TRACK - INSET - width.value - squashShift.value : INSET + squashShift.value,
);
</script>

<template>
    <label
        class="flex min-h-touch items-center justify-between gap-3 text-base text-fg lg:min-h-row lg:text-sm"
        @pointerdown="press"
        @pointerup="release"
        @pointerleave="release"
        @pointercancel="release"
    >
        <span>{{ label }}</span>
        <SwitchRoot
            v-model="model"
            :disabled="disabled"
            class="relative inline-flex h-6 w-11 shrink-0 rounded-full bg-surface-3 transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:cursor-not-allowed disabled:opacity-50 data-[state=checked]:bg-accent"
            @keydown.space="press"
            @keyup.space="release"
            @blur="release"
        >
            <motion.span
                aria-hidden="true"
                class="absolute top-0.5 left-0 h-5 rounded-full bg-on-solid shadow-raised"
                :initial="false"
                :animate="{ x, width, scaleX: pressed ? toggle.squashX : 1, scaleY: pressed ? toggle.squashY : 1 }"
                :transition="pressed ? squeezeTransition() : toggleReleaseTransition()"
            />
        </SwitchRoot>
    </label>
</template>
