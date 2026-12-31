<script setup lang="ts">
// A row whose own rows open as a second column of the menu, which stays until another row's replaces
// it (so bind `open` when there are several). There is no room beside a menu on a phone: there the row only sets `open`, and the `MenuPages` around the menu slides to them.
import { onBeforeUnmount, onMounted, ref, shallowRef } from "vue";
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import { DropdownMenuPortal, DropdownMenuSub, DropdownMenuSubContent } from "reka-ui";
import MenuAction from "./MenuAction.vue";
import MenuLabel from "./MenuLabel.vue";
import { useIsDesktop } from "./useIsDesktop";

defineProps<{
    label: string;
    /** Short text before the chevron ("4 plans"). */
    note?: string;
}>();
const open = defineModel<boolean>("open", { default: false });
const isDesktop = useIsDesktop();

const EDGE_GAP = 8;
/** `w-56` */
const COLUMN_WIDTH = 224;
const row = ref<InstanceType<typeof MenuAction> | null>(null);
const menu = shallowRef<HTMLElement>();
/** Where Reka will put the column, known up front so the chevron points at it. */
const side = ref<"left" | "right">("right");
onMounted(() => {
    const el: unknown = row.value?.$el;
    if (!(el instanceof HTMLElement)) return;
    menu.value = el.closest<HTMLElement>("[role=menu]") ?? undefined;
    const right = menu.value?.getBoundingClientRect().right ?? 0;
    side.value = right + COLUMN_WIDTH + EDGE_GAP > window.innerWidth ? "left" : "right";
});

// Reka also closes it when any other row is highlighted, which would flicker the column away on the
// way to one. Only the key that steps back out does.
let steppingOut = false;
function setOpen(on: boolean) {
    if (on || steppingOut) open.value = on;
    steppingOut = false;
}
onBeforeUnmount(() => {
    if (isDesktop.value) open.value = false;
});

function openPage(e: Event) {
    e.preventDefault();
    open.value = true;
}
</script>

<template>
    <DropdownMenuSub v-if="isDesktop" :open="open" @update:open="setOpen">
        <MenuAction ref="row" sub-trigger :grace-duration="500" :data-sub-side="open ? side : undefined">
            {{ label }}
            <template #trailing>
                <span class="flex items-center gap-2">
                    {{ note }}
                    <component :is="side === 'left' ? ChevronLeft : ChevronRight" aria-hidden="true" class="size-4" />
                </span>
            </template>
        </MenuAction>
        <DropdownMenuPortal>
            <!-- A second column of the menu: its height, one outline and one shadow around both. -->
            <DropdownMenuSubContent
                :reference="menu"
                :collision-padding="EDGE_GAP"
                class="z-popover h-(--reka-dropdown-menu-trigger-height) w-56 overflow-y-auto rounded-card border border-line bg-surface p-1 shadow-raised data-[side=left]:rounded-r-none data-[side=left]:border-r-0 data-[side=left]:[clip-path:inset(-2rem_0_-2rem_-2rem)] data-[side=right]:rounded-l-none data-[side=right]:border-l-0 data-[side=right]:[clip-path:inset(-2rem_-2rem_-2rem_0)]"
                @keydown.left.capture="steppingOut = true"
            >
                <MenuLabel>{{ label }}</MenuLabel>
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
