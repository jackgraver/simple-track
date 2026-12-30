<script setup lang="ts">
// For a radio row, links or a header, compose DropdownMenu directly.
import { computed, type Component } from "vue";
import { DropdownMenuGroup } from "reka-ui";
import DropdownMenu from "./DropdownMenu.vue";
import MenuAction from "./MenuAction.vue";
import MenuLabel from "./MenuLabel.vue";
import MenuSeparator from "./MenuSeparator.vue";

export type MenuItem = {
    /** Passed to `select`, so unique across the whole menu, not just its group. */
    key: string;
    label: string;
    icon?: Component;
    tone?: "neutral" | "danger";
    disabled?: boolean;
};

/** Groups are separated by a line. One with no items is left out, label and all. */
export type MenuItemGroup = { label?: string; items: MenuItem[] };

const props = defineProps<{ items: MenuItem[] | MenuItemGroup[]; align?: "start" | "center" | "end" }>();
const emit = defineEmits<{ select: [key: string] }>();

const isGrouped = (items: MenuItem[] | MenuItemGroup[]): items is MenuItemGroup[] =>
    items.some((entry) => "items" in entry);

const groups = computed<MenuItemGroup[]>(() =>
    (isGrouped(props.items) ? props.items : [{ items: props.items }]).filter((group) => group.items.length > 0),
);
</script>

<template>
    <DropdownMenu :align="align ?? 'end'">
        <template #trigger><slot /></template>
        <template v-for="(group, index) in groups" :key="index">
            <MenuSeparator v-if="index > 0" />
            <!-- Reka's group always points aria-labelledby at a MenuLabel, so an unlabelled one is a plain div. -->
            <component :is="group.label ? DropdownMenuGroup : 'div'">
                <MenuLabel v-if="group.label">{{ group.label }}</MenuLabel>
                <MenuAction
                    v-for="item in group.items"
                    :key="item.key"
                    :icon="item.icon"
                    :tone="item.tone"
                    :disabled="item.disabled"
                    @select="emit('select', item.key)"
                >
                    {{ item.label }}
                </MenuAction>
            </component>
        </template>
    </DropdownMenu>
</template>
