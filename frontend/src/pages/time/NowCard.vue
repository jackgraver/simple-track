<script setup lang="ts">
import { computed } from "vue";
import { useSaveTimeBlock } from "~/api/time/mutations";
import type { TimeCategory, TimeKind } from "~/api/time/types";
import { announce } from "~/shared/ui/announce";
import type { Ymd } from "~/utils/day";
import { Button, Card } from "~/shared/ui";
import { draftOf, payloadOf, type BlockDraft } from "./domain/draft";
import { continues, formatClock, formatDuration, formatRange, toLog, type Span } from "./domain/timeDay";
import { toneOf } from "./domain/tones";

const props = defineProps<{ day: Ymd; now: number; isToday: boolean; planned: Span[]; actual: Span[]; categories: Map<number, TimeCategory> }>();
const emit = defineEmits<{ add: [kind: TimeKind, slot?: { from: number; to: number }] }>();

const save = useSaveTimeBlock();
const current = computed(() => (props.isToday ? props.planned.find((s) => s.from <= props.now && s.to > props.now) : undefined));
const next = computed(() => (props.isToday ? props.planned.find((s) => s.from > props.now) : undefined));
const pending = computed(() => toLog(props.planned, props.actual, props.now));
const suggestion = computed(() => pending.value?.suggestion ?? null);

const nameOf = (s: Span) => s.block.label || (props.categories.get(s.block.category_id)?.name ?? "");
const toneFor = (s: Span) => toneOf(props.categories.get(s.block.category_id)?.color);

async function confirm() {
    const s = suggestion.value;
    if (!s || save.isPending.value) return;
    const earlier = continues(props.actual, s);
    const draft: BlockDraft = earlier
        ? { ...draftOf(earlier.block, props.day), to: s.to }
        : { ...draftOf(s.block, props.day), id: undefined, kind: "actual", from: s.from, to: s.to, plannedBlockId: s.block.id };
    try {
        await save.mutateAsync({ id: draft.id, payload: payloadOf(draft, draft.categoryId!, props.day) });
        announce(`Logged ${nameOf(s)}`);
    } catch {
        // The mutation's toast reports it.
    }
}

function other() {
    const span = suggestion.value ?? (pending.value && { from: pending.value.since, to: pending.value.until });
    emit("add", "actual", span ? { from: span.from, to: span.to } : undefined);
}
</script>

<template>
    <Card>
        <div class="flex flex-col gap-4">
            <div v-if="isToday" class="flex flex-col gap-1">
                <span class="text-xs font-medium text-fg-muted">Planned now</span>
                <p class="m-0 flex items-center gap-2 text-lg font-semibold">
                    <template v-if="current">
                        <span aria-hidden="true" class="size-3 shrink-0 rounded-full" :class="toneFor(current).dot"></span>
                        <span class="min-w-0 truncate">{{ nameOf(current) }}</span>
                        <span class="shrink-0 text-sm font-normal text-fg-muted tabular-nums">until {{ formatClock(current.to) }}</span>
                    </template>
                    <template v-else>Nothing</template>
                </p>
                <p v-if="next" class="m-0 truncate text-sm text-fg-muted tabular-nums">Next: {{ nameOf(next) }} at {{ formatClock(next.from) }}</p>
            </div>
            <div class="flex flex-col gap-2">
                <p v-if="pending && isToday" class="m-0 text-sm text-fg-muted tabular-nums">
                    Not logged since {{ formatClock(pending.since) }} ({{ formatDuration(pending.until - pending.since) }})
                </p>
                <p v-else-if="isToday && actual.length" class="m-0 text-sm text-fg-muted">Your log is up to date</p>
                <template v-if="suggestion">
                    <p class="m-0 text-sm">
                        You planned <strong class="font-semibold">{{ nameOf(suggestion) }}</strong>
                        <span class="tabular-nums">, {{ formatRange(suggestion.from, suggestion.to) }}</span>
                    </p>
                    <Button variant="primary" size="lg" block :loading="save.isPending.value" @click="confirm">Did it</Button>
                    <Button block @click="other">Something else</Button>
                </template>
                <Button v-else variant="primary" size="lg" block @click="other">Log time</Button>
            </div>
        </div>
    </Card>
</template>
