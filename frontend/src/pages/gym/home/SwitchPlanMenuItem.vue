<script setup lang="ts">
import { Check } from "lucide-vue-next";
import type { WorkoutPlan } from "~/api/workout/types";
import { MenuAction } from "~/shared/ui";

defineProps<{ plan: WorkoutPlan; on: boolean; combining: boolean; scheduled: boolean }>();
const emit = defineEmits<{ select: [] }>();
</script>

<template>
    <MenuAction @select="emit('select')">
        {{ plan.name }}
        <template #trailing>
            <template v-if="combining">{{ on ? "Remove" : "Add" }}</template>
            <template v-else-if="on">
                <Check aria-hidden="true" class="size-4 text-fg" />
                <span class="sr-only">Current</span>
            </template>
            <template v-else-if="scheduled">Scheduled</template>
        </template>
    </MenuAction>
</template>
