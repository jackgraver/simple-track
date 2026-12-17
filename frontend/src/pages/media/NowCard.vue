<script setup lang="ts">
import { computed } from "vue";
import type { RouteLocationRaw } from "vue-router";
import type { MediaItem, MediaType } from "~/api/media/types";
import { Button, Card, CoverImage, ProgressBar } from "~/shared/ui";
import { progressInfo } from "./domain/dashboard";
import { MEDIA_TYPE_LABELS, MEDIA_TYPE_PLURALS } from "./labels";
import { MEDIA_TYPE_ICONS } from "./mediaTypeIcons";

const props = defineProps<{ item: MediaItem; to: RouteLocationRaw; next: MediaItem | null; selected?: boolean }>();
const emit = defineEmits<{ step: [progress: number]; finish: []; "show-next": [type: MediaType] }>();

const progress = computed(() => progressInfo(props.item));
const byline = computed(() => [MEDIA_TYPE_LABELS[props.item.type], props.item.creator].filter(Boolean).join(" · "));
</script>

<template>
    <Card padding="none" class="flex flex-col" :class="selected ? 'border-accent ring-1 ring-accent' : ''" :data-media-id="item.ID">
        <router-link
            :to
            :aria-current="selected ? 'true' : undefined"
            class="flex min-w-0 gap-3 rounded-t-card p-3 no-underline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent"
        >
            <span class="block aspect-[2/3] w-13 shrink-0 overflow-hidden rounded-control border border-line bg-surface-2">
                <CoverImage :src="item.cover_url" :alt="item.title">
                    <template #fallback>
                        <span class="flex h-full items-center justify-center text-fg-subtle">
                            <component :is="MEDIA_TYPE_ICONS[item.type]" aria-hidden="true" class="size-5" stroke-width="1.5" />
                        </span>
                    </template>
                </CoverImage>
            </span>
            <span class="flex min-w-0 flex-1 flex-col gap-0.5">
                <span class="truncate font-semibold text-fg">{{ item.title }}</span>
                <span class="truncate text-xs text-fg-muted">{{ byline }}</span>
                <span v-if="progress.label" class="mt-auto flex items-center gap-2 pt-2">
                    <ProgressBar v-if="progress.percent != null" :value="progress.percent" :max="100" :label="`${item.title} progress`" class="flex-1" />
                    <span class="shrink-0 text-xs text-fg-muted tabular-nums">{{ progress.label }}</span>
                </span>
            </span>
        </router-link>
        <div class="mt-auto flex items-center gap-2 border-t border-line px-3 py-2">
            <Button v-if="next" variant="ghost" size="sm" class="min-w-0 flex-1 justify-start px-1 text-xs font-normal text-fg-muted" @click="emit('show-next', item.type)">
                <span class="truncate">Next in {{ MEDIA_TYPE_PLURALS[item.type] }}: <span class="text-fg">{{ next.title }}</span></span>
            </Button>
            <span v-else class="flex-1" />
            <Button v-if="progress.step" size="sm" :aria-label="`${progress.step.label} on ${item.title}`" @click="emit('step', progress.step.next)">
                {{ progress.step.label }}
            </Button>
            <Button size="sm" :aria-label="`Finish ${item.title}`" @click="emit('finish')">Finish</Button>
        </div>
    </Card>
</template>
