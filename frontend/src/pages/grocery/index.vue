<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useTemplateRef } from "vue";
import { RouterLink } from "vue-router";
import { useGroceryItems, useGrocerySuggestions } from "~/api/tracking/queries";
import { useGroceryMembership } from "~/api/sharing/queries";
import {
    useCompleteGroceryItem,
    useCreateGroceryItem,
    useMoveGroceryItemToBottom,
} from "~/api/tracking/mutations";
import { newClientId } from "~/api/ids";
import type { GroceryItem } from "~/api/tracking/types";
import { isTempGroceryId } from "~/api/tracking/cache/grocery";
import { ClipboardList } from "lucide-vue-next";
import { Button, ErrorState, Input, Page, SkeletonList, useDelayedFlag } from "~/shared/ui";
import GroceryRow from "./GroceryRow.vue";
import GroceryInvites from "./GroceryInvites.vue";
import { openAddListDialog } from "./dialog/useListDialog";
import { currentUserId } from "~/utils/userStorage";

// A ticked row stays on the list (struck through) until this long after the last tick, then every
// ticked row is saved and leaves together. Unticking inside that window just takes the mark off.
const COMPLETE_DELAY_MS = 1200;

const newItem = ref("");
const inputFocused = ref(false);
const addWrap = useTemplateRef<HTMLElement>("addWrap");
const newItemInput = computed(() => addWrap.value?.querySelector("input") ?? null);

const { data, isError, isPending, error, refetch } = useGroceryItems();
const showSkeleton = useDelayedFlag(isPending);
const suggestionsQuery = useGrocerySuggestions(newItem);
const createMutation = useCreateGroceryItem();
const completeMutation = useCompleteGroceryItem();
const moveMutation = useMoveGroceryItemToBottom();

const items = computed(() => data.value ?? []);

const membership = useGroceryMembership();
const otherMembers = computed(() =>
    (membership.data.value?.list?.members ?? []).filter((m) => m.status === "accepted" && m.user_id !== currentUserId.value),
);
const sharedWith = computed(() => otherMembers.value.map((m) => m.username).join(", "));

function addedBy(item: GroceryItem) {
    if (item.added_by == null || item.added_by === currentUserId.value) return null;
    const member = otherMembers.value.find((m) => m.user_id === item.added_by);
    return member ? { name: member.username, color: member.profile_color } : null;
}

// Ticked rows, keyed by client_id (stable when a created row gets its real id). Nothing is saved or
// removed from the list until the batch clears, so the list keeps its order while rows are ticked.
const ticked = ref(new Map<string, GroceryItem>());

function rowKey(item: GroceryItem): string {
    return item.client_id ?? String(item.ID);
}

function isChecked(item: GroceryItem) {
    return ticked.value.has(rowKey(item));
}

const trimmedItem = computed(() => newItem.value.trim());

// The first saved item that the typed text is the start of, and longer than it. Shown as ghost text
// drawn right after what's typed, so it matches against the text as typed (only leading spaces
// dropped): "mi " doesn't match "milk", or the ghost would read "mi lk".
const typedText = computed(() => newItem.value.trimStart());
const activeSuggestion = computed(() => {
    if (!inputFocused.value || !trimmedItem.value) return null;
    const typed = typedText.value;
    const lower = typed.toLowerCase();
    const match = (suggestionsQuery.data.value ?? []).find(
        (s) => s.length > typed.length && s.toLowerCase().startsWith(lower),
    );
    return match ?? null;
});

const ghostSuffix = computed(() => (activeSuggestion.value ? activeSuggestion.value.slice(typedText.value.length) : ""));

// Names match regardless of case or extra spaces, so "bread" finds "Bread".
function normalizeName(name: string): string {
    return name.trim().replace(/\s+/g, " ").toLowerCase();
}

async function focusNewItemInput() {
    await nextTick();
    newItemInput.value?.focus();
}

