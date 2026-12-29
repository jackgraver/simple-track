<script setup lang="ts">
import PageHeader, { type PageLink } from "./PageHeader.vue";

withDefaults(defineProps<{ title?: string; links?: PageLink[]; linksMenu?: boolean; pinnedLinks?: number; borderless?: boolean }>(), { links: () => [] });
</script>

<template>
    <div class="mx-auto flex w-full min-w-0 flex-col lg:pt-4" :class="borderless ? 'gap-4' : 'gap-6'">
        <PageHeader v-if="title" :title="title" :links="links" :links-menu="linksMenu" :pinned-links="pinnedLinks" :borderless="borderless">
            <template v-if="$slots.heading" #heading="h"><slot name="heading" v-bind="h" /></template>
            <template v-if="$slots.meta" #meta><slot name="meta" /></template>
            <template v-if="$slots.actions" #actions><slot name="actions" /></template>
        </PageHeader>
        <slot />
    </div>
</template>
