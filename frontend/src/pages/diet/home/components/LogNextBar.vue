<script setup lang="ts">
import { computed } from "vue";
import type { RouteLocationRaw } from "vue-router";
import { Plus, Zap } from "lucide-vue-next";
import { Button } from "~/shared/ui";
import { formatInt, mealMacros } from "../domain/dietDay";
import type { ChecklistRow } from "../domain/dietToday";

const props = defineProps<{ next: ChecklistRow | null; logMealTo: RouteLocationRaw }>();
const emit = defineEmits<{ logNext: []; quickLog: [] }>();

const nextKcal = computed(() => (props.next ? formatInt(mealMacros(props.next.meal).calories) : ""));
</script>

<template>
    <div class="fixed inset-x-0 bottom-0 z-raised border-t border-line bg-canvas px-4 pb-safe lg:hidden">
        <div class="flex items-stretch gap-2 py-2">
            <Button
                v-if="next"
                variant="primary"
                size="lg"
                class="min-w-0 flex-1"
                @click="emit('logNext')"
            >
                <span class="flex w-full min-w-0 items-center justify-between gap-3">
                    <span class="flex min-w-0 flex-col items-start leading-tight">
                        <span class="text-xs font-medium opacity-80">Log next</span>
                        <span class="max-w-full truncate font-semibold">{{ next.meal.name }}</span>
                    </span>
                    <span class="shrink-0 text-sm tabular-nums opacity-80">{{ nextKcal }}</span>
                </span>
            </Button>
            <Button
                :variant="next ? 'secondary' : 'primary'"
                :size="next ? 'md' : 'lg'"
                :class="next ? 'w-14' : 'flex-1'"
                :aria-label="next ? 'Log meal' : undefined"
                :to="logMealTo"
            >
                <Plus class="size-5" aria-hidden="true" />
                <template v-if="!next">Log meal</template>
            </Button>
            <Button variant="secondary" class="w-14" aria-label="Quick log" @click="emit('quickLog')">
                <Zap class="size-5" aria-hidden="true" />
            </Button>
        </div>
    </div>
</template>
