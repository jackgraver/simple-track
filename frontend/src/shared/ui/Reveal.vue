<script setup lang="ts">
// Follow-up content appearing in place: a 4px fade-up, never a layout animation. `swap` fades the
// old child out before the new one comes in, for replacing a card's content with a form.
defineProps<{ swap?: boolean }>();
</script>

<template>
    <Transition
        :mode="swap ? 'out-in' : undefined"
        :enter-active-class="swap ? 'transition duration-150 ease-out motion-reduce:transition-none' : 'transition duration-250 ease-out motion-reduce:transition-none'"
        enter-from-class="-translate-y-1 opacity-0"
        :leave-active-class="swap ? 'transition-opacity duration-100 ease-out motion-reduce:transition-none' : undefined"
        :leave-to-class="swap ? 'opacity-0' : undefined"
    >
        <slot />
    </Transition>
</template>
