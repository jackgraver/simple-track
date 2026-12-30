<script setup lang="ts" generic="T">
import { ArrowDown, ArrowUp, ChevronDown, GripVertical } from "lucide-vue-next";
import { useId, watch } from "vue";
import IconButton from "./IconButton.vue";
import List from "./List.vue";
import ListRow from "./ListRow.vue";
import Sortable from "./Sortable.vue";
import SortableItem from "./SortableItem.vue";

type Key = string | number;
const props = defineProps<{
    items: readonly T[];
    itemKey: (item: T) => Key;
    /** Names the row in the Move up / Move down labels. */
    itemLabel: (item: T) => string;
    numbered?: boolean;
    pending?: (item: T) => boolean;
}>();
const emit = defineEmits<{ reorder: [from: number, to: number] }>();
const open = defineModel<Key | null>("open", { default: null });
defineSlots<{
    default(p: { item: T; index: number }): unknown;
    subtitle?(p: { item: T; index: number }): unknown;
    trailing?(p: { item: T; index: number }): unknown;
    panel?(p: { item: T; index: number; close: () => void }): unknown;
    actions?(p: { item: T; index: number; close: () => void }): unknown;
    /** Between a row and the next one, in place of the divider. */
    seam?(p: { item: T; index: number }): unknown;
    append?(): unknown;
}>();

const uid = useId();
const moveId = (key: Key, dir: "up" | "down") => `${uid}-${key}-${dir}`;
const close = () => (open.value = null);
const toggle = (item: T) => {
    const key = props.itemKey(item);
    open.value = open.value === key ? null : key;
};
const onPickup = (key: Key) => {
    if (open.value === key) close();
};

// A keyed move can detach the focused button from the DOM. Put focus back on the same control (or
// its sibling once the row hits an end) so repeated presses keep moving the row.
let refocus: { key: Key; dir: "up" | "down" } | null = null;
const move = (item: T, index: number, dir: "up" | "down") => {
    refocus = { key: props.itemKey(item), dir };
    emit("reorder", index, dir === "up" ? index - 1 : index + 1);
};

watch(
    () => props.items,
    (items) => {
        if (open.value !== null && !items.some((i) => props.itemKey(i) === open.value)) close();
        const target = refocus;
        refocus = null;
        if (!target || (document.activeElement && document.activeElement !== document.body)) return;
        const index = items.findIndex((i) => props.itemKey(i) === target.key);
        if (index < 0) return;
        const atEnd = target.dir === "up" ? index === 0 : index === items.length - 1;
        const dir = atEnd ? (target.dir === "up" ? "down" : "up") : target.dir;
        document.getElementById(moveId(target.key, dir))?.focus();
    },
    { flush: "post" },
);
</script>

<template>
    <List :plain="!!$slots.seam">
        <Sortable @reorder="(from, to) => emit('reorder', from, to)" @pickup="onPickup">
            <SortableItem v-for="(item, index) in items" :id="itemKey(item)" :key="itemKey(item)" :index as-child variant="row">
                <ListRow :pending="pending?.(item)" :inset="!!$slots.seam" :aria-expanded="open === itemKey(item)" @click="toggle(item)">
                    <template #leading>
                        <GripVertical class="hidden size-4 cursor-grab text-fg-subtle lg:block" aria-hidden="true" />
                        <span v-if="numbered" class="w-5 text-right text-sm text-fg-muted tabular-nums">{{ index + 1 }}</span>
                    </template>
                    <slot :item :index />
                    <template v-if="$slots.subtitle" #subtitle><slot name="subtitle" :item :index /></template>
                    <template #trailing>
                        <slot name="trailing" :item :index />
                        <ChevronDown
                            class="size-4 text-fg-subtle transition-transform duration-150 ease-out"
                            :class="{ 'rotate-180': open === itemKey(item) }"
                            aria-hidden="true"
                        />
                    </template>
                    <template v-if="open === itemKey(item)" #below>
                        <div data-no-drag class="flex flex-col gap-4 px-1 pt-2 pb-1 lg:px-2">
                            <slot name="panel" :item :index :close />
                            <div class="flex flex-wrap items-center gap-2">
                                <IconButton
                                    :id="moveId(itemKey(item), 'up')"
                                    :label="`Move ${itemLabel(item)} up`"
                                    :disabled="index === 0"
                                    @click="move(item, index, 'up')"
                                >
                                    <ArrowUp />
                                </IconButton>
                                <IconButton
                                    :id="moveId(itemKey(item), 'down')"
                                    :label="`Move ${itemLabel(item)} down`"
                                    :disabled="index === items.length - 1"
                                    @click="move(item, index, 'down')"
                                >
                                    <ArrowDown />
                                </IconButton>
                                <div v-if="$slots.actions" class="ml-auto flex flex-wrap items-center justify-end gap-2">
                                    <slot name="actions" :item :index :close />
                                </div>
                            </div>
                        </div>
                    </template>
                    <template v-if="$slots.seam && index < items.length - 1" #seam>
                        <slot name="seam" :item :index />
                    </template>
                </ListRow>
            </SortableItem>
        </Sortable>
        <slot name="append" />
    </List>
</template>