async function addItem(name?: string, keepKeyboardClosed = false) {
    const value = (name ?? trimmedItem.value).trim();
    if (!value) return;
    const existing = items.value.find((item) => normalizeName(item.name) === normalizeName(value));
    if (existing) {
        // Already on the list: no second row. If it was ticked, adding it again takes the tick back off,
        // and the row moves to the bottom.
        if (isChecked(existing)) onItemCheck(existing, false);
        moveMutation.mutate({ id: existing.ID, client_id: existing.client_id });
    } else {
        // The row appears now; a failure rolls it back with a Retry toast (from the shared helper).
        createMutation.mutate({ client_id: newClientId(), name: value });
    }
    newItem.value = "";
    if (!keepKeyboardClosed) await focusNewItemInput();
    // iOS doesn't re-evaluate auto-shift when the value is cleared while the input keeps focus, so
    // the next item would start lowercase. Hopping focus to an off-screen twin and straight back does, without the keyboard dropping.
    const input = newItemInput.value;
    if (input && !keepKeyboardClosed) {
        capsNudge.value?.focus();
        input.focus();
    }
}

// The Done check in iOS's keyboard accessory bar only blurs the field (no key event), so a blur that
// leaves text behind counts as a submit. Escape clears the flag first so it still just dismisses.
const capsNudge = ref<HTMLInputElement | null>(null);
let escaping = false;
function onInputFocusOut() {
    inputFocused.value = false;
    if (escaping) {
        escaping = false;
        return;
    }
    if (trimmedItem.value) void addItem(undefined, true);
}

let clearTimer: number | undefined;

// Saves every ticked row. Each one is looked up again so a row created while ticked is saved by its
// current id. A failed save puts the row back with a Retry toast (shared helper).
function flushTicked() {
    window.clearTimeout(clearTimer);
    clearTimer = undefined;
    const batch = [...ticked.value.entries()];
    ticked.value = new Map();
    for (const [key, snapshot] of batch) {
        const current = items.value.find((row) => rowKey(row) === key) ?? snapshot;
        completeMutation.mutate({ id: current.ID, client_id: current.client_id });
    }
}

// One timer for the whole batch: each tick restarts it, so a run of ticks is saved together.
function onItemCheck(item: GroceryItem, checked: boolean) {
    const key = rowKey(item);
    const next = new Map(ticked.value);
    if (checked) {
        next.set(key, item);
        ticked.value = next;
        window.clearTimeout(clearTimer);
        clearTimer = window.setTimeout(flushTicked, COMPLETE_DELAY_MS);
        return;
    }
    next.delete(key);
    ticked.value = next;
    if (next.size === 0) {
        window.clearTimeout(clearTimer);
        clearTimer = undefined;
    }
}

// Leaving the page inside the window saves what was ticked rather than dropping it.
onBeforeUnmount(() => {
    if (ticked.value.size > 0) flushTicked();
    window.clearTimeout(clearTimer);
});

// With the add field focused, a tap on a row ticks it without taking focus, so the keyboard stays up.
// A tap that turns into a scroll gets pointercancel and ticks nothing.
const TAP_SLOP_PX = 10;
let tap: { pointerId: number; key: string; x: number; y: number } | null = null;
let swallowClickUntil = 0;

function onListPointerdown(event: PointerEvent) {
    if (!inputFocused.value) return;
    const row = (event.target as HTMLElement).closest<HTMLElement>("[data-row-key]");
    if (!row?.dataset.rowKey) return;
    event.preventDefault();
    tap = { pointerId: event.pointerId, key: row.dataset.rowKey, x: event.clientX, y: event.clientY };
}

function onListPointerup(event: PointerEvent) {
    const start = tap;
    tap = null;
    if (!start || start.pointerId !== event.pointerId) return;
    if (Math.hypot(event.clientX - start.x, event.clientY - start.y) > TAP_SLOP_PX) return;
    const item = items.value.find((row) => rowKey(row) === start.key);
    if (!item) return;
    onItemCheck(item, !isChecked(item));
    swallowClickUntil = performance.now() + 600;
}

function onListClickCapture(event: MouseEvent) {
    if (performance.now() > swallowClickUntil) return;
    swallowClickUntil = 0;
    event.preventDefault();
    event.stopPropagation();
}

function acceptSuggestion() {
    if (!activeSuggestion.value) return;
    newItem.value = activeSuggestion.value;
    // A tap can move focus off the input; take it back so the keyboard stays up.
    void focusNewItemInput();
}

