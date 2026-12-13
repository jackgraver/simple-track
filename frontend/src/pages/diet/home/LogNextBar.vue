<script setup lang="ts">
import { computed } from "vue";
import { type RouteLocationRaw, useRouter } from "vue-router";
import { Check, Plus, Zap } from "lucide-vue-next";
import { Button, IconButton } from "~/shared/ui";
import { formatInt, mealMacros } from "./dietDay";
import type { ChecklistRow } from "./dietToday";

const props = defineProps<{ next: ChecklistRow | null; logMealTo: RouteLocationRaw }>();
const emit = defineEmits<{ logNext: []; quickLog: [] }>();

const router = useRouter();
const nextKcal = computed(() => (props.next ? formatInt(mealMacros(props.next.meal).calories) : ""));
</script>

<template>
    <div class="sticky bottom-above-tabbar z-raised flex items-center gap-2 rounded-card border border-line bg-surface p-2 shadow-raised lg:hidden">
        <template v-if="next">
            <Button variant="primary" size="lg" class="min-w-0 flex-1" @click="emit('logNext')">
                <template #icon-left><Check class="size-4" /></template>
                <span class="truncate">Log next · {{ next.meal.name }}</span>
                <span class="shrink-0 font-normal tabular-nums opacity-70">{{ nextKcal }}</span>
            </Button>
            <IconButton variant="secondary" label="Log meal" @click="router.push(logMealTo)"><Plus /></IconButton>
        </template>
        <Button v-else variant="primary" size="lg" class="flex-1" :to="logMealTo">
            <template #icon-left><Plus class="size-4" /></template>
            Log meal
        </Button>
        <IconButton variant="secondary" label="Quick log" @click="emit('quickLog')"><Zap /></IconButton>
    </div>
</template>
