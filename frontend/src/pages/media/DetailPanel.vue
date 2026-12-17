<script setup lang="ts">
import { computed } from "vue";
import { ArrowRight, Ellipsis, Heart, X } from "lucide-vue-next";
import type { MediaItem, MediaStatus } from "~/api/media/types";
import { useMediaItem } from "~/api/media/queries";
import {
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
import { progressInfo, rankInType, shortDate } from "./domain/dashboard";
import { MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS, MEDIA_TYPE_PLURALS } from "./labels";
import { MEDIA_TYPE_ICONS } from "./mediaTypeIcons";
import StarRating from "./StarRating.vue";
import { useMediaActions } from "./useMediaActions";

const props = defineProps<{ id: number; planned: MediaItem[] }>();
const emit = defineEmits<{ close: [] }>();

const query = useMediaItem(() => props.id);
const item = computed(() => query.data.value ?? null);
const showSkeleton = useDelayedFlag(() => query.data.value === undefined && !query.isError.value);
const actions = useMediaActions(() => {});

const now = new Date();
const MAIN_STATUSES = ["planned", "in_progress", "completed"] as const satisfies MediaStatus[];
const statusOptions = computed(() => {
    const shown: MediaStatus[] = [...MAIN_STATUSES];
    if (item.value && !shown.includes(item.value.status)) shown.push(item.value.status);
    return shown.map((s) => ({ label: MEDIA_STATUS_LABELS[s], value: s }));
});
const moreStatuses = computed(() =>
    (["on_hold", "dropped"] as const).map((s) => ({ key: s, label: MEDIA_STATUS_LABELS[s], disabled: item.value?.status === s })),
);

const rank = computed(() => (item.value?.status === "planned" ? rankInType(props.planned, item.value.ID) : null));
const overline = computed(() => {
    const it = item.value;
    if (!it) return "";
    if (it.status === "planned" && rank.value) return `Want to · #${rank.value} in ${MEDIA_TYPE_PLURALS[it.type]}`;
    if (it.status === "completed" && it.finished_at) return `Completed · ${shortDate(it.finished_at, now)}`;
    return MEDIA_STATUS_LABELS[it.status];
});
const byline = computed(() => (item.value ? [MEDIA_TYPE_LABELS[item.value.type], item.value.release_year].filter(Boolean).join(" · ") : ""));
const progress = computed(() => (item.value ? progressInfo(item.value) : null));
const dates = computed(() => {
    const it = item.value;
    if (!it) return "";
    return [
        it.started_at && `Started ${shortDate(it.started_at, now)}`,
        it.finished_at && `Finished ${shortDate(it.finished_at, now)}`,
        it.times_consumed > 1 && `${it.times_consumed} times`,
    ]
        .filter(Boolean)
        .join(" · ");
});
</script>

<template>
    <Card as="section" aria-label="Selected item" class="flex flex-col gap-5 lg:min-h-[calc(100dvh-8rem)]">
        <ErrorState v-if="query.isError.value && !item" compact title="Couldn't load this item" :error="query.error.value" @retry="query.refetch()" />
        <template v-else-if="!item">
            <div v-if="showSkeleton" class="flex gap-4">
                <Skeleton shape="block" width="8rem" height="12rem" />
                <div class="flex flex-1 flex-col gap-2"><Skeleton width="80%" /><Skeleton width="50%" /></div>
            </div>
        </template>
        <template v-else>
            <div class="flex gap-4">
                <span class="block h-48 w-32 shrink-0 overflow-hidden rounded-card border border-line bg-surface-2">
                    <CoverImage :src="item.cover_url" :alt="item.title" eager>
                        <template #fallback>
                            <span class="flex h-full items-center justify-center text-fg-subtle">
                                <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-8" stroke-width="1.5" />
                            </span>
                        </template>
                    </CoverImage>
                </span>
                <div class="flex min-w-0 flex-1 flex-col gap-1">
                    <div class="flex items-start justify-between gap-1">
                        <p class="m-0 pt-1 text-xs text-fg-muted">{{ overline }}</p>
                        <div class="-mt-1 -mr-1 flex shrink-0">
                            <IconButton
                                :label="item.favorite ? 'Remove from favourites' : 'Add to favourites'"
                                size="sm"
                                :aria-pressed="item.favorite"
                                @click="actions.setFavorite(item, !item.favorite)"
                            >
                                <Heart :class="item.favorite ? 'fill-current text-danger' : ''" />
                            </IconButton>
                            <IconButton label="Close" size="sm" @click="emit('close')"><X /></IconButton>
                        </div>
                    </div>
                    <h2 class="m-0 text-xl leading-tight font-semibold text-balance text-fg">{{ item.title }}</h2>
                    <p class="m-0 text-sm text-fg-muted">{{ byline }}</p>
                    <p v-if="item.creator" class="m-0 text-sm text-fg-muted">{{ item.creator }}</p>
                    <StarRating class="mt-auto" size="sm" :model-value="item.rating" @update:model-value="actions.setRating(item, $event)" />
                </div>
            </div>

            <div class="flex items-center gap-2">
                <SegmentedControl
                    class="min-w-0 flex-1"
                    size="sm"
                    :model-value="item.status"
                    :options="statusOptions"
                    label="Status"
                    @update:model-value="actions.setStatus(item, $event as MediaStatus)"
                />
                <Menu :items="moreStatuses" align="end" @select="actions.setStatus(item, $event as MediaStatus)">
                    <IconButton label="More statuses" size="sm"><Ellipsis /></IconButton>
                </Menu>
            </div>

            <div v-if="item.status === 'in_progress' && progress" class="flex flex-col gap-3 rounded-control bg-surface-2 p-3">
                <div v-if="progress.label" class="flex items-center gap-3">
                    <ProgressBar v-if="progress.percent != null" :value="progress.percent" :max="100" :label="`${item.title} progress`" class="flex-1" />
                    <span class="text-sm text-fg tabular-nums">{{ progress.label }}</span>
                </div>
                <div class="grid grid-cols-2 gap-2">
                    <Button v-if="progress.step" size="sm" @click="actions.setProgress(item, progress.step.next)">{{ progress.step.label }}</Button>
                    <Button size="sm" :class="progress.step ? '' : 'col-span-2'" @click="actions.finish(item)">Finish</Button>
                </div>
            </div>
            <div v-else-if="item.status === 'planned'" class="grid grid-cols-2 gap-2">
                <Button size="sm" @click="actions.start(item)">Start now</Button>
                <Button size="sm" :disabled="rank === 1" @click="actions.moveToTopOfType(item, planned)">
                    Move to top of {{ MEDIA_TYPE_PLURALS[item.type] }}
                </Button>
            </div>

            <p v-if="item.synopsis" class="m-0 line-clamp-[12] text-sm leading-relaxed text-fg-muted">{{ item.synopsis }}</p>
            <p v-if="dates" class="m-0 text-xs text-fg-subtle">{{ dates }}</p>

            <Button block class="mt-auto" :to="{ name: 'media-detail', params: { id: item.ID } }">
                Open full page
                <template #icon-right><ArrowRight class="size-4" /></template>
            </Button>
        </template>
    </Card>
</template>
