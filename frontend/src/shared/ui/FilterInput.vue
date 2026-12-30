<script setup lang="ts">
// A text input that colours `key:value` filters as they're typed and suggests keys and values at the
// caret. The <input> is real but its text is transparent: a mirror behind it draws the same text with
// colours, so nothing in the mirror may change a letter's width (no padding, no font weight).
import { ListFilter, X } from "lucide-vue-next";
import { PopoverAnchor, PopoverContent, PopoverPortal, PopoverRoot } from "reka-ui";
import { computed, nextTick, ref, useId, watch } from "vue";
import { allKeys, type QueryFilter, type QueryToken, suggest, type Suggestion, tokenize } from "./filterQuery";
import IconButton from "./IconButton.vue";

const model = defineModel<string>({ required: true });
const props = defineProps<{
    filters: readonly QueryFilter[];
    ariaLabel?: string;
    placeholder?: string;
    disabled?: boolean;
}>();

const input = ref<HTMLInputElement | null>(null);
const measure = ref<HTMLElement | null>(null);
const caret = ref(0);
const scrollLeft = ref(0);
const focused = ref(false);
const dismissed = ref(false);
const browsingKeys = ref(false);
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
    browsingKeys.value ? allKeys(model.value, props.filters) : suggest(model.value, caret.value, props.filters),
);
const open = computed(() => focused.value && !dismissed.value && !!suggestions.value?.items.length);

// Enter must still pick a search result after a plain word, so only a value list starts with a row active.
watch(suggestions, (s) => (activeIndex.value = s?.picksValue ? 0 : -1));

