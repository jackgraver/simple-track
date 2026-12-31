<script setup lang="ts">
import { computed } from "vue";
import { Check, Square, SquareCheck } from "lucide-vue-next";
import type { WorkoutPlan } from "~/api/workout/types";
import { MenuAction } from "~/shared/ui";

const props = defineProps<{
    plan: WorkoutPlan;
    on: boolean;
    multiple: boolean;
    /** "Planned for today", on the plans the schedule has for this day. */
    planned?: string;
}>();
const emit = defineEmits<{ select: [event: Event] }>();

const checkbox = computed(() => (props.multiple ? { role: "menuitemcheckbox", "aria-checked": props.on } : {}));
const boxIcon = computed(() => (props.on ? SquareCheck : Square));
</script>

<template>
    <MenuAction v-bind="checkbox" :icon="multiple ? boxIcon : undefined" @select="(e: Event) => emit('select', e)">
        {{ plan.name }}
        <template #trailing>
            <template v-if="on && !multiple">
                <Check aria-hidden="true" class="size-4 text-fg" />
                <span class="sr-only">Current</span>
            </template>
            <template v-else>{{ planned }}</template>
        </template>
    </MenuAction>
</template>
