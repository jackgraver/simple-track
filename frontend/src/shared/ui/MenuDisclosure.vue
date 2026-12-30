<script setup lang="ts">
// More rows behind one row: the menu grows in place instead of opening a submenu or a dialog.
import type { Component } from "vue";
import { ChevronDown } from "lucide-vue-next";
import Collapse from "./Collapse.vue";
import MenuAction from "./MenuAction.vue";

defineProps<{
    label: string;
    icon?: Component;
    /** Short text before the chevron ("4 plans"). */
    note?: string;
    /** Inside another MenuDisclosure, whose row is the one that stays in view. */
    nested?: boolean;
    /** Keeps the rows closed, with a spinner on this one, until they can be shown. */
    loading?: boolean;
}>();
const open = defineModel<boolean>("open", { default: false });

function toggle(e: Event) {
    e.preventDefault();
    open.value = !open.value;
}
</script>

<template>
    <div>
        <!-- Stays in view above a long list, so it can always be closed. -->
        <div :class="nested ? '' : 'sticky -top-1 z-10 bg-surface'">
            <MenuAction :icon="icon" :loading="open && loading" :aria-expanded="open" @select="toggle">
                {{ label }}
                <template #trailing>
                    <span class="flex items-center gap-2">
                        {{ note }}
                        <ChevronDown
                            aria-hidden="true"
                            class="size-4 transition-transform duration-250 ease-out motion-reduce:transition-none"
                            :class="open ? 'rotate-180' : ''"
                        />
                    </span>
                </template>
            </MenuAction>
        </div>
        <!-- The margins keep the rows above in view, and clear a sticky footer when the menu sets its height. -->
        <Collapse
            :open="open && !loading"
            follow
            class="scroll-mb-(--menu-footer-height)"
            :class="nested ? 'scroll-mt-22 lg:scroll-mt-20' : 'scroll-mt-11 lg:scroll-mt-10'"
        >
            <slot />
        </Collapse>
    </div>
</template>