// While a ghost shows, a tap anywhere on the add row adds it (on pointerdown, before touch moves
// focus and the ghost goes away). Without a ghost the row behaves normally.
function onAddRowPointerdown(event: PointerEvent) {
    if (!activeSuggestion.value) return;
    event.preventDefault();
    // Adds it and clears the field, ready for the next item (addItem keeps focus on the input).
    void addItem(activeSuggestion.value);
}

function onInputKeydown(event: KeyboardEvent) {
    const hasInput = trimmedItem.value.length > 0;
    const hasSuggestion = hasInput && activeSuggestion.value;

    if (event.key === "Tab" && hasSuggestion) {
        event.preventDefault();
        acceptSuggestion();
        return;
    }
    if (event.key === "ArrowRight" && hasSuggestion && event.target === newItemInput.value) {
        const input = newItemInput.value;
        if (input && input.selectionStart === input.value.length && input.selectionEnd === input.value.length) {
            event.preventDefault();
            acceptSuggestion();
            return;
        }
    }
    if (event.key === "Enter") {
        event.preventDefault();
        // Adds what was typed, never the ghost: "rice" must stay "rice" even when "Rice Krispies" is
        // saved. The ghost is taken with Tab, ArrowRight or a tap on it.
        void addItem();
        return;
    }
    if (event.key === "Escape") {
        event.preventDefault();
        escaping = true;
        inputFocused.value = false;
        newItemInput.value?.blur();
    }
}
</script>

<template>
    <Page title="Grocery list" class="max-w-3xl">
        <template #actions>
            <Button @click="openAddListDialog">
                <template #icon-left><ClipboardList aria-hidden="true" class="size-4" /></template>
                Paste list
            </Button>
        </template>
        <template v-if="sharedWith" #meta>
            <RouterLink to="/settings/sharing" class="text-fg-muted underline-offset-2 hover:text-fg hover:underline">
                Shared with {{ sharedWith }}
            </RouterLink>
        </template>

        <GroceryInvites v-if="membership.data.value?.invites.length" :membership="membership.data.value" />

        <ErrorState
            v-if="isError"
            :error="error"
            title="Couldn't load the grocery list"
            @retry="refetch()"
        />
        <SkeletonList v-else-if="showSkeleton" :rows="5" :leading="false" />
        <!-- Items and the add row share one gap, so every row sits the same distance from the next. -->
        <div v-else-if="!isPending" class="flex flex-col gap-1.5">
            <ul
                v-if="items.length"
                class="m-0 flex list-none flex-col gap-1.5 p-0"
                @pointerdown="onListPointerdown"
                @pointerup="onListPointerup"
                @pointercancel="tap = null"
                @mousedown="inputFocused && $event.preventDefault()"
                @click.capture="onListClickCapture"
            >
                <GroceryRow
                    v-for="item in items"
                    :key="rowKey(item)"
                    :data-row-key="rowKey(item)"
                    kind="item"
                    :checked="isChecked(item)"
                    :label="`Complete ${item.name}`"
                    :pending="isTempGroceryId(item.ID)"
                    :added-by="addedBy(item)"
                    @check="onItemCheck(item, $event)"
                >
                    {{ item.name }}
                </GroceryRow>
            </ul>
            <!-- The add row is the empty state too: an unticked box and the field, nothing around them. -->
            <!-- Focus twin for the iOS caps hop in addItem; has to be a bare input (no wrapper to focus). -->
            <!-- eslint-disable-next-line vue/no-restricted-html-elements -- focus twin for the iOS caps hop; needs a bare input -->
            <input ref="capsNudge" class="sr-only" tabindex="-1" aria-hidden="true" autocapitalize="sentences" />
            <div
                ref="addWrap"
                @keydown="onInputKeydown"
                @pointerdown="onAddRowPointerdown"
                @mousedown="activeSuggestion && $event.preventDefault()"
                @focusin="inputFocused = true"
                @focusout="onInputFocusOut"
            >
                <GroceryRow kind="add">
                    <Input
                        v-model="newItem"
                        variant="plain"
                        :ghost="ghostSuffix"
                        autocomplete="off"
                        autocapitalize="sentences"
                        enterkeyhint="done"
                        aria-label="Add grocery item"
                        placeholder="Add item…"
                    />
                </GroceryRow>
            </div>
        </div>
    </Page>
</template>
