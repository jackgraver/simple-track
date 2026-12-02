<script setup lang="ts">
import type { MenuItem } from "~/shared/ui";
import { computed } from "vue";
import { ChevronRight, MoreVertical } from "lucide-vue-next";
import { Badge, IconButton, ListRow, Menu } from "~/shared/ui";
import { formatWeightDelta } from "../exercise/domain/liveLogging";
import type { UpNextItem } from "../exercise/domain/upNext";

// One unfinished step on the session list: "Up next" (featured: bold name + overload badge) and the
// "Or pick another" rows. Lifts get the row menu; other steps a chevron.
const props = defineProps<{ item: UpNextItem; menu: MenuItem[]; featured?: boolean }>();
const emit = defineEmits<{
    (e: "select"): void;
    (e: "menu", key: string): void;
}>();

const badge = computed(() => {
    const o = props.item.overload;
    if (!props.featured || o.kind !== "up") return null;
    return {
        text: `${o.earned ? "↑ " : ""}${formatWeightDelta(o.delta)}`,
        tone: o.earned ? "success" : "neutral",
    } as const;
});
const subtitle = computed(() => {
    const { weight, machineSettings, detail } = props.item;
    const settings = machineSettings
        .slice(0, 3)
        .map((s) => `${s.label} ${s.value.trim() || "—"}`)
        .join(" · ");
    return [weight != null ? `${weight} lb` : null, settings || detail].filter(Boolean).join(" · ");
});
</script>

<template>
    <ListRow @click="emit('select')">
        <span :class="featured ? 'font-semibold' : ''">{{ item.name }}</span>
        <template v-if="subtitle" #subtitle>
            <span class="tabular-nums">{{ subtitle }}</span>
        </template>
        <template v-if="badge" #trailing>
            <Badge :tone="badge.tone">{{ badge.text }}</Badge>
        </template>
        <template #end>
            <Menu v-if="item.kind === 'lift'" :items="menu" @select="emit('menu', $event)">
                <IconButton :label="`More actions for ${item.name}`">
                    <MoreVertical />
                </IconButton>
            </Menu>
            <ChevronRight v-else class="size-4 text-fg-subtle" aria-hidden="true" />
        </template>
    </ListRow>
</template>
