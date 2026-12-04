<script setup lang="ts">
import type { MenuItem } from "~/shared/ui";
import { computed } from "vue";
import { Check, ChevronRight, MoreVertical } from "lucide-vue-next";
import { Badge, IconButton, ListRow, Menu } from "~/shared/ui";

const props = defineProps<{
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

const nameClass = computed(() => {
    if (props.featured) return "font-semibold";
    if (props.done) return "text-fg-muted";
    return "";
});
const subtitleClass = computed(() => (props.done ? "text-fg-subtle" : ""));
</script>

<template>
    <ListRow @click="emit('select')">
        <span :class="nameClass">{{ name }}</span>
        <span v-if="done" class="sr-only">, done</span>
        <template v-if="subtitle" #subtitle>
            <span class="tabular-nums" :class="subtitleClass">{{ subtitle }}</span>
        </template>
        <template v-if="badge || !menu" #trailing>
            <Badge v-if="badge" :tone="badge.tone" :class="menu ? '-mr-2' : ''">{{ badge.text }}</Badge>
            <span v-if="!menu" aria-hidden="true" class="-mr-2 flex size-touch items-center justify-center lg:size-row">
                <Check v-if="done" class="size-5 text-success" />
                <ChevronRight v-else class="size-5 text-fg-subtle" />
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
