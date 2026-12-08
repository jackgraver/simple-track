<script setup lang="ts">
import { computed } from "vue";
import { formatDay } from "~/pages/progress/setup/domain/setup";
import type { ChangeMarker } from "./domain/home";

const props = defineProps<{ markers: ChangeMarker[] }>();
const sorted = computed(() => [...props.markers].reverse());
</script>

<template>
    <details v-if="markers.length" class="text-sm text-fg-muted">
        <summary class="cursor-pointer text-fg">Changes marked on the chart ({{ markers.length }})</summary>
        <ul class="m-0 mt-1 flex list-none flex-col gap-1.5 p-0">
            <li v-for="m in sorted" :key="m.index">
                <span class="tabular-nums text-fg">{{ formatDay(m.date) }}</span>
                <span v-for="i in m.items" :key="i.text" class="block">{{ i.text }}<template v-if="i.reason"> · {{ i.reason }}</template></span>
            </li>
        </ul>
    </details>
</template>
