<script setup lang="ts">
import { computed, watch } from "vue";
import { Button } from "~/shared/ui";
import type { UnsavedSetCounts } from "../composables/waitForPendingSets";
import { unsavedSetsSummary } from "../domain/unsavedSets";

export type UnsavedSetsDialogResult = "retry" | "saved";

const props = defineProps<{
    counts: () => UnsavedSetCounts;
    online: () => boolean;
    onResolve?: (action: UnsavedSetsDialogResult | null) => void;
}>();

const counts = computed(() => props.counts());
const summary = computed(() => unsavedSetsSummary(counts.value, props.online()));
const retryLabel = computed(() => (counts.value.failed === 1 ? "Retry set" : `Retry ${counts.value.failed} sets`));

watch(
    () => counts.value.failed === 0 && counts.value.pending === 0,
    (allSaved) => {
        if (allSaved) props.onResolve?.("saved");
    },
    { immediate: true },
);
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-4">
        <p class="m-0 text-sm text-fg-muted" aria-live="polite">{{ summary }}</p>
        <Button v-if="counts.failed" variant="primary" size="lg" block @click="onResolve?.('retry')">
            {{ retryLabel }}
        </Button>
        <Button variant="ghost" size="lg" block @click="onResolve?.(null)">Keep logging</Button>
    </div>
</template>
