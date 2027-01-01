<script setup lang="ts">
import { ChevronRight } from "lucide-vue-next";
import { useId } from "vue";
import Collapse from "./Collapse.vue";

/** `flush`: the content spans the full width, for forms, instead of lining up with the summary text. */
defineProps<{ summary: string; flush?: boolean }>();
const open = defineModel<boolean>("open", { default: false });
const id = useId();
</script>

<template>
    <div class="text-sm text-fg-muted">
        <button
            type="button"
            :aria-expanded="open"
            :aria-controls="id"
            class="flex min-h-touch w-full cursor-pointer items-center gap-1 rounded-control text-left text-fg-muted select-none hover:text-fg focus-visible:outline-2 focus-visible:outline-accent lg:min-h-0"
            @click="open = !open"
        >
            <ChevronRight
                aria-hidden="true"
                class="size-4 shrink-0 transition-transform duration-250 ease-out motion-reduce:transition-none"
                :class="open ? 'rotate-90' : ''"
            />
            {{ summary }}
        </button>
        <!-- The scroll margins keep the summary in view and clear a form's pinned footer. The 4px
             inset keeps Collapse from clipping focus rings. -->
        <Collapse :id="id" :open="open" follow class="-mx-1 scroll-mt-12 scroll-mb-20">
            <div class="px-1 pb-1" :class="flush ? 'pt-1 lg:pt-3' : 'pt-1'">
                <div :class="flush ? '' : 'pl-5'"><slot /></div>
            </div>
        </Collapse>
    </div>
</template>
