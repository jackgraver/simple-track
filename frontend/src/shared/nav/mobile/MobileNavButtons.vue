<script setup lang="ts">
import { ChevronLeft, Menu } from "lucide-vue-next";
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { IconButton } from "~/shared/ui";
import { activeItem, isNavRoot, itemLocation } from "../nav";
import { useNavDrawer } from "./useNavDrawer";

const route = useRoute();
const router = useRouter();

const showBack = computed(() => !isNavRoot(route));
const { openDrawer } = useNavDrawer();

function goBack() {
    // Pages with a fixed logical parent skip history, so Back can't loop between two pages.
    const parent = route.meta.backTo;
    if (parent) {
        const offset = route.query.offset;
        void router.push({
            name: parent,
            query: typeof offset === "string" && offset !== "" ? { offset } : {},
        });
        return;
    }
    // Prefer real history (keeps scroll/state); fall back to the section's
    // nav entry when the page was opened directly (e.g. PWA cold start).
    if (window.history.state?.back) {
        router.back();
        return;
    }
    const current = activeItem(route);
    if (current && current.item.to !== route.name) {
        void router.push(itemLocation(current.item, route));
    } else {
        void router.push("/");
    }
}
</script>

<template>
    <div class="flex shrink-0 items-center gap-1">
        <IconButton label="Open menu" class="-ml-2" @click="openDrawer"><Menu /></IconButton>
        <IconButton v-if="showBack" label="Back" @click="goBack"><ChevronLeft /></IconButton>
    </div>
</template>
