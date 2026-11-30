<script setup lang="ts">
import { computed } from "vue";
import { Button } from "~/shared/ui";

const props = defineProps<{
    failed: number;
    pending: number;
    onResolve?: (action: "retry" | null) => void;
}>();

const setWord = (n: number) => (n === 1 ? "set" : "sets");
const summary = computed(() => {
    const parts: string[] = [];
    if (props.failed) parts.push(`${props.failed} ${setWord(props.failed)} didn't save`);
    if (props.pending) parts.push(`${props.pending} still saving`);
    return parts.join(", ") + ".";
});
</script>

<template>
    <div class="flex w-full min-w-0 flex-col gap-4">
        <p class="m-0 text-sm text-fg-muted">{{ summary }} Finish once they've all saved.</p>
        <Button v-if="failed" variant="primary" size="lg" block @click="onResolve?.('retry')">
            Retry {{ failed === 1 ? "set" : `${failed} sets` }}
        </Button>
        <Button variant="ghost" size="lg" block @click="onResolve?.(null)">Keep logging</Button>
    </div>
</template>
