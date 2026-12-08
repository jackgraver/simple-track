<script setup lang="ts">
import { computed } from "vue";
import { Disclosure } from "~/shared/ui";
import { shortDay, type ChangeMarker } from "./domain/home";

const props = defineProps<{ markers: ChangeMarker[] }>();
const sorted = computed(() => [...props.markers].reverse());
const summary = computed(() => `${props.markers.length} ${props.markers.length === 1 ? "change" : "changes"} marked on the chart`);
</script>

<template>
    <Disclosure v-if="markers.length" :summary="summary">
        <ul class="m-0 flex list-none flex-col gap-2 p-0">
            <li v-for="m in sorted" :key="m.index" class="flex flex-col">
                <span class="text-xs font-medium text-fg-muted tabular-nums">{{ shortDay(m.date) }}</span>
                <span v-for="i in m.items" :key="i.text" class="text-fg">
                    {{ i.text }}<span v-if="i.reason" class="text-fg-muted"> · {{ i.reason }}</span>
                </span>
            </li>
        </ul>
    </Disclosure>
</template>
