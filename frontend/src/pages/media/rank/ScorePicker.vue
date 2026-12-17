<script setup lang="ts">
import { computed, ref } from "vue";
import { Pin } from "lucide-vue-next";
import type { RankedMediaItem } from "~/api/media/types";
import { useUpdateMedia } from "~/api/media/mutations";
import { Button, Popover } from "~/shared/ui";

const props = defineProps<{ item: RankedMediaItem; suggested: boolean }>();
const emit = defineEmits<{ pending: [boolean] }>();

const SCORES = Array.from({ length: 10 }, (_, i) => i + 1);
const open = ref(false);
const update = useUpdateMedia();
const anchored = computed(() => props.item.anchor_score !== null);
const triggerLabel = computed(() =>
    anchored.value ? `Your score for ${props.item.title}: ${props.item.anchor_score}. Change it` : `Give ${props.item.title} a score`,
);

async function pick(score: number | null) {
    open.value = false;
    if (score === props.item.anchor_score) return;
    emit("pending", true);
    try {
        await update.mutateAsync({ id: props.item.ID, payload: { anchor_score: score } });
    } catch {
        // The mutation's toast reports it.
    } finally {
        emit("pending", false);
    }
}
</script>

<template>
    <Popover v-model:open="open" :trigger-label="triggerLabel" align="end">
        <template #trigger>
            <span
                v-if="suggested && !anchored"
                class="inline-flex min-h-touch items-center rounded-control px-3 text-sm font-medium text-accent hover:bg-surface-3 lg:min-h-control-sm"
            >
                Score
            </span>
            <span
                v-else
                class="inline-flex size-touch items-center justify-center rounded-control hover:bg-surface-3 lg:size-control-sm"
                :class="anchored ? 'text-accent' : 'text-fg-subtle hover:text-fg'"
            >
                <Pin aria-hidden="true" class="size-4" :fill="anchored ? 'currentColor' : 'none'" />
            </span>
        </template>
        <div class="flex w-64 flex-col gap-3">
            <p class="m-0 text-sm text-fg-muted">
                Your 1–10 score for <span class="font-medium text-fg">{{ item.title }}</span>. Score a few items and the rest follow
                from the ranking.
            </p>
            <div class="grid grid-cols-5 gap-1" role="group" aria-label="Score">
                <Button
                    v-for="s in SCORES"
                    :key="s"
                    size="sm"
                    :variant="item.anchor_score === s ? 'primary' : 'secondary'"
                    :aria-pressed="item.anchor_score === s"
                    class="px-0 tabular-nums"
                    @click="pick(s)"
                >
                    {{ s }}
                </Button>
            </div>
            <Button v-if="anchored" size="sm" variant="ghost" @click="pick(null)">Clear score</Button>
        </div>
    </Popover>
</template>
