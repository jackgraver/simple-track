<script setup lang="ts">
import { computed, ref } from "vue";
import { Pin } from "lucide-vue-next";
import type { MediaType, RankedMediaItem } from "~/api/media/types";
import { useMediaRanking } from "~/api/media/queries";
import { Button, Card, CoverImage, EmptyState, ErrorState, List, ListRow, SkeletonList, useDelayedFlag } from "~/shared/ui";
import { MEDIA_TYPE_LABELS } from "../labels";
import { MEDIA_TYPE_ICONS } from "../mediaTypeIcons";
import RankMoveMenu from "./RankMoveMenu.vue";
import ScorePicker from "./ScorePicker.vue";

const props = defineProps<{ type: MediaType; canWrite: boolean }>();
const emit = defineEmits<{ compare: []; place: [id: number] }>();

const query = useMediaRanking(() => props.type);
const ranking = computed(() => query.data.value ?? null);
const showSkeleton = useDelayedFlag(computed(() => query.isPending.value));
const typeLabel = computed(() => MEDIA_TYPE_LABELS[props.type].toLowerCase());

const tiers = computed(() => {
    const groups: RankedMediaItem[][] = [];
    for (const item of ranking.value?.items ?? []) (groups[item.tier] ??= []).push(item);
    return groups;
});

const scored = computed(() => ranking.value?.items.some((i) => i.points !== null) ?? false);
const suggested = computed(() => new Set(ranking.value?.suggested_anchors ?? []));
const anchorCount = computed(() => ranking.value?.items.filter((i) => i.anchor_score !== null).length ?? 0);
const pendingId = ref<number | null>(null);

// Each row's value and its uncertainty: the 1-10 score once the type has an anchor, else the
// relative log-strength.
function value(item: RankedMediaItem) {
    return scored.value ? { mid: item.points ?? 0, sd: item.points_sd } : { mid: item.score, sd: item.sd };
}

// One shared scale for every row: 1-10 once scored, else the widest interval (± 2 sd) in the list.
const scale = computed(() => {
    if (scored.value) return { lo: 1, span: 9 };
    const items = ranking.value?.items ?? [];
    const lo = Math.min(...items.map((i) => i.score - 2 * i.sd), -1);
    const hi = Math.max(...items.map((i) => i.score + 2 * i.sd), 1);
    return { lo, span: hi - lo };
});
const pct = (v: number) => `${((v - scale.value.lo) / scale.value.span) * 100}%`;
function signed(v: number) {
    const r = Math.round(v * 10) / 10;
    return `${r > 0 ? "+" : r < 0 ? "−" : ""}${Math.abs(r).toFixed(1)}`;
}
function label(item: RankedMediaItem) {
    if (!scored.value) return signed(item.score);
    return item.anchor_score !== null ? String(item.anchor_score) : (item.points ?? 0).toFixed(1);
}

function intervalStyle(item: RankedMediaItem) {
    const { mid, sd } = value(item);
    const lo = Math.max(mid - 2 * sd, scale.value.lo);
    const hi = Math.min(mid + 2 * sd, scale.value.lo + scale.value.span);
    return { left: pct(lo), width: `${((hi - lo) / scale.value.span) * 100}%` };
}
</script>

