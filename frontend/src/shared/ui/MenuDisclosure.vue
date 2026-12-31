<script setup lang="ts">
// More rows behind one row: the menu grows in place instead of opening a submenu or a dialog.
import type { Component } from "vue";
import { ChevronDown } from "lucide-vue-next";
import Collapse from "./Collapse.vue";
import MenuAction from "./MenuAction.vue";

defineProps<{
    label: string;
    icon?: Component;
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
        <div class="sticky -top-1 z-10 bg-surface">
            <MenuAction :icon="icon" :loading="open && loading" :aria-expanded="open" @select="toggle">
                {{ label }}
                <template #trailing>
                    <ChevronDown
                        aria-hidden="true"
                        class="size-4 transition-transform duration-250 ease-out motion-reduce:transition-none"
                        :class="open ? 'rotate-180' : ''"
                    />
                </template>
            </MenuAction>
        </div>
        <!-- The margins keep this row in view, and clear a sticky footer when the menu sets its height. -->
        <Collapse
            :open="open && !loading"
            follow
            class="scroll-mt-11 scroll-mb-(--menu-footer-height) lg:scroll-mt-10"
        >
            <slot />
        </Collapse>
    </div>
</template>
