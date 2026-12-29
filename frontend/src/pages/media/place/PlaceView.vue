<script setup lang="ts">
import { computed, ref } from "vue";
import { CircleCheck } from "lucide-vue-next";
import type { ComparisonOutcome, MediaPlacement } from "~/api/media/types";
import { useCompareMedia, useDeleteComparison } from "~/api/media/mutations";
import { useMediaRanking, usePlacement } from "~/api/media/queries";
import { Button, Card, CoverImage, EmptyState, ErrorState, Skeleton, useDelayedFlag } from "~/shared/ui";
import { MEDIA_TYPE_PLURALS } from "../labels";
import { MEDIA_TYPE_ICONS } from "../mediaTypeIcons";
import PairPicker from "../rank/PairPicker.vue";

/** Binary-search one finished item into its type's ranking. `rankingLink` offers the ranking page when done. */
const props = defineProps<{ id: number; rankingLink?: boolean }>();
const emit = defineEmits<{ place: [id: number]; close: [] }>();

const skip = ref<number[]>([]);
const query = usePlacement(() => props.id, skip);
const placement = computed(() => query.data.value ?? null);
const ranking = useMediaRanking(
    () => placement.value?.item.type ?? "movie",
    () => !!placement.value,
);
const compare = useCompareMedia();
const undo = useDeleteComparison();

const answered = ref<number[]>([]);
const busy = computed(() => compare.isPending.value || undo.isPending.value || query.isFetching.value);
const showSkeleton = useDelayedFlag(computed(() => query.isPending.value));
const rankingTo = computed(() => ({ name: "media-rank", query: { type: placement.value?.item.type, view: "ranking" } }));
const plural = computed(() => (placement.value ? MEDIA_TYPE_PLURALS[placement.value.item.type].toLowerCase() : ""));
const nextUnplaced = computed(() => ranking.data.value?.unplaced.find((m) => m.ID !== props.id) ?? null);

const range = computed(() => {
    const p = placement.value;
    if (!p) return { left: "0%", width: "0%" };
    return { left: `${((p.best - 1) / p.of) * 100}%`, width: `${((p.worst - p.best + 1) / p.of) * 100}%` };
});
const rangeText = computed(() => {
    const p = placement.value;
    if (!p) return "";
    if (p.best === p.worst) return `#${p.best} of ${p.of}`;
    if (p.best === 1 && p.worst === p.of) return `Anywhere in ${p.of}`;
    return `Between #${p.best} and #${p.worst} of ${p.of}`;
});

function neighbours(p: MediaPlacement) {
    if (p.above && p.below) return `Between ${p.above.title} and ${p.below.title}`;
    if (p.below) return `At the top, above ${p.below.title}`;
    if (p.above) return `At the bottom, below ${p.above.title}`;
    return "";
}

async function answer(outcome: ComparisonOutcome) {
    const p = placement.value;
    if (!p?.opponent || busy.value) return;
    const saved = await compare.mutateAsync({ left_id: p.item.ID, right_id: p.opponent.ID, outcome }).catch(() => null);
    if (saved) answered.value = [...answered.value, saved.id];
}

function skipOpponent() {
    const o = placement.value?.opponent;
    if (o && !busy.value) skip.value = [...skip.value, o.ID];
}

async function undoLast() {
    const last = answered.value[answered.value.length - 1];
    if (last == null || busy.value) return;
    await undo.mutateAsync(last).catch(() => null);
    if (!undo.isError.value) answered.value = answered.value.slice(0, -1);
}
</script>

<template>
    <ErrorState v-if="query.isError.value && !placement" :error="query.error.value" title="Couldn't load the placement" @retry="query.refetch()" />
    <div v-else-if="showSkeleton" class="mx-auto flex w-full max-w-md flex-col gap-4">
        <Skeleton shape="block" height="3.5rem" />
        <div class="grid grid-cols-2 gap-4">
            <div v-for="n in 2" :key="n" class="aspect-[2/3] w-full"><Skeleton shape="block" width="100%" height="100%" /></div>
        </div>
    </div>
    <div v-else-if="placement" class="mx-auto flex w-full max-w-md flex-col gap-4">
        <Card padding="sm">
            <div class="flex items-center gap-3">
            <span class="block h-12 w-8 shrink-0 overflow-hidden rounded-control border border-line bg-surface-2">
                <CoverImage :src="placement.item.cover_url" alt="">
                    <template #fallback>
                        <span class="flex h-full items-center justify-center text-fg-subtle">
                            <component :is="MEDIA_TYPE_ICONS[placement.item.type]" aria-hidden="true" class="size-4" />
                        </span>
                    </template>
                </CoverImage>
            </span>
            <div class="flex min-w-0 flex-1 flex-col gap-1.5">
                <p class="m-0 flex items-baseline justify-between gap-2 text-sm">
                    <span class="min-w-0 truncate font-medium text-fg">{{ placement.item.title }}</span>
                    <span class="shrink-0 text-fg-muted tabular-nums" aria-live="polite">{{ rangeText }}</span>
                </p>
                <span class="relative block h-1.5 rounded-full bg-surface-3" aria-hidden="true">
                    <span class="absolute inset-y-0 rounded-full bg-accent transition-[left,width] duration-150 ease-out" :style="range" />
                </span>
            </div>
            </div>
        </Card>

        <section v-if="placement.opponent" aria-labelledby="compare-question" class="flex flex-col gap-4">
            <PairPicker :pair="[placement.item, placement.opponent]" :busy tag="Placing" @answer="answer" @skip="skipOpponent" />
            <Button variant="ghost" block :disabled="busy" @click="emit('close')">Later</Button>
        </section>

        <EmptyState
            v-else-if="placement.rank"
            :icon="CircleCheck"
            :title="`#${placement.rank} of ${placement.of} ${plural}`"
            :description="neighbours(placement)"
        >
            <template #action>
                <div class="flex flex-col gap-2 lg:flex-row">
                    <Button v-if="nextUnplaced" variant="primary" @click="emit('place', nextUnplaced.ID)">Next: {{ nextUnplaced.title }}</Button>
                    <Button v-if="rankingLink" :to="rankingTo">See ranking</Button>
                    <Button :variant="nextUnplaced ? 'ghost' : 'primary'" @click="emit('close')">Done</Button>
                </div>
            </template>
        </EmptyState>
        <EmptyState
            v-else-if="skip.length"
            title="You skipped the rest"
            description="Every item it could be compared with was skipped."
        >
            <template #action>
                <Button @click="skip = []">Ask skipped again</Button>
            </template>
        </EmptyState>
        <EmptyState
            v-else
            title="Nothing to rank it against yet"
            :description="`Finish another of your ${plural} and come back.`"
        >
            <template #action>
                <Button @click="emit('close')">Close</Button>
            </template>
        </EmptyState>

        <p class="m-0 flex min-h-touch flex-wrap items-center justify-center gap-x-2 text-sm text-fg-muted lg:min-h-0">
            <template v-if="answered.length">
                <span class="tabular-nums">{{ answered.length }} answered.</span>
                <Button variant="ghost" size="sm" :loading="undo.isPending.value" @click="undoLast">Undo</Button>
            </template>
        </p>
    </div>
</template>