const textBeforeSuggestion = computed(() => model.value.slice(0, suggestions.value?.start ?? 0));
// A new object whenever the text before it changes: the popover only re-measures for a new reference.
const anchor = computed(() => {
    void textBeforeSuggestion.value;
    return {
        getBoundingClientRect() {
            const box = input.value?.getBoundingClientRect() ?? new DOMRect();
            const x = Math.min(Math.max(measure.value?.getBoundingClientRect().right ?? box.left, box.left), box.right);
            return new DOMRect(x, box.top, 0, box.height);
        },
    };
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
    browsingKeys.value = false;
    syncCaret();
}

async function setText(text: string, caretAt: number) {
    model.value = text;
    dismissed.value = false;
    browsingKeys.value = false;
    await nextTick();
    input.value?.focus();
    input.value?.setSelectionRange(caretAt, caretAt);
    syncCaret();
}

function accept(item: Suggestion) {
    const s = suggestions.value;
    if (!s) return;
    const before = model.value.slice(0, s.start);
    const gap = before && !/\s$/.test(before) ? " " : "";
    const after = model.value.slice(s.end);
    const inserted = before + gap + item.insert;
    void setText(inserted + (item.insert.endsWith(" ") ? after.trimStart() : after), inserted.length);
}

function browseKeys() {
    input.value?.focus();
    dismissed.value = false;
    browsingKeys.value = true;
}

function onKeydown(e: KeyboardEvent) {
    const items = suggestions.value?.items;
    if (!open.value || !items) return;
    const step = e.key === "ArrowDown" ? 1 : e.key === "ArrowUp" ? -1 : 0;
    const active = items[activeIndex.value];
    if (step) {
        const from = activeIndex.value === -1 && step === -1 ? 0 : activeIndex.value;
        activeIndex.value = (from + step + items.length) % items.length;
    } else if (e.key === "Enter" && active) {
        accept(active);
    } else if (e.key === "Tab" && !e.shiftKey && items[0]) {
        accept(active ?? items[0]);
    } else if (e.key === "Escape") {
        dismissed.value = true;
    } else {
        return;
    }
    e.preventDefault();
    e.stopPropagation();
}

function onBlur() {
    focused.value = false;
    browsingKeys.value = false;
}
</script>

<template>
    <div class="flex flex-col gap-1">
        <div
            class="flex min-h-touch items-center rounded-control border border-line-strong bg-surface-2 pl-3 outline-accent transition-colors duration-150 focus-within:border-accent focus-within:field-focus lg:min-h-row"
            :class="disabled ? 'cursor-not-allowed opacity-50' : ''"
        >
            <div class="relative flex min-w-0 flex-1 items-center overflow-hidden text-base lg:text-sm">
                <span aria-hidden="true" class="pointer-events-none absolute inset-0 flex items-center">
                    <span class="whitespace-pre text-fg" :style="{ transform: `translateX(${-scrollLeft}px)` }"
                        ><span v-for="(s, i) in segments" :key="i" class="rounded-control-inner" :class="s.class">{{ s.text }}</span></span
                    >
                    <span
                        ref="measure"
                        class="invisible absolute left-0 whitespace-pre"
                        :style="{ transform: `translateX(${-scrollLeft}px)` }"
                        >{{ textBeforeSuggestion }}</span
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
                    :aria-activedescendant="open && activeIndex >= 0 ? `${listId}-${activeIndex}` : undefined"
                    :placeholder="placeholder"
                    :disabled="disabled"
                    autocomplete="off"
                    autocapitalize="none"
                    spellcheck="false"
                    class="relative min-w-0 flex-1 bg-transparent text-transparent caret-fg outline-none placeholder:text-fg-subtle"
                    @input="onInput"
                    @keydown="onKeydown"
                    @keyup="syncCaret"
                    @click="syncCaret"
                    @scroll="syncCaret"
                    @focus="focused = true"
                    @blur="onBlur"
                />
            </div>
            <!-- Enter is stopped on the buttons: the parent listens for keydown and would pick a search result. -->
            <IconButton v-if="model" label="Clear search" size="sm" :disabled="disabled" @pointerdown.prevent @keydown.enter.stop @click="setText('', 0)">
                <X class="size-4" />
            </IconButton>
            <IconButton label="Show filters" size="sm" :disabled="disabled" @pointerdown.prevent @keydown.enter.stop @click="browseKeys">
                <ListFilter class="size-4" />
            </IconButton>
        </div>
        <p v-if="unknown" role="status" class="m-0 text-xs text-danger">
            Ignoring {{ unknown.raw }}: no such {{ unknown.filter?.key }} filter
        </p>
        <PopoverRoot :open="open">
            <PopoverAnchor :reference="anchor" as-child />
            <PopoverPortal>
                <PopoverContent
                    side="bottom"
                    align="start"
                    :side-offset="8"
                    :collision-padding="8"
                    aria-label="Suggestions"
                    class="z-popover max-w-64 min-w-40 rounded-card border border-line bg-surface p-1 shadow-raised"
                    @open-auto-focus.prevent
                    @close-auto-focus.prevent
                    @pointerdown.prevent
                >
                    <p class="m-0 px-3 py-1 text-xs text-fg-muted">{{ suggestions?.heading }}</p>
                    <ul :id="listId" role="listbox" aria-label="Suggestions" class="m-0 list-none p-0">
                        <li
                            v-for="(item, i) in suggestions?.items"
                            :id="`${listId}-${i}`"
                            :key="item.label"
                            role="option"
                            :aria-selected="i === activeIndex"
                            class="flex min-h-touch cursor-pointer items-center gap-2 rounded-control px-3 text-base text-fg select-none hover:bg-surface-3 lg:min-h-row lg:text-sm"
                            :class="i === activeIndex ? 'bg-surface-3' : ''"
                            @click="accept(item)"
                        >
                            <span class="min-w-0 truncate">{{ item.label }}</span>
                            <span v-if="item.hint" class="shrink-0 text-xs text-fg-muted">{{ item.hint }}</span>
                        </li>
                    </ul>
                </PopoverContent>
            </PopoverPortal>
        </PopoverRoot>
    </div>
</template>
