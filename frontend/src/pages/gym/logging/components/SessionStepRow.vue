<script setup lang="ts">
import type { MenuItem } from "~/shared/ui";
import { Check, ChevronRight, MoreVertical } from "lucide-vue-next";
import { Badge, IconButton, ListRow, Menu } from "~/shared/ui";

// One step on the session list: Up next (featured), "Or pick another" and Done all use it. The right
// edge holds one thing in a fixed touch-size box so the ⋮, chevron and check line up: the menu when
// one is given, a check when done, else a chevron.
defineProps<{
    name: string;
    subtitle?: string | null;
    badge?: { text: string; tone: "success" | "neutral" } | null;
    menu?: MenuItem[];
    done?: boolean;
    featured?: boolean;
}>();
const emit = defineEmits<{
    (e: "select"): void;
    (e: "menu", key: string): void;
}>();
</script>

<template>
    <ListRow @click="emit('select')">
        <span :class="featured ? 'font-semibold' : done ? 'text-fg-muted' : ''">{{ name }}</span>
        <span v-if="done" class="sr-only">, done</span>
        <template v-if="subtitle" #subtitle>
            <span class="tabular-nums" :class="done ? 'text-fg-subtle' : ''">{{ subtitle }}</span>
        </template>
        <template v-if="badge" #trailing>
            <Badge :tone="badge.tone">{{ badge.text }}</Badge>
        </template>
        <template #end>
            <Menu v-if="menu" :items="menu" @select="emit('menu', $event)">
                <IconButton :label="`More actions for ${name}`">
                    <MoreVertical />
                </IconButton>
            </Menu>
            <span v-else aria-hidden="true" class="flex size-touch items-center justify-center lg:size-row">
                <Check v-if="done" class="size-5 text-success" />
                <ChevronRight v-else class="size-5 text-fg-subtle" />
            </span>
        </template>
    </ListRow>
</template>
