<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import type { ComparisonOutcome, MediaItem, MediaType } from "~/api/media/types";
import { useCompareMedia, useDeleteComparison } from "~/api/media/mutations";
import { useMediaRanking, useNextComparison } from "~/api/media/queries";
import { Button, CoverImage, EmptyState, ErrorState, Skeleton, useDelayedFlag, useIsDesktop } from "~/shared/ui";
import { MEDIA_TYPE_LABELS } from "../labels";
import { MEDIA_TYPE_ICONS } from "../mediaTypeIcons";

const props = defineProps<{ type: MediaType }>();
const emit = defineEmits<{ "show-ranking": [] }>();

const skip = ref<[number, number][]>([]);
const next = useNextComparison(() => props.type, skip);
const ranking = useMediaRanking(() => props.type);
const compare = useCompareMedia();
const undo = useDeleteComparison();
const isDesktop = useIsDesktop();

const pair = computed(() => next.data.value ?? null);
const busy = computed(() => compare.isPending.value || undo.isPending.value || next.isFetching.value);
const showSkeleton = useDelayedFlag(computed(() => next.isPending.value));
const answered = ref(0);
const last = ref<{ id: number; text: string } | null>(null);
const typeLabel = computed(() => MEDIA_TYPE_LABELS[props.type].toLowerCase());
const completedCount = computed(() => ranking.data.value?.items.length ?? 0);

function byline(item: MediaItem) {
    return [item.creator, item.release_year].filter(Boolean).join(" · ");
}

function summary(left: MediaItem, right: MediaItem, outcome: ComparisonOutcome) {
    if (outcome === "tie") return `${left.title} and ${right.title} about the same`;
    const [won, lost] = outcome === "left" ? [left, right] : [right, left];
    return `${won.title} over ${lost.title}`;
}

async function answer(outcome: ComparisonOutcome) {
    const p = pair.value;
    if (!p || busy.value) return;
    const [left, right] = p;
    const saved = await compare.mutateAsync({ left_id: left.ID, right_id: right.ID, outcome }).catch(() => null);
    if (!saved) return;
    answered.value++;
    last.value = { id: saved.id, text: summary(left, right, outcome) };
}

function skipPair() {
    const p = pair.value;
    if (!p || busy.value) return;
    skip.value = [...skip.value, [p[0].ID, p[1].ID]];
}

async function undoLast() {
    const l = last.value;
    if (!l || busy.value) return;
    await undo.mutateAsync(l.id).catch(() => null);
    if (undo.isError.value) return;
    answered.value = Math.max(0, answered.value - 1);
    last.value = null;
}

function onKey(e: KeyboardEvent) {
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) return;
    const target = e.target as HTMLElement | null;
    if (target?.closest("input, textarea, select, [contenteditable=true], [role=menu]")) return;
    const action = { ArrowLeft: "left", ArrowRight: "right", ArrowDown: "tie", s: "skip" }[e.key];
    if (!action) return;
    e.preventDefault();
    if (action === "skip") skipPair();
    else void answer(action as ComparisonOutcome);
}
onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));
</script>

<template>
    <ErrorState v-if="next.isError.value && !pair" :error="next.error.value" title="Couldn't load the next pair" @retry="next.refetch()" />
    <div v-else-if="showSkeleton" class="mx-auto grid w-full max-w-md grid-cols-2 gap-4">
        <div v-for="n in 2" :key="n" class="flex flex-col gap-2">
            <div class="aspect-[2/3] w-full"><Skeleton shape="block" width="100%" height="100%" /></div>
            <Skeleton width="75%" />
        </div>
    </div>
    <EmptyState
        v-else-if="!next.isPending.value && !pair && skip.length"
        title="You skipped the rest"
        description="Every pair left is one you skipped. Ask them again, or look at the ranking."
    >
        <template #action>
            <div class="flex gap-2">
                <Button @click="skip = []">Ask skipped again</Button>
                <Button variant="ghost" @click="emit('show-ranking')">See ranking</Button>
            </div>
        </template>
    </EmptyState>
    <EmptyState
        v-else-if="!next.isPending.value && !pair"
        :title="`Finish two ${typeLabel} items to compare them`"
        :description="`Only completed items are ranked. You have ${completedCount}.`"
    >
        <template #action>
            <Button :to="{ name: 'media', query: {} }">Go to your list</Button>
        </template>
    </EmptyState>
    <section v-else-if="pair" aria-labelledby="compare-question" class="mx-auto flex w-full max-w-md flex-col gap-4">
        <h2 id="compare-question" class="m-0 text-center text-lg font-semibold text-fg">Which did you prefer?</h2>
        <div class="grid grid-cols-2 gap-4" :class="busy ? 'opacity-60' : ''">
            <div v-for="(item, i) in pair" :key="item.ID" class="flex min-w-0 flex-col gap-2">
                <div class="relative aspect-[2/3] overflow-hidden rounded-card border border-line bg-surface-2">
                    <CoverImage :src="item.cover_url" :alt="item.title" eager>
                        <template #fallback>
                            <span class="flex h-full items-center justify-center text-fg-subtle">
                                <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-10" stroke-width="1.5" />
                            </span>
                        </template>
                    </CoverImage>
                </div>
                <div class="min-w-0">
                    <p class="m-0 line-clamp-2 text-sm font-medium text-fg">{{ item.title }}</p>
                    <p class="m-0 truncate text-xs text-fg-muted">{{ byline(item) || "\u00a0" }}</p>
                </div>
                <Button
                    block
                    :disabled="busy"
                    :aria-label="`Prefer ${item.title}`"
                    @click="answer(i === 0 ? 'left' : 'right')"
                >
                    This one
                </Button>
            </div>
        </div>
        <div class="flex flex-col gap-2">
            <Button variant="ghost" block :disabled="busy" @click="answer('tie')">About the same</Button>
            <Button variant="ghost" block :disabled="busy" @click="skipPair">Skip</Button>
        </div>
        <p v-if="isDesktop" class="m-0 text-center text-xs text-fg-subtle">← / → to pick, ↓ about the same, S to skip</p>
        <p class="m-0 flex min-h-touch flex-wrap items-center justify-center gap-x-2 text-sm text-fg-muted lg:min-h-0" aria-live="polite">
            <template v-if="last">
                <span class="tabular-nums">{{ answered }} answered.</span>
                <span class="min-w-0 truncate">Last: {{ last.text }}</span>
                <Button variant="ghost" size="sm" :loading="undo.isPending.value" @click="undoLast">Undo</Button>
            </template>
        </p>
    </section>
</template>
