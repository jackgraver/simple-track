<script setup lang="ts">
import type { MenuItem } from "~/shared/ui";
import { computed } from "vue";
import { Check, ChevronRight, MoreVertical } from "lucide-vue-next";
import { Badge, IconButton, IconSwap, ListRow, Menu } from "~/shared/ui";

const props = defineProps<{
    name: string;
    subtitle?: string | null;
    badge?: { text: string; tone: "success" | "neutral" } | null;
    menu?: MenuItem[];
    done?: boolean;
    skipped?: boolean;
    featured?: boolean;
}>();
const emit = defineEmits<{
    (e: "select"): void;
    (e: "menu", key: string): void;
}>();

const nameClass = computed(() => {
    if (props.featured) return "font-semibold";
    if (props.done || props.skipped) return "text-fg-muted";
    return "";
});
const subtitleClass = computed(() => (props.done || props.skipped ? "text-fg-subtle" : ""));
const shownBadge = computed(() => (props.skipped ? { text: "Skipped", tone: "neutral" as const } : props.badge));
</script>

<template>
    <ListRow @click="emit('select')">
        <span :class="nameClass">{{ name }}</span>
        <span v-if="done" class="sr-only">, done</span>
        <span v-else-if="skipped" class="sr-only">, skipped</span>
        <template v-if="subtitle" #subtitle>
            <span class="tabular-nums" :class="subtitleClass">{{ subtitle }}</span>
        </template>
        <template v-if="shownBadge || !menu" #trailing>
            <Badge v-if="shownBadge" :tone="shownBadge.tone" :class="menu ? '-mr-2' : ''">{{ shownBadge.text }}</Badge>
            <span v-if="!menu" aria-hidden="true" class="-mr-2 flex size-touch items-center justify-center lg:size-row">
                <IconSwap :icon="done ? Check : ChevronRight" class="size-5" :class="done ? 'text-success' : 'text-fg-subtle'" />
            </span>
        </template>
        <template v-if="menu" #end>
            <Menu :items="menu" @select="emit('menu', $event)">
                <IconButton :label="`More actions for ${name}`">
                    <MoreVertical />
                </IconButton>
            </Menu>
        </template>
    </ListRow>
</template>
