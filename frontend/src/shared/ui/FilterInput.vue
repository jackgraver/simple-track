<script setup lang="ts">
// A text input that colours `key:value` filters as they're typed and suggests keys and values for the
// word at the caret. The <input> is real but its text is transparent: a mirror behind it draws the same
// text with colours, so nothing in the mirror may change a letter's width (no padding, no font weight).
import { ChevronRight, ListFilter, X } from "lucide-vue-next";
import { PopoverAnchor, PopoverContent, PopoverPortal, PopoverRoot } from "reka-ui";
import { computed, ref, shallowRef, useId, watch } from "vue";
import {
    browse,
    type Choice,
    filterText,
    type QueryFilter,
    type QueryToken,
    suggest,
    type Suggestions,
    tokenize,
    usableFilters,
} from "./filterQuery";
import IconButton from "./IconButton.vue";

const model = defineModel<string>({ required: true });
const props = defineProps<{
    filters: readonly QueryFilter[];
    ariaLabel?: string;
    placeholder?: string;
    disabled?: boolean;
}>();

const input = ref<HTMLInputElement | null>(null);
const field = ref<HTMLElement | null>(null);
const caret = ref(0);
const scrollLeft = ref(0);
const focused = ref(false);
/** Suggestions shown wherever the caret is, until the text changes. */
const held = shallowRef<Suggestions | null>(null);
const inFilterColumn = ref(false);
const activeIndex = ref(-1);
const listId = useId();

const tokens = computed(() => tokenize(model.value, props.filters));

const isFinished = (t: QueryToken) => t.end < model.value.length;
const unknown = computed(() => tokens.value.find((t) => t.filter && t.value && t.match === undefined && isFinished(t)));

const tones = {
    accent: "bg-accent-soft",
    warn: "bg-warn-soft",
    success: "bg-success-soft",
} as const;

// Below lg the buttons are as tall as the field: a clear border keeps their pressed background off its edge.
const buttonInset = "max-lg:border-3 max-lg:bg-clip-padding";

const segments = computed(() => {
    const out: { text: string; class?: string }[] = [];
    let at = 0;
    for (const t of tokens.value) {
        if (!t.filter) continue;
        const valueStart = t.start + t.filter.key.length + 1;
        out.push({ text: model.value.slice(at, t.start) });
        out.push({ text: model.value.slice(t.start, valueStart), class: "text-fg-muted" });
        out.push({
            text: model.value.slice(valueStart, t.end),
            class: t.match !== undefined ? tones[t.filter.tone] : t === unknown.value ? "text-danger underline" : undefined,
        });
        at = t.end;
    }
    out.push({ text: model.value.slice(at) });
    return out.filter((s) => s.text);
});

const suggestions = computed(() => held.value ?? suggest(model.value, caret.value, props.filters));
const open = computed(() => focused.value && !!suggestions.value);
const filterColumn = computed(() => (suggestions.value?.filter ? usableFilters(props.filters) : []));
const currentKey = computed(() => suggestions.value?.filter?.key);
const currentIndex = computed(() => filterColumn.value.findIndex((f) => f.key === currentKey.value));
const choices = computed(() => suggestions.value?.choices ?? []);

// Enter must still pick a search result after a plain word.
watch(suggestions, (s) => (activeIndex.value = s?.picksValue ? 0 : -1));
watch(open, (isOpen) => !isOpen && (inFilterColumn.value = false));
watch(model, (text) => {
    held.value = null;
    // The parent replaced the text, which puts the caret at its end.
    if (input.value && input.value.value !== text) caret.value = text.length;
});

const optionId = (column: "filter" | "value", index: number) => `${listId}-${column}-${index}`;
const activeId = computed(() => {
    if (!open.value) return undefined;
    if (inFilterColumn.value) return optionId("filter", currentIndex.value);
    return choices.value[activeIndex.value] ? optionId("value", activeIndex.value) : undefined;
});

function syncCaret() {
    const el = input.value;
    if (!el) return;
    caret.value = el.selectionStart ?? el.value.length;
    scrollLeft.value = el.scrollLeft;
}

function onInput() {
    model.value = input.value?.value ?? "";
    inFilterColumn.value = false;
    syncCaret();
}

function onInputClick() {
    const s = open.value ? suggestions.value : null;
    syncCaret();
    if (s?.filter && !suggestions.value) held.value = s;
}