<template>
    <ErrorState v-if="query.isError.value && !ranking" :error="query.error.value" title="Couldn't load the ranking" @retry="query.refetch()" />
    <SkeletonList v-else-if="showSkeleton" :rows="6" />
    <EmptyState
        v-else-if="ranking && ranking.items.length + ranking.unplaced.length < 2"
        :title="`Finish two ${typeLabel} items to rank them`"
        description="Only completed items are ranked, against others of the same type."
    />
    <div v-else-if="ranking" class="flex flex-col gap-6" :class="query.isPlaceholderData.value ? 'opacity-60' : ''">
        <div class="flex flex-col items-start gap-2 lg:flex-row lg:items-center lg:justify-between">
            <p class="m-0 text-sm text-fg-muted">
                <template v-if="ranking.items.length === 0">Nothing ranked yet.{{ canWrite ? " Place an item to start." : "" }}</template>
                <template v-else-if="ranking.comparisons === 0">Ranked by hand so far.{{ canWrite ? " Compare items to get scores." : "" }}</template>
                <template v-else>
                    From <span class="tabular-nums">{{ ranking.comparisons }}</span>
                    {{ ranking.comparisons === 1 ? "answer" : "answers" }}.
                    <template v-if="scored">
                        Scores out of 10 come from the {{ anchorCount === 1 ? "item" : `${anchorCount} items` }} you scored
                        (<Pin aria-hidden="true" class="inline size-3 align-baseline" /><span class="sr-only">pinned</span>) and where
                        the rest rank around {{ anchorCount === 1 ? "it" : "them" }}.
                    </template>
                    <template v-else-if="ranking.items.length > 1 && canWrite">Score the marked items 1–10 and every ranked item gets a score.</template>
                    Scores show their likely range; a new tier starts once an item is clearly below the tier's top.
                </template>
            </p>
            <Button v-if="ranking.items.length > 1 && canWrite" size="sm" class="shrink-0" @click="emit('compare')">Compare more</Button>
        </div>
        <section v-if="ranking.unplaced.length" aria-labelledby="unplaced" class="flex flex-col gap-2">
            <h2 id="unplaced" class="m-0 text-sm font-semibold text-fg-muted">
                Not ranked yet <span class="font-normal text-fg-subtle tabular-nums">· {{ ranking.unplaced.length }}</span>
            </h2>
            <Card padding="none">
                <List>
                    <ListRow v-for="item in ranking.unplaced" :key="item.ID" v-on="canWrite ? { click: () => emit('place', item.ID) } : {}">
                        <template #leading>
                            <span class="block h-12 w-8 shrink-0 overflow-hidden rounded-control border border-line bg-surface-2">
                                <CoverImage :src="item.cover_url" alt="">
                                    <template #fallback>
                                        <span class="flex h-full items-center justify-center text-fg-subtle">
                                            <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-4" />
                                        </span>
                                    </template>
                                </CoverImage>
                            </span>
                        </template>
                        {{ item.title }}
                        <template v-if="canWrite" #trailing>
                            <span class="text-sm font-medium text-accent">Place</span>
                        </template>
                    </ListRow>
                </List>
            </Card>
        </section>
        <section v-for="(group, t) in tiers" :key="t" :aria-labelledby="`tier-${t}`" class="flex flex-col gap-2">
            <h2 :id="`tier-${t}`" class="m-0 text-sm font-semibold text-fg-muted">
                Tier {{ t + 1 }} <span class="font-normal text-fg-subtle tabular-nums">· {{ group.length }}</span>
            </h2>
            <Card padding="none">
                <List>
                    <ListRow v-for="item in group" :key="item.ID" :to="`/media/${item.ID}`" :pending="pendingId === item.ID">
                        <template #leading>
                            <span class="w-6 text-right text-sm text-fg-muted tabular-nums">{{ item.rank }}</span>
                            <span class="ml-2 block h-12 w-8 shrink-0 overflow-hidden rounded-control border border-line bg-surface-2">
                                <CoverImage :src="item.cover_url" alt="">
                                    <template #fallback>
                                        <span class="flex h-full items-center justify-center text-fg-subtle">
                                            <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-4" />
                                        </span>
                                    </template>
                                </CoverImage>
                            </span>
                        </template>
                        {{ item.title }}
                        <template #subtitle>
                            {{ item.comparisons }} {{ item.comparisons === 1 ? "answer" : "answers" }}<template v-if="item.moved"> · moved by you</template>
                        </template>
                        <template #trailing>
                            <span class="relative hidden h-2 w-32 rounded-full bg-surface-3 sm:block" aria-hidden="true">
                                <span class="absolute inset-y-0 rounded-full bg-accent opacity-30" :style="intervalStyle(item)" />
                                <span class="absolute top-1/2 size-2 -translate-1/2 rounded-full bg-accent" :style="{ left: pct(value(item).mid) }" />
                            </span>
                            <span class="w-20 text-right text-xs">
                                <template v-if="item.anchor_score !== null">
                                    <span class="font-medium text-fg">{{ label(item) }}</span><span class="sr-only">, your score</span>
                                </template>
                                <template v-else>
                                    {{ label(item) }}<span v-if="value(item).sd >= 0.05" class="text-fg-subtle"> ±{{ (2 * value(item).sd).toFixed(1) }}</span>
                                </template>
                            </span>
                        </template>
                        <template v-if="canWrite" #end>
                            <ScorePicker
                                :item
                                :suggested="suggested.has(item.ID)"
                                @pending="(on) => (pendingId = on ? item.ID : null)"
                            />
                            <RankMoveMenu :item :items="ranking.items" :type @pending="(on) => (pendingId = on ? item.ID : null)" />
                        </template>
                    </ListRow>
                </List>
            </Card>
        </section>
    </div>
</template>
