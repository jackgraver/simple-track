<script setup lang="ts">
/** A label between two hairlines, as the meal list's "Others" heading draws it. */
withDefaults(defineProps<{ as?: string }>(), { as: "div" });
</script>

<template>
    <component :is="as" class="m-0 flex items-center gap-2">
        <span class="h-px flex-1 bg-line" aria-hidden="true"></span>
        <slot />
        <span class="h-px flex-1 bg-line" aria-hidden="true"></span>
    </component>
</template>
