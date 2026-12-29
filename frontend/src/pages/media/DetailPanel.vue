<script setup lang="ts">
import { computed } from "vue";
import { ArrowRight, CircleCheck, Ellipsis, Heart, X } from "lucide-vue-next";
import type { MediaItem, MediaStatus } from "~/api/media/types";
import { useMediaItem, useMediaRanking } from "~/api/media/queries";
import {
    Badge,
    Button,
    Card,
    CoverImage,
    ErrorState,
    IconButton,
    Menu,
    ProgressBar,
    SegmentedControl,
    Skeleton,
    useDelayedFlag,
} from "~/shared/ui";
import { parseYmd, toYmd } from "~/utils/day";
import { elapsed, progressInfo, queuePosition, shortDate } from "./domain/dashboard";
import { LENGTH_UNITS, MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS, MEDIA_TYPE_PLURALS } from "./labels";
import { MEDIA_TYPE_ICONS } from "./mediaTypeIcons";
import { usePlacePrompt } from "./place/usePlacePrompt";
import { useMediaActions } from "./useMediaActions";

const props = defineProps<{ id: number; planned: MediaItem[]; canWrite: boolean }>();
const emit = defineEmits<{ close: [] }>();

const query = useMediaItem(() => props.id);
const item = computed(() => query.data.value ?? null);
const showSkeleton = useDelayedFlag(() => query.data.value === undefined && !query.isError.value);
const actions = useMediaActions();
const place = usePlacePrompt();

const ranking = useMediaRanking(
    () => item.value?.type ?? "movie",
    () => item.value?.status === "completed",
);
const ranked = computed(() => {
    const r = ranking.data.value;
    const it = item.value;
    if (!r || !it || r.type !== it.type) return null;
    const hit = r.items.find((m) => m.ID === it.ID);
    if (hit) {
        return {
            text: `#${hit.rank} of ${r.items.length} ${MEDIA_TYPE_PLURALS[it.type].toLowerCase()}`,
            to: { name: "media-rank", query: { type: it.type, view: "ranking" } },
        };
    }
    if (r.items.length + r.unplaced.length < 2) return null;
    return { text: "Not ranked yet", to: null };
});

const now = new Date();
const statusOptions = (["planned", "in_progress", "completed"] as const).map((s) => ({ label: MEDIA_STATUS_LABELS[s], value: s }));
const sideStatus = computed(() => (item.value?.status === "on_hold" || item.value?.status === "dropped" ? item.value.status : null));
const moreItems = computed(() =>
    (["on_hold", "dropped"] as const).map((s) => ({ key: s, label: `Mark ${MEDIA_STATUS_LABELS[s].toLowerCase()}`, disabled: item.value?.status === s })),
);

const position = computed(() => (item.value?.status === "planned" ? queuePosition(props.planned, item.value.ID) : null));
const positionText = computed(() => {
    const p = position.value;
    if (!p || !item.value) return "";
    const inType = p.typeOf > 1 && p.typeOf < p.of ? ` · #${p.typeRank} of ${p.typeOf} ${MEDIA_TYPE_PLURALS[item.value.type].toLowerCase()}` : "";
    return `#${p.rank} of ${p.of} in Want to${inType}`;
});
const overline = computed(() => (item.value ? [MEDIA_TYPE_LABELS[item.value.type], item.value.release_year].filter(Boolean).join(" · ") : ""));
const progress = computed(() => (item.value ? progressInfo(item.value) : null));
const unit = computed(() => (item.value ? LENGTH_UNITS[item.value.type] : ""));
const progressText = computed(() => {
    const it = item.value;
    if (!it) return "";
    if (it.length) return `${it.progress ?? 0} of ${it.length} ${unit.value}`;
    return it.progress != null ? `${it.progress} ${unit.value}` : "Nothing logged yet";
});
const progressMeta = computed(() => {
    const it = item.value;
    if (!it) return "";
    const since = elapsed(it.started_at, now);
    return [
        progress.value?.left && `${progress.value.left} ${unit.value} left`,
        it.started_at && `started ${shortDate(it.started_at, now)}${since === "same day" ? "" : `, ${since} ago`}`,
    ]
        .filter(Boolean)
        .join(" · ")
        .replace(/^./, (c) => c.toUpperCase());
});
const finishedMeta = computed(() => {
    const it = item.value;
    if (!it) return "";
    const finished = toYmd(it.finished_at?.slice(0, 10));
    const took = finished ? elapsed(it.started_at, parseYmd(finished)) : "";
    return [
        took && (took === "same day" ? "Same day" : `Took ${took}`),
        it.length && `${it.length} ${unit.value}`,
        it.times_consumed > 1 && `${it.times_consumed} times`,
    ]
        .filter(Boolean)
        .join(" · ");
});
</script>

