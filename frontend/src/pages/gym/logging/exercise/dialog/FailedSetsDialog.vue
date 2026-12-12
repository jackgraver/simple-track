<script setup lang="ts">
import { computed, watch } from "vue";
import { useOnline } from "~/api/online";
import type { SetRowStatus } from "~/api/workout/cache/sets";
import { Button, List } from "~/shared/ui";
import type { SidedSet } from "../domain/unilateral";
import { MAX_FAILED_ROWS, combinedStatus, setNumbersLabel, setsWithKeys } from "../domain/failedSets";
import LoggedSetRow from "../components/LoggedSetRow.vue";

export type FailedSetsDialogResult = "saved" | "discarded";

const props = defineProps<{
    rows: () => readonly (SidedSet & { status: SetRowStatus })[];
    keys: readonly string[];
    retry: () => void;
    onResolve?: (action: FailedSetsDialogResult | null) => void;
}>();

const online = useOnline();
const sets = computed(() => setsWithKeys(props.rows(), props.keys));
const compact = computed(() => sets.value.length > MAX_FAILED_ROWS);
const numbersLabel = computed(() => setNumbersLabel(sets.value.map((s) => s.number)));
const status = computed(() => combinedStatus(sets.value));
const failedCount = computed(() => sets.value.filter((s) => s.status === "error").length);
const retryLabel = computed(() => {
    if (status.value === "pending") return online.value ? "Saving…" : "Waiting for connection…";
    return failedCount.value === 1 ? "Retry set" : `Retry ${failedCount.value} sets`;
});

watch(status, (now) => {
    if (now === "success") props.onResolve?.("saved");
});
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-4">
        <List class="rounded-card border border-line bg-surface" aria-label="Sets not saved">
            <LoggedSetRow v-if="compact" :status="status">
                <span class="tabular-nums">{{ numbersLabel }}</span>
            </LoggedSetRow>
            <template v-else>
                <LoggedSetRow v-for="set in sets" :key="set.key" :status="set.status">
                    <span class="tabular-nums">{{ set.label }}</span>
                </LoggedSetRow>
            </template>
        </List>
        <div class="grid grid-cols-2 gap-2">
            <Button variant="danger" size="lg" block @click="onResolve?.('discarded')">Discard unsaved</Button>
            <Button variant="primary" size="lg" block :loading="status === 'pending'" @click="retry">{{ retryLabel }}</Button>
        </div>
    </div>
</template>
