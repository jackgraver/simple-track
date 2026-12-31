<script setup lang="ts">
// A row whose own rows open beside it, as a panel joined to the menu's edge. There is no room beside
// a menu on a phone: there the row only sets `open`, and the `MenuPages` around the menu slides to them.
import { ChevronRight } from "lucide-vue-next";
import { DropdownMenuPortal, DropdownMenuSub, DropdownMenuSubContent } from "reka-ui";
import MenuAction from "./MenuAction.vue";
import { useIsDesktop } from "./useIsDesktop";

defineProps<{
    label: string;
    /** Short text before the chevron ("4 plans"). */
    note?: string;
}>();
const open = defineModel<boolean>("open", { default: false });
const isDesktop = useIsDesktop();

function openPage(e: Event) {
    e.preventDefault();
    open.value = true;
}
</script>

<template>
    <DropdownMenuSub v-if="isDesktop" v-model:open="open">
        <MenuAction sub-trigger>
            {{ label }}
            <template #trailing>
                <span class="flex items-center gap-2">{{ note }}<ChevronRight aria-hidden="true" class="size-4" /></span>
            </template>
        </MenuAction>
        <DropdownMenuPortal>
            <!-- The offsets cancel the menu's padding and border, so the edges meet and the first row lines up. -->
            <DropdownMenuSubContent
                :side-offset="4"
                :align-offset="-5"
                :collision-padding="8"
                class="z-popover max-h-(--reka-dropdown-menu-content-available-height) min-w-48 overflow-y-auto rounded-card border border-line bg-surface p-1 shadow-raised data-[side=left]:rounded-r-none data-[side=right]:rounded-l-none"
            >
                <slot />
            </DropdownMenuSubContent>
        </DropdownMenuPortal>
    </DropdownMenuSub>
    <MenuAction v-else aria-haspopup="menu" :aria-expanded="open" @select="openPage" @keydown.right="openPage">
        {{ label }}
        <template #trailing>
            <span class="flex items-center gap-2">{{ note }}<ChevronRight aria-hidden="true" class="size-4" /></span>
        </template>
    </MenuAction>
</template>
