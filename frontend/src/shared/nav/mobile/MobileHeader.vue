<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { activeItem } from "../nav";
import MobileNavButtons from "./MobileNavButtons.vue";

const route = useRoute();

const title = computed(
    () => route.meta.breadcrumb ?? activeItem(route)?.item.label ?? "simpletrack",
);
</script>

<template>
    <!-- Only for pages without a Page header; those put these buttons in their own header row. -->
    <header class="flex min-h-touch items-center gap-1 pt-2 pb-3">
        <MobileNavButtons />
        <h1 class="m-0 min-w-0 flex-1 truncate text-lg font-semibold tracking-tight text-fg">
            {{ title }}
        </h1>
    </header>
</template>
