<script setup lang="ts">
import type { Signal, SignalAction } from "~/api/progress/types";
import { Button, Card } from "~/shared/ui";

defineProps<{ signal: Signal; actionsEnabled: boolean; busy?: boolean }>();
const emit = defineEmits<{ act: [action: SignalAction] }>();
</script>

<template>
    <Card>
        <div class="flex flex-col gap-2">
            <h3 class="m-0 text-base font-semibold text-fg">{{ signal.title }}</h3>
            <ul v-if="signal.evidence?.length" class="m-0 flex list-disc flex-col gap-1 pl-5 text-sm text-fg-muted">
                <li v-for="line in signal.evidence" :key="line">{{ line }}</li>
            </ul>
            <div v-if="actionsEnabled && signal.actions?.length" class="flex flex-wrap gap-2 pt-1">
                <Button v-for="a in signal.actions" :key="a.label" variant="secondary" :disabled="busy" @click="emit('act', a)">{{ a.label }}</Button>
            </div>
        </div>
    </Card>
</template>
