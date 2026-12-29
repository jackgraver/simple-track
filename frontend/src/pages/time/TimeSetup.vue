<script setup lang="ts">
import { Clock } from "lucide-vue-next";
import { useSaveTimeCategory } from "~/api/time/mutations";
import { Button, EmptyState } from "~/shared/ui";

/** Set while the starters are added one by one, so the page keeps showing this until the last. */
const adding = defineModel<boolean>("adding", { required: true });
const emit = defineEmits<{ categories: [] }>();

const STARTERS = ["Work", "Projects", "Gym", "Leisure", "Chores", "Sleep"];

const createCategory = useSaveTimeCategory();
async function addStarters() {
    adding.value = true;
    try {
        for (const [i, name] of STARTERS.entries()) await createCategory.mutateAsync({ payload: { name, color: (i + 1) % STARTERS.length } });
    } catch {
        // The mutation's toast reports it; the ones added are listed.
    } finally {
        adding.value = false;
    }
}
</script>

<template>
    <EmptyState
        :icon="Clock"
        title="What does your time go to?"
        :description="`Start with ${STARTERS.join(', ')}, or make your own categories. You can change them later.`"
    >
        <template #action>
            <div class="flex flex-wrap justify-center gap-2">
                <Button @click="emit('categories')">Make my own</Button>
                <Button variant="primary" :loading="adding" @click="addStarters">Use these</Button>
            </div>
        </template>
    </EmptyState>
</template>