<template>
    <Card as="section" aria-label="Selected item" fill class="lg:min-h-[calc(100dvh-8rem)]">
        <ErrorState v-if="query.isError.value && !item" compact title="Couldn't load this item" :error="query.error.value" @retry="query.refetch()" />
        <template v-else-if="!item">
            <div v-if="showSkeleton" class="flex flex-col gap-4 pt-10">
                <div class="flex gap-4">
                    <Skeleton shape="block" width="7rem" height="10.5rem" />
                    <div class="flex flex-1 flex-col gap-2"><Skeleton width="85%" /><Skeleton width="55%" /></div>
                </div>
                <Skeleton shape="block" width="100%" height="2rem" />
            </div>
        </template>
        <div v-else class="flex flex-1 flex-col">
            <div class="-mt-1.5 -mr-1.5 flex items-center gap-1">
                <p class="m-0 flex min-w-0 flex-1 items-center gap-1.5 text-xs font-semibold tracking-wide text-fg-muted uppercase">
                    <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-3.5 shrink-0" />
                    <span class="truncate">{{ overline }}</span>
                </p>
                <IconButton
                    v-if="canWrite"
                    :label="item.favorite ? 'Remove from favourites' : 'Add to favourites'"
                    size="sm"
                    :aria-pressed="item.favorite"
                    @click="actions.setFavorite(item, !item.favorite)"
                >
                    <Heart :class="item.favorite ? 'fill-current text-danger' : ''" />
                </IconButton>
                <Menu v-if="canWrite" :items="moreItems" align="end" @select="actions.setStatus(item, $event as MediaStatus)">
                    <IconButton label="More" size="sm"><Ellipsis /></IconButton>
                </Menu>
                <IconButton label="Close" size="sm" @click="emit('close')"><X /></IconButton>
            </div>

            <div class="mt-3 flex gap-4">
                <span class="block h-42 w-28 shrink-0 overflow-hidden rounded-control border border-line bg-surface-2">
                    <CoverImage :src="item.cover_url" :alt="item.title" eager>
                        <template #fallback>
                            <span class="flex h-full items-center justify-center text-fg-subtle">
                                <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-7" stroke-width="1.5" />
                            </span>
                        </template>
                    </CoverImage>
                </span>
                <div class="flex min-w-0 flex-1 flex-col">
                    <h2 class="m-0 line-clamp-4 text-lg leading-snug font-semibold text-balance text-fg">{{ item.title }}</h2>
                    <p v-if="item.creator" class="m-0 mt-1 truncate text-sm text-fg-muted">{{ item.creator }}</p>
                </div>
            </div>

            <div class="mt-6 flex flex-col gap-3">
                <Badge v-if="!canWrite" size="md" class="self-start">{{ MEDIA_STATUS_LABELS[item.status] }}</Badge>
                <SegmentedControl
                    v-else
                    :model-value="item.status"
                    :options="statusOptions"
                    label="Status"
                    @update:model-value="actions.setStatus(item, $event as MediaStatus)"
                />

                <template v-if="item.status === 'in_progress' && progress">
                    <div class="flex flex-col gap-2">
                        <div class="flex items-baseline justify-between gap-3 text-sm">
                            <span class="font-medium text-fg tabular-nums">{{ progressText }}</span>
                            <span v-if="progress.percent != null" class="text-fg-muted tabular-nums">{{ progress.percent }}%</span>
                        </div>
                        <ProgressBar v-if="progress.percent != null" :value="progress.percent" :max="100" :label="`${item.title} progress`" />
                        <p v-if="progressMeta" class="m-0 text-xs text-fg-muted">{{ progressMeta }}</p>
                        <router-link v-if="!item.length && canWrite" :to="{ name: 'media-detail', params: { id: item.ID } }" class="text-xs">
                            Add the number of {{ unit }} to see how far along you are
                        </router-link>
                    </div>
                    <div v-if="canWrite" class="grid grid-cols-2 gap-2">
                        <Button v-if="progress.step" size="sm" variant="primary" @click="actions.setProgress(item, progress.step.next)">
                            {{ progress.step.label }}
                        </Button>
                        <Button size="sm" :class="progress.step ? '' : 'col-span-2'" @click="actions.finish(item)">Finish</Button>
                    </div>
                </template>
                <template v-else-if="item.status === 'planned'">
                    <p v-if="positionText" class="m-0 text-sm text-fg-muted tabular-nums">{{ positionText }}</p>
                    <div v-if="canWrite" class="grid grid-cols-2 gap-2">
                        <Button size="sm" variant="primary" @click="actions.start(item)">Start now</Button>
                        <Button size="sm" :disabled="position?.rank === 1" @click="actions.moveToTop(item, planned)">Move to top</Button>
                    </div>
                </template>
                <div v-else-if="item.status === 'completed'" class="flex flex-col gap-1">
                    <p class="m-0 flex items-center gap-2 text-sm font-medium text-fg">
                        <CircleCheck aria-hidden="true" class="size-4 text-success" />
                        {{ item.finished_at ? `Finished ${shortDate(item.finished_at, now)}` : "Finished" }}
                    </p>
                    <p v-if="finishedMeta" class="m-0 text-xs text-fg-muted">{{ finishedMeta }}</p>
                    <div v-if="ranked" class="mt-3 flex items-center justify-between gap-2">
                        <p class="m-0 text-sm text-fg-muted tabular-nums">{{ ranked.text }}</p>
                        <Button v-if="ranked.to" size="sm" variant="ghost" :to="ranked.to">See ranking</Button>
                        <Button v-else-if="canWrite" size="sm" variant="primary" @click="place.open(item.ID)">Place in ranking</Button>
                    </div>
                </div>
                <p v-else-if="sideStatus" class="m-0 text-sm text-fg-muted">
                    {{ MEDIA_STATUS_LABELS[sideStatus] }}{{ item.progress != null ? ` at ${progressText}` : "" }}.{{ canWrite ? " Pick a status above to move it back." : "" }}
                </p>
            </div>

            <section v-if="item.synopsis" aria-labelledby="media-panel-about" class="mt-6 flex flex-col gap-2 border-t border-line pt-5">
                <h3 id="media-panel-about" class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">About</h3>
                <p class="m-0 line-clamp-[14] text-sm leading-relaxed text-fg">{{ item.synopsis }}</p>
            </section>

            <div class="mt-auto pt-6">
                <Button block :to="{ name: 'media-detail', params: { id: item.ID } }">
                    Open full page
                    <template #icon-right><ArrowRight class="size-4" /></template>
                </Button>
            </div>
        </div>
    </Card>
</template>
