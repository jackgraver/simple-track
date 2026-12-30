<script setup lang="ts">
import { Check } from "lucide-vue-next";

// For a control that can't turn into its own confirmation (a menu item, a picker). Purely visual:
// `useSavedFlash` reads the message out.
defineProps<{ show: boolean }>();
</script>

<template>
    <Transition
        enter-active-class="transition-opacity duration-150 ease-out"
        enter-from-class="opacity-0"
        leave-active-class="transition-opacity duration-250 ease-out"
        leave-to-class="opacity-0"
    >
        <span v-if="show" class="inline-flex items-center gap-1.5 text-sm font-medium text-success">
            <Check aria-hidden="true" class="size-4 shrink-0" />
            <slot>Saved</slot>
        </span>
    </Transition>
</template>
