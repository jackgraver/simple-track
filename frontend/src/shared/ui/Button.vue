<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, type RouteLocationRaw } from "vue-router";
import ButtonContent from "./button/ButtonContent.vue";
import { useButtonPhase } from "./useButtonPhase";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger" | "danger-solid";

const props = withDefaults(
    defineProps<{
        variant?: ButtonVariant;
        size?: "sm" | "md" | "lg";
        /** Inert at once; the spinner shows only if it lasts (`useButtonPhase`). Don't swap the label for "Saving…". */
        loading?: boolean;
        /** The action just succeeded: a success tint and a check, inert. Hold it briefly, then move on. */
        done?: boolean;
        /** Label while `done` ("Saved"). Pass it here, not in the slot, so it changes together with the check. */
        doneLabel?: string;
        /** `done` tints only the check, for a secondary control whose result shows elsewhere. */
        quietDone?: boolean;
        disabled?: boolean;
        block?: boolean;
        /** Below `sm`, only `#icon-left` shows; the label stays as the accessible name. Needs `loading` or `done`. */
        compactLabel?: boolean;
        to?: RouteLocationRaw;
        type?: "button" | "submit" | "reset";
    }>(),
    { variant: "secondary", size: "md", type: "button", loading: undefined, done: undefined },
);

const base =
    "inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-control border font-medium whitespace-nowrap transition-colors duration-100 select-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent";

const variants: Record<ButtonVariant, [rest: string, interactive: string]> = {
    primary: ["border-transparent bg-primary text-on-primary", "hover:opacity-90 active:opacity-80"],
    secondary: ["border-line bg-surface-2 text-fg", "hover:bg-surface-3 active:bg-line"],
    ghost: ["border-transparent bg-transparent text-fg-muted", "hover:bg-surface-3 hover:text-fg active:bg-line"],
    danger: ["border-transparent bg-danger-soft text-danger", "hover:bg-danger/25 active:bg-danger/35"],
    // text-fg-inverse, not on-solid: white on the dark-theme danger fill is under 4.5:1.
    "danger-solid": ["border-transparent bg-danger text-fg-inverse", "hover:opacity-90 active:opacity-80"],
};

// 44px on mobile everywhere; compact from lg (PRINCIPLES §2).
const sizes = {
    sm: "min-h-touch px-3 text-sm lg:min-h-control-sm",
    md: "min-h-touch px-4 text-base lg:min-h-row lg:text-sm",
    lg: "min-h-14 px-6 text-base lg:min-h-touch",
} as const;

const phase = useButtonPhase(() => !!props.loading, () => !!props.done);
// A button that is never given either keeps its plain markup.
const stateful = computed(() => props.loading !== undefined || props.done !== undefined);
const busy = computed(() => props.loading || phase.value === "pending");
const settled = computed(() => !busy.value && !props.done && phase.value === "idle");
const inert = computed(() => props.disabled || !settled.value);
const dimmed = computed(() => props.disabled && settled.value);
const classes = computed(() => [
    base,
    phase.value === "done" && !props.quietDone ? "border-transparent bg-success-soft text-success" : variants[props.variant][0],
    props.disabled || phase.value !== "idle" ? "" : variants[props.variant][1],
    sizes[props.size],
    props.block ? "w-full" : "",
    dimmed.value ? "cursor-not-allowed opacity-50" : "",
    phase.value === "pending" ? "cursor-progress" : "",
    stateful.value ? "overflow-clip" : "",
]);
</script>

<template>
    <RouterLink
        v-if="to && !inert"
        :to="to"
        :class="[classes, 'no-underline']"
    >
        <slot name="icon-left" />
        <slot />
        <slot name="icon-right" />
    </RouterLink>
    <button
        v-else
        :type="type"
        :disabled="disabled"
        :aria-busy="busy || undefined"
        :aria-disabled="!settled || undefined"
        :class="classes"
        @click="(e) => inert && e.preventDefault()"
    >
        <ButtonContent v-if="stateful" :phase :done-label :compact-label>
            <template v-if="$slots['icon-left']" #icon-left><slot name="icon-left" /></template>
            <slot />
        </ButtonContent>
        <template v-else>
            <slot name="icon-left" />
            <slot />
        </template>
        <slot name="icon-right" />
    </button>
</template>
