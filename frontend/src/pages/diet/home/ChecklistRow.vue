<script setup lang="ts">
import { computed, ref, useId } from "vue";
import { BookmarkPlus, Circle, CircleCheck, Dot, MoreVertical, SquarePen, Trash2 } from "lucide-vue-next";
import { isTempId } from "~/api/diet/cache";
import { Badge, IconButton, ListRow, Menu, type MenuItem } from "~/shared/ui";
import { macroLine, mealMacros } from "./dietDay";
import type { ChecklistRow } from "./dietToday";
import MealItemsList from "./MealItemsList.vue";

const props = defineProps<{
    row: ChecklistRow;
    isNext: boolean;
    /** What logging it would leave of the kcal target (planned, not logged). */
    after: string | null;
}>();

const emit = defineEmits<{ toggle: []; edit: []; delete: []; saveAsMeal: [] }>();

const open = ref(false);
const panelId = useId();
const subtitle = computed(() => macroLine(mealMacros(props.row.meal)));
const pending = computed(() => props.row.logged && isTempId(props.row.log.ID));
const tag = computed(() => (props.row.kind === "quick" ? "Quick log" : props.row.kind === "unplanned" ? "Unplanned" : null));

const menuItems = computed<MenuItem[]>(() =>
    props.row.logged
        ? [
              { key: "edit", label: "Edit", icon: SquarePen },
              ...(props.row.kind === "quick" ? [] : [{ key: "save", label: "Save as meal", icon: BookmarkPlus }]),
              { key: "delete", label: "Delete", icon: Trash2, tone: "danger" as const },
          ]
        : [{ key: "edit", label: "Edit and log", icon: SquarePen }],
);

function onMenu(key: string) {
    if (key === "edit") emit("edit");
    if (key === "save") emit("saveAsMeal");
    if (key === "delete") emit("delete");
}
</script>

<template>
    <ListRow
        :selected="isNext"
        :pending="pending"
        :aria-expanded="open"
        :aria-controls="panelId"
        @click="open = !open"
    >
        <template #start>
            <IconButton
                v-if="row.kind === 'planned'"
                :label="`${row.meal.name} eaten`"
                :aria-pressed="row.logged"
                @click="emit('toggle')"
            >
                <CircleCheck v-if="row.logged" class="text-success" />
                <Circle v-else class="text-fg-subtle" />
            </IconButton>
            <span v-else class="flex size-touch items-center justify-center text-fg-subtle lg:size-row" aria-hidden="true">
                <Dot class="size-6" />
            </span>
        </template>
        <span :class="row.logged ? 'text-fg-muted' : isNext ? 'font-semibold' : 'font-medium'">{{ row.meal.name }}</span>
        <template #subtitle>{{ subtitle }}</template>
        <template #trailing>
            <Badge v-if="tag">{{ tag }}</Badge>
            <span v-else-if="!row.logged && after" :class="isNext ? 'text-fg' : ''">{{ after }}</span>
        </template>
        <template #end>
            <Menu :items="menuItems" @select="onMenu">
                <IconButton :label="`More actions for ${row.meal.name}`"><MoreVertical /></IconButton>
            </Menu>
        </template>
    </ListRow>
    <li v-if="open" :id="panelId" class="bg-surface-2">
        <MealItemsList :meal="row.meal" />
    </li>
</template>