/** The input is shorter than the field: a press beside it, or on a button, must not blur it. */
function onFieldMousedown(e: MouseEvent) {
    if (e.target === input.value) return;
    e.preventDefault();
    if (e.target instanceof Element && !e.target.closest("button")) input.value?.focus();
}

function setText(text: string, caretAt: number) {
    const el = input.value;
    if (!el) return;
    // Written to the element now, so the menu doesn't close for a moment while the caret is behind the text.
    el.value = text;
    el.focus();
    el.setSelectionRange(caretAt, caretAt);
    model.value = text;
    held.value = null;
    syncCaret();
}

function replaceToken(inserted: string) {
    const s = suggestions.value;
    if (!s) return;
    const before = model.value.slice(0, s.start);
    const gap = before && !/\s$/.test(before) ? " " : "";
    const after = model.value.slice(s.end);
    const text = before + gap + inserted;
    setText(text + (inserted.endsWith(" ") ? after.trimStart() : after), text.length);
}

const accept = (choice: Choice) => replaceToken(`${filterText(choice)} `);

/** Puts `key:` in the text, ready for a value to be typed or picked. */
function chooseFilter(filter: QueryFilter | undefined) {
    const s = suggestions.value;
    if (!s || !filter) return;
    const prefix = `${filter.key}:`;
    const isInText = model.value.slice(s.start, s.end).toLowerCase().startsWith(prefix);
    if (isInText) setText(model.value, s.start + prefix.length);
    else replaceToken(prefix);
}

function showValues(filter: QueryFilter | undefined) {
    chooseFilter(filter);
    inFilterColumn.value = false;
}

function browseFilters() {
    input.value?.focus();
    inFilterColumn.value = false;
    held.value = browse(model.value, props.filters);
}

const wrap = (index: number, length: number) => (index + length) % length;

function moveActive(step: 1 | -1) {
    if (inFilterColumn.value) {
        chooseFilter(filterColumn.value[wrap(currentIndex.value + step, filterColumn.value.length)]);
    } else if (choices.value.length) {
        const from = activeIndex.value === -1 && step === -1 ? 0 : activeIndex.value;
        activeIndex.value = wrap(from + step, choices.value.length);
    }
}

/** Left and Right switch columns, unless there's a typed value for them to move the caret in. */
function canSwitchColumn() {
    const s = suggestions.value;
    return !!s?.filter && !s.typedValue && (inFilterColumn.value || activeIndex.value >= 0);
}

function handleKey(e: KeyboardEvent): boolean {
    if (e.key === "Escape" && !e.isComposing && (model.value || open.value)) {
        setText("", 0);
        return true;
    }
    const s = suggestions.value;
    if (!open.value || !s) return false;
    const active = inFilterColumn.value ? undefined : choices.value[activeIndex.value];
    const isTab = e.key === "Tab" && !e.shiftKey;
    if (e.key === "ArrowDown") moveActive(1);
    else if (e.key === "ArrowUp") moveActive(-1);
    else if (e.key === "ArrowLeft" && canSwitchColumn()) inFilterColumn.value = true;
    else if (inFilterColumn.value && (isTab || e.key === "Enter" || e.key === "ArrowRight")) showValues(filterColumn.value[currentIndex.value]);
    else if (active && (isTab || e.key === "Enter")) accept(active);
    else if (isTab && s.filter && !s.picksValue) chooseFilter(s.filter);
    else if (isTab && choices.value[0]) accept(choices.value[0]);
    else return false;
    return true;
}

function onKeydown(e: KeyboardEvent) {
    if (!handleKey(e)) return;
    e.preventDefault();
    e.stopPropagation();
}

const optionClass =
    "flex min-h-touch cursor-pointer items-center gap-1 rounded-control px-3 text-base select-none hover:bg-surface-3 lg:min-h-row lg:text-sm";

function onBlur() {
    focused.value = false;
    held.value = null;
}
</script>

