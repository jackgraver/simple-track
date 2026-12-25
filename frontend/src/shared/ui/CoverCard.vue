<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, type RouteLocationRaw } from "vue-router";

const props = withDefaults(
    defineProps<{
        title: string;
        /** Blank keeps the line's height, so cards in a grid stay level. */
        subtitle?: string;
        /** Without it the card is not a link (a preview). */
        to?: RouteLocationRaw;
        aspect?: "poster" | "square";
        selected?: boolean;
        /** Being dragged: the cover casts a shadow. */
        lifted?: boolean;
        actionsAt?: "top" | "bottom";
        /** Show the actions slot only on hover or focus. */
        actionsOnHover?: boolean;
    }>(),
    { aspect: "poster", actionsAt: "top" },
);

const aspectClass = computed(() => ({ poster: "aspect-[2/3]", square: "aspect-square" })[props.aspect]);
</script>

<template>
    <div class="group/card relative flex flex-col rounded-card">
        <component
            :is="to ? RouterLink : 'div'"
            :to="to"
            :draggable="to ? 'false' : undefined"
            :aria-current="selected ? 'true' : undefined"
            class="flex flex-col gap-2 rounded-card no-underline"
            :class="to ? 'group/link focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent' : ''"
        >
            <div
                class="relative overflow-hidden rounded-card border bg-surface-2"
                :class="[aspectClass, selected ? 'border-accent ring-2 ring-accent' : 'border-line', { 'shadow-overlay': lifted }]"
            >
                <div class="h-full w-full transition group-hover/link:scale-[1.02]"><slot name="cover" /></div>
                <slot name="badges" />
            </div>
            <div class="min-w-0">
                <p class="m-0 truncate text-sm font-medium text-fg">{{ title }}</p>
                <p class="m-0 truncate text-xs text-fg-muted">{{ subtitle?.trim() || "\u00a0" }}</p>
                <slot name="details" />
            </div>
        </component>
        <div v-if="$slots.footer" class="mt-2"><slot name="footer" /></div>
        <!-- Siblings of the link, not inside it: no buttons inside a link. -->
        <div
            v-if="$slots.actions"
            class="pointer-events-none absolute inset-x-0 top-0 flex justify-end p-1.5"
            :class="[aspectClass, actionsAt === 'top' ? 'items-start' : 'items-end']"
        >
            <div
                class="pointer-events-auto transition-opacity duration-150"
                :class="actionsOnHover ? 'opacity-0 group-hover/card:opacity-100 focus-within:opacity-100' : ''"
            >
                <slot name="actions" />
            </div>
        </div>
    </div>
</template>
