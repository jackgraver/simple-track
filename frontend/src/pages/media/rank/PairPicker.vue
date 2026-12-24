<script setup lang="ts">
import { onBeforeUnmount, onMounted } from "vue";
import type { ComparisonOutcome, MediaItem } from "~/api/media/types";
import { Badge, Button, CoverImage, useIsDesktop } from "~/shared/ui";
import { MEDIA_TYPE_ICONS } from "../mediaTypeIcons";

/** "Which did you prefer?" between two covers. `tag` labels the left one (e.g. the item being placed). */
const props = defineProps<{ pair: [MediaItem, MediaItem]; busy: boolean; tag?: string }>();
const emit = defineEmits<{ answer: [ComparisonOutcome]; skip: [] }>();
const isDesktop = useIsDesktop();

function byline(item: MediaItem) {
    return [item.creator, item.release_year].filter(Boolean).join(" · ");
}

function onKey(e: KeyboardEvent) {
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey || props.busy) return;
    const target = e.target as HTMLElement | null;
    if (target?.closest("input, textarea, select, [contenteditable=true], [role=menu]")) return;
    const action = { ArrowLeft: "left", ArrowRight: "right", ArrowDown: "tie", s: "skip" }[e.key];
    if (!action) return;
    e.preventDefault();
    if (action === "skip") emit("skip");
    else emit("answer", action as ComparisonOutcome);
}
onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));
</script>

<template>
    <div class="flex flex-col gap-4">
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
                    <Badge v-if="tag && i === 0" tone="accent" class="absolute top-2 left-2">{{ tag }}</Badge>
                </div>
                <div class="min-w-0">
                    <p class="m-0 line-clamp-2 text-sm font-medium text-fg">{{ item.title }}</p>
                    <p class="m-0 truncate text-xs text-fg-muted">{{ byline(item) || "\u00a0" }}</p>
                </div>
                <Button block :disabled="busy" :aria-label="`Prefer ${item.title}`" @click="emit('answer', i === 0 ? 'left' : 'right')">
                    This one
                </Button>
            </div>
        </div>
        <div class="flex flex-col gap-2">
            <Button variant="ghost" block :disabled="busy" @click="emit('answer', 'tie')">About the same</Button>
            <Button variant="ghost" block :disabled="busy" @click="emit('skip')">Skip</Button>
        </div>
        <p v-if="isDesktop" class="m-0 text-center text-xs text-fg-subtle">← / → to pick, ↓ about the same, S to skip</p>
    </div>
</template>