<template>
    <div class="flex flex-col gap-1">
        <div
            ref="field"
            class="flex min-h-touch items-center rounded-control border border-line-strong bg-surface-2 pl-3 lg:pr-0.75 outline-focus transition-colors duration-150 focus-within:border-focus focus-within:field-focus lg:min-h-row"
            :class="disabled ? 'cursor-not-allowed opacity-50' : 'cursor-text'"
            @mousedown="onFieldMousedown"
        >
            <div class="relative flex min-w-0 flex-1 items-center overflow-hidden text-base lg:text-sm">
                <span aria-hidden="true" class="pointer-events-none absolute inset-0 flex items-center">
                    <span class="whitespace-pre text-fg" :style="{ transform: `translateX(${-scrollLeft}px)` }"
                        ><span v-for="(s, i) in segments" :key="i" class="rounded-control-inner" :class="s.class">{{ s.text }}</span></span
                    >
                </span>
                <input
                    ref="input"
                    :value="model"
                    type="text"
                    role="combobox"
                    aria-autocomplete="list"
                    :aria-label="ariaLabel"
                    :aria-expanded="open"
                    :aria-controls="open ? listId : undefined"
                    :aria-activedescendant="activeId"
                    :placeholder="placeholder"
                    :disabled="disabled"
                    autocomplete="off"
                    autocapitalize="none"
                    spellcheck="false"
                    class="relative min-w-0 flex-1 bg-transparent text-transparent caret-fg outline-none placeholder:text-fg-subtle"
                    @input="onInput"
                    @keydown="onKeydown"
                    @keyup="syncCaret"
                    @click="onInputClick"
                    @scroll="syncCaret"
                    @focus="focused = true"
                    @blur="onBlur"
                />
            </div>
            <!-- Enter is stopped on the buttons: the parent listens for keydown and would pick a search result. -->
            <IconButton v-if="model" label="Clear search" size="sm" :class="buttonInset" :disabled="disabled" @keydown.enter.stop @click="setText('', 0)">
                <X class="size-4" />
            </IconButton>
            <IconButton label="Show filters" size="sm" :class="buttonInset" :disabled="disabled" @keydown.enter.stop @click="browseFilters">
                <ListFilter class="size-4" />
            </IconButton>
        </div>
        <p v-if="unknown" role="status" class="m-0 text-xs text-danger">
            Ignoring {{ unknown.raw }}: no such {{ unknown.filter?.key }} filter
        </p>
        <PopoverRoot :open="open">
            <PopoverAnchor :reference="field ?? undefined" as-child />
            <PopoverPortal>
                <PopoverContent
                    side="bottom"
                    align="start"
                    :side-offset="6"
                    :collision-padding="8"
                    aria-label="Suggestions"
                    class="z-popover w-(--reka-popover-trigger-width) rounded-card border border-line bg-surface shadow-raised"
                    @open-auto-focus.prevent
                    @close-auto-focus.prevent
                    @mousedown.prevent
                >
                    <div class="flex">
                        <ul
                            v-if="filterColumn.length"
                            role="listbox"
                            aria-label="Filters"
                            class="m-0 w-2/5 shrink-0 list-none border-r border-line p-1"
                        >
                            <li
                                v-for="(f, i) in filterColumn"
                                :id="optionId('filter', i)"
                                :key="f.key"
                                role="option"
                                :aria-selected="i === currentIndex"
                                :class="[optionClass, i !== currentIndex ? 'text-fg-muted' : inFilterColumn ? 'bg-surface-3 text-fg' : 'bg-surface-2 text-fg']"
                                @click="showValues(f)"
                            >
                                <span class="min-w-0 flex-1 truncate">{{ f.label }}</span>
                                <ChevronRight v-if="i === currentIndex" aria-hidden="true" class="size-4 shrink-0 text-fg-muted" />
                            </li>
                        </ul>
                        <ul :id="listId" role="listbox" aria-label="Suggestions" class="m-0 min-w-0 flex-1 list-none p-1">
                            <li
                                v-for="(c, i) in choices"
                                :id="optionId('value', i)"
                                :key="filterText(c)"
                                role="option"
                                :aria-selected="!inFilterColumn && i === activeIndex"
                                :class="[optionClass, 'text-fg', !inFilterColumn && i === activeIndex ? 'bg-surface-3' : '']"
                                @click="accept(c)"
                            >
                                <span v-if="!filterColumn.length" class="shrink-0 text-fg-muted">{{ c.filter.label }}</span>
                                <span class="min-w-0 truncate" :class="c.filter.valueClass?.[c.value]">{{ c.value }}</span>
                            </li>
                            <li v-if="!choices.length" role="option" aria-disabled="true" aria-selected="false" class="px-3 py-3 text-sm text-fg-muted">
                                All added
                            </li>
                        </ul>
                    </div>
                </PopoverContent>
            </PopoverPortal>
        </PopoverRoot>
    </div>
</template>
