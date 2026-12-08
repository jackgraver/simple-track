<script setup lang="ts">
import { CircleAlert, CircleCheck } from "lucide-vue-next";
import type { Signal, SignalAction } from "~/api/progress/types";
import { Button, Card } from "~/shared/ui";
import { splitEvidence } from "./domain/home";

const props = defineProps<{ signals: Signal[]; actionsEnabled: boolean }>();
const emit = defineEmits<{ act: [action: SignalAction] }>();

const actionsOf = (s: Signal) => (props.actionsEnabled ? (s.actions ?? []) : []);
</script>

<template>
    <Card :padding="signals.length ? 'none' : 'md'">
        <p v-if="!signals.length" class="m-0 flex items-center gap-2 text-sm font-medium text-fg">
            <CircleCheck aria-hidden="true" class="size-5 shrink-0 text-success" />
            Nothing needs changing this week
        </p>
        <ul v-else class="m-0 flex list-none flex-col divide-y divide-line p-0">
            <li v-for="s in signals" :key="s.kind + s.title" class="flex gap-3 px-4 py-3">
                <CircleAlert aria-hidden="true" class="mt-0.5 size-4 shrink-0 text-warn" />
                <div class="flex min-w-0 flex-1 flex-col gap-1.5">
                    <h3 class="m-0 text-sm font-semibold text-fg">{{ s.title }}</h3>
                    <ul v-if="splitEvidence(s.evidence).evidence.length" class="m-0 flex list-none flex-col gap-0.5 p-0 text-xs text-fg-muted tabular-nums">
                        <li v-for="line in splitEvidence(s.evidence).evidence" :key="line">{{ line }}</li>
                    </ul>
                    <ul v-if="splitEvidence(s.evidence).done.length" class="m-0 flex list-none flex-col gap-0.5 p-0 text-xs text-fg">
                        <li v-for="line in splitEvidence(s.evidence).done" :key="line" class="flex items-center gap-1.5">
                            <CircleCheck aria-hidden="true" class="size-3.5 shrink-0 text-success" />
                            <span><span class="sr-only">Done: </span>{{ line }}</span>
                        </li>
                    </ul>
                    <div v-if="actionsOf(s).length" class="flex flex-wrap gap-2 pt-1">
                        <Button v-for="a in actionsOf(s)" :key="a.label" variant="secondary" @click="emit('act', a)">{{ a.label }}</Button>
                    </div>
                </div>
            </li>
        </ul>
    </Card>
</template>
