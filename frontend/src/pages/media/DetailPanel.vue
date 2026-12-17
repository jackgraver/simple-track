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
const statusOptions = (["planned", "in_progress", "completed"] as const).map((s) => ({ label: MEDIA_STATUS_LABELS[s], value: s }));
const sideStatus = computed(() => (item.value?.status === "on_hold" || item.value?.status === "dropped" ? item.value.status : null));
const moreItems = computed(() =>
    (["on_hold", "dropped"] as const).map((s) => ({ key: s, label: `Mark ${MEDIA_STATUS_LABELS[s].toLowerCase()}`, disabled: item.value?.status === s })),
);

const rank = computed(() => (item.value?.status === "planned" ? rankInType(props.planned, item.value.ID) : null));
const overline = computed(() => (item.value ? [MEDIA_TYPE_LABELS[item.value.type], item.value.release_year].filter(Boolean).join(" · ") : ""));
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
                    :label="item.favorite ? 'Remove from favourites' : 'Add to favourites'"
                    size="sm"
                    :aria-pressed="item.favorite"
                    @click="actions.setFavorite(item, !item.favorite)"
                >
                    <Heart :class="item.favorite ? 'fill-current text-danger' : ''" />
                </IconButton>
                <Menu :items="moreItems" align="end" @select="actions.setStatus(item, $event as MediaStatus)">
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
                    <StarRating class="mt-auto" size="md" :model-value="item.rating" @update:model-value="actions.setRating(item, $event)" />
                </div>
            </div>

            <div class="mt-6 flex flex-col gap-3">
                <SegmentedControl
                    :model-value="item.status"
                    :options="statusOptions"
                    label="Status"
                    @update:model-value="actions.setStatus(item, $event as MediaStatus)"
                />

                <template v-if="item.status === 'in_progress' && progress">
                    <div v-if="progress.label" class="flex flex-col gap-1.5">
                        <div class="flex items-baseline justify-between text-sm">
                            <span class="text-fg tabular-nums">{{ progress.label }}</span>
                            <span v-if="progress.percent != null" class="text-xs text-fg-muted tabular-nums">{{ progress.percent }}%</span>
                        </div>
                        <ProgressBar v-if="progress.percent != null" :value="progress.percent" :max="100" :label="`${item.title} progress`" />
                    </div>
                    <div class="grid grid-cols-2 gap-2">
                        <Button v-if="progress.step" size="sm" variant="primary" @click="actions.setProgress(item, progress.step.next)">
                            {{ progress.step.label }}
                        </Button>
                        <Button size="sm" :class="progress.step ? '' : 'col-span-2'" @click="actions.finish(item)">Finish</Button>
                    </div>
                </template>
                <template v-else-if="item.status === 'planned'">
                    <p v-if="rank" class="m-0 text-sm text-fg-muted">#{{ rank }} in your {{ MEDIA_TYPE_PLURALS[item.type] }} queue</p>
                    <div class="grid grid-cols-2 gap-2">
                        <Button size="sm" variant="primary" @click="actions.start(item)">Start now</Button>
                        <Button size="sm" :disabled="rank === 1" :aria-label="`Move to top of ${MEDIA_TYPE_PLURALS[item.type]}`" @click="actions.moveToTopOfType(item, planned)">
                            Move to top
                        </Button>
                    </div>
                </template>
                <p v-else-if="sideStatus" class="m-0 text-sm text-fg-muted">{{ MEDIA_STATUS_LABELS[sideStatus] }}. Pick a status above to move it back.</p>

                <p v-if="dates" class="m-0 text-xs text-fg-muted">{{ dates }}</p>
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
