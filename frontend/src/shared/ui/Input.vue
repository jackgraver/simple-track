<script setup lang="ts">
import { computed } from "vue";
import { useField } from "./fieldContext";

const model = defineModel<string | number>({ required: true });

const props = withDefaults(
    defineProps<{
        type?: string;
        inputmode?: "text" | "decimal" | "numeric" | "email" | "tel" | "search" | "url";
        placeholder?: string;
        min?: number | string;
        /** Number inputs: defaults to "any" with a decimal inputmode, so the browser accepts fractions. */
        step?: number | string;
        size?: "md" | "sm";
        // `plain`: no box or fill, just the text (an inline add row). Focus shows as an underline.
        variant?: "field" | "plain";
        // Ghost completion: text drawn faded after what's typed. Accepting it (Tab, ArrowRight, a tap)
        // is up to the caller. Set to "" to show no ghost while keeping the same text layout. Not with a prefix slot.
        ghost?: string;
        invalid?: boolean;
        disabled?: boolean;
        readonly?: boolean;
        required?: boolean;
        autocomplete?: string;
        autocapitalize?: "off" | "none" | "on" | "sentences" | "words" | "characters";
        enterkeyhint?: "enter" | "done" | "go" | "next" | "previous" | "search" | "send";
        name?: string;
        ariaLabel?: string;
    }>(),
    { type: "text", size: "md", variant: "field" },
);

const field = useField();
const isNumeric = () => props.type === "number" || props.inputmode === "decimal" || props.inputmode === "numeric";
function onFocus(e: FocusEvent) {
    if (isNumeric()) (e.target as HTMLInputElement).select();
}

const stepAttr = computed(() => props.step ?? (props.type === "number" && props.inputmode === "decimal" ? "any" : undefined));

const hasGhost = computed(() => props.ghost !== undefined);

const control = computed(() =>
    [
        "min-w-0 flex-1 text-base outline-none placeholder:text-fg-subtle read-only:text-fg-muted lg:text-sm",
        // With a ghost the real text is transparent (the mirror draws it) and only the caret shows.
        hasGhost.value ? "text-transparent caret-fg" : "text-fg",
    ].join(" "),
);
</script>

<template>
    <div
        v-if="variant === 'plain'"
        class="flex min-w-0 flex-1 items-center gap-2"
        :class="[disabled ? 'cursor-not-allowed opacity-50' : '']"
    >
        <div class="relative flex min-w-0 flex-1 items-center">
            <span
                v-if="hasGhost"
                aria-hidden="true"
                class="pointer-events-none absolute inset-0 flex items-center overflow-hidden whitespace-pre text-base text-fg lg:text-sm"
            >{{ model }}<span class="text-fg-subtle">{{ ghost }}</span></span>
            <input
                :id="field?.id"
                v-model="model"
                :type="type"
                :inputmode="inputmode"
                :min="min"
                :step="stepAttr"
                :placeholder="placeholder"
                :disabled="disabled"
                :readonly="readonly"
                :required="required"
                :autocomplete="autocomplete"
                :autocapitalize="autocapitalize"
                :enterkeyhint="enterkeyhint"
                :name="name"
                :aria-label="ariaLabel"
                :aria-invalid="invalid || field?.invalid() || undefined"
                :aria-describedby="field?.describedBy()"
                :class="[control, isNumeric() ? 'tabular-nums' : '', disabled ? 'cursor-not-allowed' : '']"
                @focus="onFocus"
            />
        </div>
    </div>
    <div
        v-else
        class="flex items-center gap-2 rounded-control border bg-surface-2 px-3 transition-colors duration-150 focus-within:field-focus"
        :class="[
            props.size === 'sm' ? 'min-h-touch lg:min-h-control-sm' : 'min-h-touch lg:min-h-row',
            props.invalid || field?.invalid()
                ? 'border-danger outline-danger focus-within:border-danger'
                : 'border-line-strong outline-accent focus-within:border-accent',
            disabled ? 'cursor-not-allowed opacity-50' : '',
        ]"
    >
        <span v-if="$slots.prefix" class="shrink-0 text-sm text-fg-muted"><slot name="prefix" /></span>
        <div class="relative flex min-w-0 flex-1 items-center">
            <span
                v-if="hasGhost"
                aria-hidden="true"
                class="pointer-events-none absolute inset-0 flex items-center overflow-hidden whitespace-pre text-base text-fg lg:text-sm"
            >{{ model }}<span class="text-fg-subtle">{{ ghost }}</span></span>
            <input
                :id="field?.id"
                v-model="model"
                :type="type"
                :inputmode="inputmode"
                :min="min"
                :step="stepAttr"
                :placeholder="placeholder"
                :disabled="disabled"
                :readonly="readonly"
                :required="required"
                :autocomplete="autocomplete"
                :autocapitalize="autocapitalize"
                :enterkeyhint="enterkeyhint"
                :name="name"
                :aria-label="ariaLabel"
                :aria-invalid="invalid || field?.invalid() || undefined"
                :aria-describedby="field?.describedBy()"
                :class="[control, isNumeric() ? 'tabular-nums' : '', disabled ? 'cursor-not-allowed' : '']"
                @focus="onFocus"
            />
        </div>
        <span v-if="$slots.suffix" class="shrink-0 text-sm text-fg-muted"><slot name="suffix" /></span>
    </div>
</template>
