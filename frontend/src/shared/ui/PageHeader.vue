<script setup lang="ts">
import { MoreVertical } from "lucide-vue-next";
import { computed, inject, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { useRouter, type RouteLocationRaw } from "vue-router";
import Button from "./Button.vue";
import IconButton from "./IconButton.vue";
import Menu from "./Menu.vue";
import { pageLeadingKey } from "./pageLeading";

export type PageLink = { name: string; to?: RouteLocationRaw; onClick?: () => void };

const props = withDefaults(
    defineProps<{
        title: string;
        links?: PageLink[];
        /** Always keep the links in the ⋯ menu, even when they would fit. */
        linksMenu?: boolean;
        /** With linksMenu: how many of the first links stay in the bar. */
        pinnedLinks?: number;
        /** No line under the header, for a page that opens with a picture. */
        borderless?: boolean;
    }>(),
    { links: () => [] },
);

const router = useRouter();
const titleClass = "m-0 truncate text-lg font-semibold tracking-tight text-fg lg:text-xl";
const leading = inject(pageLeadingKey, null);

const GAP = 16;
const LINK_GAP = 4;
const OVERFLOW_BTN_WIDTH = 44;

const rootRef = ref<HTMLElement | null>(null);
const titleRef = ref<HTMLElement | null>(null);
const actionsRef = ref<HTMLElement | null>(null);
const leadingRef = ref<HTMLElement | null>(null);
const measureRef = ref<HTMLElement | null>(null);
const visibleCount = ref(props.links.length);

const visibleLinks = computed(() => props.links.slice(0, visibleCount.value));
const overflowLinks = computed(() => props.links.slice(visibleCount.value));
const menuItems = computed(() => overflowLinks.value.map((l, i) => ({ key: String(i), label: l.name })));

function updateVisibleCount() {
    const total = props.links.length;
    const root = rootRef.value;
    if (props.linksMenu) {
        visibleCount.value = Math.min(props.pinnedLinks ?? 0, total);
        return;
    }
    if (!root || !measureRef.value || total === 0) {
        visibleCount.value = total;
        return;
    }
    const widths = Array.from(measureRef.value.children, (n) => n.getBoundingClientRect().width);
    const title = titleRef.value;
    const titleWidth = title ? title.scrollWidth + GAP * 2 : 0;
    const actionsWidth = actionsRef.value ? actionsRef.value.getBoundingClientRect().width + GAP : 0;
    const leadingWidth = leadingRef.value?.offsetParent ? leadingRef.value.getBoundingClientRect().width : 0;
    const available = root.clientWidth - leadingWidth - titleWidth - actionsWidth;
    let next = 0;
    for (let visible = total; visible >= 0; visible--) {
        let required = widths.slice(0, visible).reduce((a, b) => a + b, 0) + LINK_GAP * Math.max(0, visible - 1);
        if (visible < total) required += GAP / 2 + OVERFLOW_BTN_WIDTH;
        if (required <= available) {
            next = visible;
            break;
        }
    }
    visibleCount.value = next;
}

function onOverflowSelect(key: string) {
    const link = overflowLinks.value[Number(key)];
    if (!link) return;
    if (link.to) void router.push(link.to);
    else link.onClick?.();
}

let observer: ResizeObserver | null = null;
watch([() => props.links, () => props.linksMenu, () => props.pinnedLinks], () => void nextTick(updateVisibleCount), { deep: true });
onMounted(() => {
    observer = new ResizeObserver(updateVisibleCount);
    if (rootRef.value) observer.observe(rootRef.value);
    void nextTick(updateVisibleCount);
});
onUnmounted(() => observer?.disconnect());
</script>

<template>
    <header ref="rootRef" class="flex min-w-0 items-center gap-1 max-lg:pt-2 lg:gap-4" :class="{ 'border-b border-line pb-3': !borderless }">
        <div v-if="leading" ref="leadingRef" class="lg:hidden"><component :is="leading" /></div>
        <div class="flex min-w-0 flex-1 flex-col gap-0.5">
            <div v-if="$slots.heading" ref="titleRef" class="flex max-w-full min-w-0 items-center gap-1 self-start">
                <slot name="heading" :title-class="titleClass" />
            </div>
            <h1 v-else ref="titleRef" class="m-0 max-w-full self-start" :class="titleClass">{{ title }}</h1>
            <p v-if="$slots.meta" class="m-0 text-sm text-fg-muted"><slot name="meta" /></p>
        </div>
        <div v-if="links.length" class="flex shrink-0 items-center gap-2 max-lg:ml-3">
            <div ref="measureRef" class="pointer-events-none fixed top-0 -left-[9999px] flex items-center gap-1" aria-hidden="true">
                <Button v-for="link in links" :key="link.name" variant="ghost" size="sm" tabindex="-1">{{ link.name }}</Button>
            </div>
            <nav v-if="visibleLinks.length" aria-label="Page actions" class="flex min-w-0 items-center gap-1">
                <template v-for="link in visibleLinks" :key="link.name">
                    <Button v-if="link.to" variant="ghost" size="sm" :to="link.to">{{ link.name }}</Button>
                    <Button v-else variant="ghost" size="sm" @click="link.onClick?.()">{{ link.name }}</Button>
                </template>
            </nav>
            <Menu v-if="overflowLinks.length" :items="menuItems" @select="onOverflowSelect">
                <IconButton label="More options" size="sm"><MoreVertical /></IconButton>
            </Menu>
        </div>
        <div v-if="$slots.actions" ref="actionsRef" class="flex shrink-0 items-center gap-2 max-lg:ml-3"><slot name="actions" /></div>
    </header>
</template>
