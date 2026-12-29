<script setup lang="ts">
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Button, IconButton, SegmentedControl } from "~/shared/ui";

defineProps<{ view: "day" | "week"; label: string; isCurrent: boolean }>();
const emit = defineEmits<{ step: [by: 1 | -1]; today: [] }>();

const route = useRoute();
const router = useRouter();
const options = [
    { label: "Day", value: "time" as const },
    { label: "Week", value: "time-week" as const },
];
const page = computed({
    get: () => (route.name === "time-week" ? "time-week" : "time"),
    set: (name: "time" | "time-week") => void router.push({ name, query: route.query }),
});
</script>

<template>
    <div class="flex flex-col gap-4 lg:flex-row-reverse lg:items-center lg:justify-between">
        <SegmentedControl v-model="page" class="lg:w-auto" :options="options" label="View" />
        <div class="flex items-center justify-between gap-2 lg:justify-start">
            <IconButton :label="`Previous ${view}`" @click="emit('step', -1)"><ChevronLeft /></IconButton>
            <h2 class="m-0 text-base font-semibold tabular-nums lg:min-w-48 lg:text-center" aria-live="polite">{{ label }}</h2>
            <IconButton :label="`Next ${view}`" @click="emit('step', 1)"><ChevronRight /></IconButton>
            <Button v-if="!isCurrent" size="sm" variant="ghost" @click="emit('today')">Today</Button>
        </div>
    </div>
</template>
