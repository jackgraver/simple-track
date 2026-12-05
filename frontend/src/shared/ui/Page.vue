<script setup lang="ts">
import PageHeader, { type PageLink } from "./PageHeader.vue";
import { usePageTitle } from "./pageTitle";

// The frame of a page: an optional header (title, meta, quick links, actions) above a `gap-6` column.
// Width is the caller's (`class="max-w-3xl"`); the top padding comes from App.vue.
const props = withDefaults(defineProps<{ title?: string; links?: PageLink[] }>(), { links: () => [] });
usePageTitle(() => props.title);
</script>

<template>
    <div class="mx-auto flex w-full min-w-0 flex-col gap-6">
        <PageHeader v-if="title" :title="title" :links="links">
            <template v-if="$slots.meta" #meta><slot name="meta" /></template>
            <template v-if="$slots.actions" #actions><slot name="actions" /></template>
        </PageHeader>
        <slot />
    </div>
</template>
