<script setup lang="ts">
import { Check } from "lucide-vue-next";
import { ToggleGroupItem, ToggleGroupRoot } from "reka-ui";

defineProps<{ options: readonly { label: string; value: string }[]; label: string }>();
/** Picked values, in the order they were picked. */
const model = defineModel<string[]>({ required: true });
</script>

<template>
    <!-- Chips look 30px tall; the row's padding leaves room for their 44px hit area, which the
         scroll container would clip. -->
    <ToggleGroupRoot
        v-model="model"
        type="multiple"
        :aria-label="label"
        class="-my-2 flex shrink-0 gap-2 overflow-x-auto px-0.5 py-2"
    >
        <ToggleGroupItem
            v-for="o in options"
            :key="o.value"
            :value="o.value"
            class="relative inline-flex min-h-7.5 shrink-0 items-center gap-1 rounded-full border border-line px-3 text-sm whitespace-nowrap text-fg-muted transition-colors duration-150 after:absolute after:inset-x-0 after:-inset-y-2 hover:text-fg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent data-[state=on]:border-accent data-[state=on]:text-accent"
        >
            <Check v-if="model.includes(o.value)" aria-hidden="true" class="size-3.5" />
            {{ o.label }}
        </ToggleGroupItem>
    </ToggleGroupRoot>
</template>
