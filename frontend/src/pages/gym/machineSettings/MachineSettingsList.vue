<script setup lang="ts">
import type { MachineSetting } from "~/api/workout/types";

defineProps<{ settings: MachineSetting[] }>();
</script>

<template>
    <!-- Spans: the logger shows this inside a button. Label first for screen readers, value first by eye. -->
    <span class="flex flex-wrap gap-x-6 gap-y-3">
        <span v-for="s in settings" :key="s.label" class="flex min-w-0 flex-col-reverse justify-end">
            <span class="text-xs text-fg-muted">{{ s.label }}</span>
            <span class="text-lg font-semibold wrap-break-word text-fg tabular-nums">{{ s.value.trim() || "—" }}</span>
        </span>
    </span>
</template>
