<script setup lang="ts">
import { Checkbox } from "~/shared/ui";

// One row of the grocery list, used for both kinds of row so they line up exactly. An `item` is a
// checkbox and the name (the slot). The `add` row is an empty box and the input (the slot). Neither
// has a border or a fill, so the list and the add field read as one column. An item is an <li> (the
// page puts them in a <ul>), so the list keeps its list semantics.
defineProps<{ kind: "item" | "add"; checked?: boolean; label?: string; pending?: boolean }>();
const emit = defineEmits<{ check: [checked: boolean] }>();
</script>

<template>
    <component
        :is="kind === 'item' ? 'li' : 'div'"
        class="flex min-h-touch items-center gap-3 lg:min-h-control-sm"
        :class="pending ? 'opacity-60' : ''"
        :aria-busy="pending || undefined"
    >
        <Checkbox
            v-if="kind === 'item'"
            dense
            :model-value="!!checked"
            :label="label ?? ''"
            @update:model-value="emit('check', $event === true)"
        >
            <!-- eslint-disable-next-line better-tailwindcss/no-restricted-classes -- the strike-through fades in slowly before the row leaves -->
            <span class="transition-colors duration-700" :class="checked ? 'text-fg-subtle line-through' : ''"><slot /></span>
        </Checkbox>
        <template v-else>
            <span aria-hidden="true" class="size-5 shrink-0 rounded-control border border-line-strong opacity-50" />
            <slot />
        </template>
    </component>
</template>
