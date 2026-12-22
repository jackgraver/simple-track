<script setup lang="ts">
import { computed } from "vue";
import type { RouteLocationRaw } from "vue-router";
import type { MediaItem, MediaType } from "~/api/media/types";
import { Button } from "~/shared/ui";
import { progressInfo } from "./domain/dashboard";
import { MEDIA_TYPE_LABELS, MEDIA_TYPE_PLURALS } from "./labels";
import MediaCard from "./MediaCard.vue";

const props = defineProps<{ item: MediaItem; to: RouteLocationRaw; next: MediaItem | null; selected?: boolean; canWrite: boolean }>();
const emit = defineEmits<{ step: [progress: number]; finish: []; "show-next": [type: MediaType] }>();

const progress = computed(() => progressInfo(props.item));
const subtitle = computed(() => progress.value.label || [MEDIA_TYPE_LABELS[props.item.type], props.item.creator].filter(Boolean).join(" · ") || " ");
</script>

<template>
    <MediaCard :item :to :selected :subtitle show-progress>
        <template #footer>
            <div class="flex flex-col gap-1.5">
                <div v-if="canWrite" class="grid gap-1.5" :class="progress.step ? 'grid-cols-2' : 'grid-cols-1'">
                    <Button v-if="progress.step" size="sm" :aria-label="`${progress.step.label} on ${item.title}`" @click="emit('step', progress.step.next)">
                        {{ progress.step.label }}
                    </Button>
                    <Button size="sm" :aria-label="`Finish ${item.title}`" @click="emit('finish')">Finish</Button>
                </div>
                <Button v-if="next" variant="ghost" size="sm" class="min-w-0 justify-start px-1 text-xs font-normal text-fg-muted" @click="emit('show-next', item.type)">
                    <span class="truncate">Next in {{ MEDIA_TYPE_PLURALS[item.type] }}: <span class="text-fg">{{ next.title }}</span></span>
                </Button>
            </div>
        </template>
    </MediaCard>
</template>
