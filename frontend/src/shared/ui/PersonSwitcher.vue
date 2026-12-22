<script setup lang="ts">
import { computed } from "vue";
import { ChevronDown } from "lucide-vue-next";
import Avatar from "./Avatar.vue";
import DropdownMenu from "./DropdownMenu.vue";
import MenuAction from "./MenuAction.vue";
import MenuLabel from "./MenuLabel.vue";

/** `id: null` is the signed-in user; list them first. */
export type SwitcherPerson = { id: number | null; name: string; color?: string | null };

const props = defineProps<{
    people: SwitcherPerson[];
    /** What is being switched, e.g. "diet": the menu reads "Whose diet". */
    subject: string;
}>();
const model = defineModel<number | null>({ required: true });

const current = computed(() => props.people.find((p) => p.id === model.value) ?? props.people[0]);
const isOwn = computed(() => (current.value?.id ?? null) === null);
const triggerLabel = computed(() =>
    isOwn.value ? `Showing your ${props.subject}. Switch person` : `Showing ${current.value?.name}’s ${props.subject}. Switch person`,
);
const nameOf = (p: SwitcherPerson) => (p.id === null ? "You" : p.name);
</script>

<template>
    <DropdownMenu shape="chip" align="end" :trigger-label="triggerLabel" :active="!isOwn">
        <template #trigger-content>
            <Avatar :name="current?.name ?? ''" :color="current?.color" size="sm" />
            <span v-if="!isOwn" class="max-w-28 truncate text-sm font-medium">{{ current?.name }}</span>
            <ChevronDown aria-hidden="true" class="size-4 shrink-0 text-fg-muted" />
        </template>
        <MenuLabel>Whose {{ subject }}</MenuLabel>
        <MenuAction v-for="p in people" :key="p.id ?? 'you'" @select="model = p.id">
            <span class="flex min-w-0 items-center gap-3">
                <Avatar :name="p.name" :color="p.color" size="sm" />
                <span class="truncate">{{ nameOf(p) }}</span>
            </span>
            <template v-if="p.id === (current?.id ?? null)" #trailing>Showing</template>
        </MenuAction>
    </DropdownMenu>
</template>
