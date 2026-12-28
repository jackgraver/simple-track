<script setup lang="ts" generic="T extends { value: string; label: string }">
// Pick one picture from a small grid. The slot draws a tile; `label` is its accessible name.
defineProps<{ options: T[]; label: string }>();
const model = defineModel<string | null>({ required: true });
</script>

<template>
    <div role="group" :aria-label="label" class="grid grid-cols-4 gap-2 lg:grid-cols-5">
        <button
            v-for="o in options"
            :key="o.value"
            type="button"
            :aria-label="o.label"
            :aria-pressed="model === o.value"
            class="aspect-square cursor-pointer overflow-hidden rounded-control border border-line bg-transparent p-0 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent aria-pressed:border-accent aria-pressed:ring-2 aria-pressed:ring-accent"
            @click="model = o.value"
        >
            <slot :option="o" />
        </button>
    </div>
</template>
