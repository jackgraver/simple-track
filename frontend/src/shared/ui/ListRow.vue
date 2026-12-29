<script setup lang="ts">
import { computed, useAttrs, useSlots } from "vue";
import { RouterLink } from "vue-router";
import { usePendingSaveState } from "./usePendingSaveState";

defineOptions({ inheritAttrs: false });
const props = defineProps<{
    to?: string;
    selected?: boolean;
    flush?: boolean;
    pending?: boolean;
    disabled?: boolean;
    error?: boolean;
    /** Just added or changed: tints the row for as long as it is true (see `useSavedFlash`). */
    saved?: boolean;
    /** Hover and selection draw a rounded block inset from the list's edges, not a full-width band. */
    inset?: boolean;
    /** No rounded top/bottom corners: the list doesn't start or end at a card edge (a card header sits above it). */
    square?: boolean;
}>();
const attrs = useAttrs();
const slots = useSlots();
const highlightRowOnly = computed(() => props.inset || !!slots.below || !!slots.seam);

// Optimistic rows are `pending` until the server confirms. Only show that once it has been slow
// (a fast save would just flicker), and confirm a visibly slow save with a brief green fade.
const { saving, justSaved } = usePendingSaveState(() => !!props.pending, { failed: () => !!props.error });

// RouterLink for `to`, <button> when a click handler is attached, otherwise a plain <div>.
// Actions (desktop hover) sit beside the main element, never inside it, so buttons never nest.
const clickable = computed(() => !!attrs.onClick);
const main = computed(() => (props.to && !props.disabled ? RouterLink : clickable.value ? "button" : "div"));
const interactive = computed(() => !props.disabled && (!!props.to || clickable.value));
</script>

<template>
    <li
        class="group relative flex flex-wrap items-center"
        :class="[
            saving ? 'opacity-60' : '',
            disabled ? 'opacity-50' : '',
            error ? 'ring-1 ring-inset ring-danger' : '',
            square ? '' : 'first:rounded-t-card last:rounded-b-card',
            selected && !highlightRowOnly ? 'bg-surface-2' : '',
            interactive && !highlightRowOnly ? 'transition-colors duration-100 hover:bg-surface-3 active:bg-surface-3' : '',
        ]"
        :aria-busy="pending || undefined"
        :aria-disabled="disabled || undefined"
    >
        <!-- Before the main element, at every width: a control (a tick, a checkbox) that must not nest in a clickable row. -->
        <div v-if="$slots.start" class="flex shrink-0 items-center pl-1 lg:pl-2"><slot name="start" /></div>
        <component
            :is="main"
            v-bind="{ ...attrs, ...(main === RouterLink ? { to } : {}), ...(main === 'button' ? { type: 'button', disabled } : {}) }"
            :aria-current="selected ? 'true' : undefined"
            class="flex min-h-touch min-w-0 flex-1 items-center gap-3 py-2 text-left text-base text-fg no-underline lg:min-h-row lg:text-sm"
            :class="[
                inset ? 'mx-3 my-0.5 rounded-control px-2 lg:mx-4' : flush ? 'px-2' : 'px-3 lg:px-4',
                interactive
                    ? 'cursor-pointer focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent'
                    : '',
                highlightRowOnly && !inset && !square ? 'group-first:rounded-t-card' : '',
                highlightRowOnly && selected ? 'bg-surface-2' : '',
                highlightRowOnly && interactive ? 'transition-colors duration-100 hover:bg-surface-3 active:bg-surface-3' : '',
                disabled ? 'cursor-not-allowed' : '',
            ]"
        >
            <span v-if="$slots.leading" class="flex shrink-0 items-center text-fg-muted"><slot name="leading" /></span>
            <span class="flex min-w-0 flex-1 flex-col">
                <span class="truncate"><slot /></span>
                <span v-if="$slots.subtitle" class="truncate text-xs text-fg-muted"><slot name="subtitle" /></span>
            </span>
            <span v-if="$slots.trailing" class="flex shrink-0 items-center gap-2 text-sm text-fg-muted tabular-nums">
                <slot name="trailing" />
            </span>
        </component>
        <span v-if="saving" aria-hidden="true" class="pointer-events-none absolute inset-x-0 bottom-0 h-0.5 overflow-hidden">
            <span class="block h-full w-1/3 animate-row-loading bg-accent motion-reduce:animate-none"></span>
        </span>
        <Transition leave-active-class="transition-opacity duration-250 ease-out" leave-to-class="opacity-0">
            <span v-if="justSaved" aria-hidden="true" class="pointer-events-none absolute inset-x-0 bottom-0 h-0.5 bg-success"></span>
        </Transition>
        <Transition leave-active-class="transition-opacity duration-250 ease-out" leave-to-class="opacity-0">
            <span
                v-if="saved"
                aria-hidden="true"
                class="pointer-events-none absolute inset-0 bg-success-soft"
                :class="square ? '' : 'group-first:rounded-t-card group-last:rounded-b-card'"
            ></span>
        </Transition>
        <!-- Always visible, at every width: a sibling of the main element so a clickable row can hold a
             44px IconButton or a Menu trigger without nesting buttons. -->
        <div v-if="$slots.end" class="flex shrink-0 items-center gap-1 pr-1 lg:pr-2"><slot name="end" /></div>
        <!-- Full-width detail under the row (e.g. an expanded peek). While it shows, hover and selection
             mark only the row itself, not the detail. -->
        <div v-if="$slots.below" class="w-full basis-full px-2 pb-2"><slot name="below" /></div>
        <!-- Full-width line under the row (and its detail), for a list that separates rows with its own content. -->
        <div v-if="$slots.seam" class="w-full basis-full px-3 lg:px-4"><slot name="seam" /></div>
        <!-- Desktop only; on mobile the trailing slot holds an IconButton that opens a sheet or menu. -->
        <div
            v-if="$slots.actions"
            class="hidden shrink-0 items-center gap-1 pr-3 opacity-0 transition-opacity duration-100 group-focus-within:opacity-100 group-hover:opacity-100 lg:flex"
        >
            <slot name="actions" />
        </div>
    </li>
</template>
