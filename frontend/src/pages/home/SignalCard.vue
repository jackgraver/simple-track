<script setup lang="ts">
import { CircleAlert, CircleCheck } from "lucide-vue-next";
import { computed } from "vue";
import type { Signal, SignalAction } from "~/api/progress/types";
import { Button, Card } from "~/shared/ui";
import { splitEvidence } from "./domain/home";

const props = defineProps<{ signal: Signal; actionsEnabled: boolean }>();
const emit = defineEmits<{ act: [action: SignalAction] }>();

const lines = computed(() => splitEvidence(props.signal.evidence));
const actions = computed(() => (props.actionsEnabled ? (props.signal.actions ?? []) : []));
</script>

<template>
    <Card>
        <div class="flex gap-3">
            <CircleAlert aria-hidden="true" class="mt-0.5 size-5 shrink-0 text-warn" />
            <div class="flex min-w-0 flex-1 flex-col gap-2">
                <h3 class="m-0 text-base font-semibold text-fg">{{ signal.title }}</h3>
                <ul v-if="lines.evidence.length" class="m-0 flex list-none flex-col gap-1 p-0 text-sm text-fg-muted tabular-nums">
                    <li v-for="line in lines.evidence" :key="line">{{ line }}</li>
                </ul>
                <ul v-if="lines.done.length" class="m-0 flex list-none flex-col gap-1 p-0 text-sm text-fg">
                    <li v-for="line in lines.done" :key="line" class="flex items-center gap-1.5">
                        <CircleCheck aria-hidden="true" class="size-4 shrink-0 text-success" />
                        <span><span class="sr-only">Done: </span>{{ line }}</span>
                    </li>
                </ul>
                <div v-if="actions.length" class="flex flex-wrap gap-2 pt-1">
                    <Button v-for="a in actions" :key="a.label" variant="secondary" size="sm" @click="emit('act', a)">{{ a.label }}</Button>
                </div>
            </div>
        </div>
    </Card>
</template>
