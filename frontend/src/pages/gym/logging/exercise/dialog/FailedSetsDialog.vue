<script setup lang="ts">
import { computed } from "vue";
import { Button, List, ListRow } from "~/shared/ui";
import { MAX_FAILED_ROWS, setNumbersLabel, type FailedSet } from "../domain/failedSets";

export type FailedSetsDialogResult = "retry";

const props = defineProps<{
    sets: FailedSet[];
    onResolve?: (action: FailedSetsDialogResult | null) => void;
}>();

const compact = computed(() => props.sets.length > MAX_FAILED_ROWS);
const numbersLabel = computed(() => setNumbersLabel(props.sets.map((s) => s.number)));
const hint = computed(
    () => `Retry, or delete ${props.sets.length === 1 ? "it" : "them"} from the list before finishing.`,
);
const retryLabel = computed(() => (props.sets.length === 1 ? "Retry set" : `Retry ${props.sets.length} sets`));
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-4">
        <List class="rounded-card border border-line bg-surface" aria-label="Sets that didn't save">
            <ListRow v-if="compact" error>
                <span class="tabular-nums">{{ numbersLabel }}</span>
                <template #trailing><span class="text-xs text-danger">Didn't save</span></template>
            </ListRow>
            <template v-else>
                <ListRow v-for="set in sets" :key="set.key" error>
                    <span class="tabular-nums">{{ set.label }}</span>
                    <template #trailing><span class="text-xs text-danger">Didn't save</span></template>
                </ListRow>
            </template>
        </List>
        <p class="m-0 text-sm text-fg-muted">{{ hint }}</p>
        <div class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-end">
            <Button variant="secondary" size="lg" @click="onResolve?.(null)">Keep logging</Button>
            <Button variant="primary" size="lg" @click="onResolve?.('retry')">{{ retryLabel }}</Button>
        </div>
    </div>
</template>
