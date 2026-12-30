<script setup lang="ts">
// A text input that colours `key:value` filters as they're typed and suggests keys and values for the
// word at the caret. The <input> is real but its text is transparent: a mirror behind it draws the same
// text with colours, so nothing in the mirror may change a letter's width (no padding, no font weight).
import { ChevronRight, ListFilter, X } from "lucide-vue-next";
import { PopoverAnchor, PopoverContent, PopoverPortal, PopoverRoot } from "reka-ui";
import { computed, nextTick, ref, shallowRef, useId, watch } from "vue";
import {
    browse,
    type Browsing,
    browseSuggestions,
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
const dismissed = ref(false);
const browsing = shallowRef<Browsing | null>(null);
/** Arrow keys are moving in the left column. */
const inFilters = ref(false);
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

const suggestions = computed(() =>
    browsing.value
        ? browseSuggestions(browsing.value, model.value, props.filters)
        : suggest(model.value, caret.value, props.filters),
);
const open = computed(() => focused.value && !dismissed.value && !!suggestions.value);
const filterColumn = computed(() => (suggestions.value?.filter ? usableFilters(props.filters) : []));
const current = computed(() => suggestions.value?.filter);
const choices = computed(() => suggestions.value?.choices ?? []);

// Enter must still pick a search result after a plain word.
watch(suggestions, (s) => (activeIndex.value = s?.picksValue ? 0 : -1));

const optionId = (column: "filter" | "value", index: number) => `${listId}-${column}-${index}`;
const activeId = computed(() => {
    if (!open.value) return undefined;
    if (inFilters.value) return optionId("filter", filterColumn.value.findIndex((f) => f === current.value));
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
    dismissed.value = false;
    inFilters.value = false;
    if (!suggestions.value) browsing.value = null;
    syncCaret();
}

/** Keeps the menu on `filter` wherever the caret goes. The text only changes once a value is picked. */
function holdOpen(s: Suggestions, filter: QueryFilter, chosen: boolean) {
    browsing.value = { text: model.value, start: s.start, end: s.end, key: filter.key, chosen };
}

function onInputClick() {
    const s = open.value ? suggestions.value : null;
    syncCaret();
    if (s?.filter && !suggestions.value) holdOpen(s, s.filter, false);
}

/** The input is shorter than the field: a press beside it, or on a button, must not blur it. */
function onFieldMousedown(e: MouseEvent) {
    if (e.target === input.value) return;
    e.preventDefault();
    if (e.target instanceof Element && !e.target.closest("button")) input.value?.focus();
}

async function setText(text: string, caretAt: number) {
    model.value = text;
    dismissed.value = false;
    browsing.value = null;
    inFilters.value = false;
    await nextTick();
    input.value?.focus();
    input.value?.setSelectionRange(caretAt, caretAt);
    syncCaret();
}

function replaceToken(inserted: string) {
    const s = suggestions.value;
    if (!s) return;
    const before = model.value.slice(0, s.start);
    const gap = before && !/\s$/.test(before) ? " " : "";
    const after = model.value.slice(s.end);
    const text = before + gap + inserted;
    void setText(text + (inserted.endsWith(" ") ? after.trimStart() : after), text.length);
}

const accept = (choice: Choice) => replaceToken(`${filterText(choice)} `);

function chooseFilter(filter: QueryFilter | undefined) {
    if (filter && suggestions.value) holdOpen(suggestions.value, filter, true);
}

function showValues(filter: QueryFilter) {
    chooseFilter(filter);
    inFilters.value = false;
}

function browseFilters() {
    input.value?.focus();
    dismissed.value = false;
    inFilters.value = false;
    browsing.value = browse(model.value, props.filters);
}

const wrap = (index: number, length: number) => (index + length) % length;

function moveActive(step: 1 | -1) {
    if (inFilters.value) {
        const column = filterColumn.value;
        chooseFilter(column[wrap(column.findIndex((f) => f === current.value) + step, column.length)]);
    } else if (choices.value.length) {
        const from = activeIndex.value === -1 && step === -1 ? 0 : activeIndex.value;
        activeIndex.value = wrap(from + step, choices.value.length);
    }
}

/** Left and Right switch columns, unless there's a typed value for them to move the caret in. */
function canSwitchColumn() {
    const s = suggestions.value;
    return !!s?.filter && !s.typedValue && (inFilters.value || activeIndex.value >= 0);
}

function handleKey(e: KeyboardEvent): boolean {
    const s = suggestions.value;
    if (!open.value || !s) return false;
    const active = inFilters.value ? undefined : choices.value[activeIndex.value];
    const isTab = e.key === "Tab" && !e.shiftKey;
    if (e.key === "ArrowDown") moveActive(1);
    else if (e.key === "ArrowUp") moveActive(-1);
    else if (e.key === "Escape") {
        dismissed.value = true;
        browsing.value = null;
    } else if (e.key === "ArrowLeft" && canSwitchColumn()) inFilters.value = true;
    else if (inFilters.value && current.value && (isTab || e.key === "Enter" || e.key === "ArrowRight")) showValues(current.value);
    else if (active && (isTab || e.key === "Enter")) accept(active);
    else if (isTab && s.filter && !s.picksValue) replaceToken(`${s.filter.key}:`);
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
    browsing.value = null;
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
                                :aria-selected="f === current"
                                :class="[optionClass, f !== current ? 'text-fg-muted' : inFilters ? 'bg-surface-3 text-fg' : 'bg-surface-2 text-fg']"
                                @click="showValues(f)"
                            >
                                <span class="min-w-0 flex-1 truncate">{{ f.label }}</span>
                                <ChevronRight v-if="f === current" aria-hidden="true" class="size-4 shrink-0 text-fg-muted" />
                            </li>
                        </ul>
                        <ul :id="listId" role="listbox" aria-label="Suggestions" class="m-0 min-w-0 flex-1 list-none p-1">
                            <li
                                v-for="(c, i) in choices"
                                :id="optionId('value', i)"
                                :key="filterText(c)"
                                role="option"
                                :aria-selected="!inFilters && i === activeIndex"
                                :class="[optionClass, 'text-fg', !inFilters && i === activeIndex ? 'bg-surface-3' : '']"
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
