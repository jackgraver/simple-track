<script setup lang="ts">
// A vertical group of ListRows. `inset` pads the group so rows line up inside a Card with padding;
// `plain` drops the dividers between rows (a dense picker list).
defineProps<{ inset?: boolean; plain?: boolean }>();
</script>

<template>
    <ul class="m-0 flex list-none flex-col p-0" :class="[inset ? 'px-1' : '', plain ? '' : 'divide-y divide-line']">
        <slot />
    </ul>
</template>
