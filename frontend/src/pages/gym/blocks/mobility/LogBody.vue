<script setup lang="ts">
import { computed } from "vue";
import { Plus } from "lucide-vue-next";
import { Card, Checkbox, Input, List } from "~/shared/ui";
import { blockName } from "~/pages/gym/logging/domain/blocks";
import { addListItem } from "~/pages/gym/plans/domain/routine";
import type { LogBodyEmits, LogBodyProps } from "../logBody";

const props = defineProps<LogBodyProps>();
const emit = defineEmits<LogBodyEmits>();

const items = computed(() => props.block.mobility_items ?? []);
const checked = computed(() => new Set(props.block.mobility_checked ?? []));
const toggleItem = (item: string) => {
    const next = new Set(checked.value);
    if (next.has(item)) next.delete(item);
    else next.add(item);
    emit("act", { type: "set-mobility", checked: items.value.filter((i) => next.has(i)) });
};

const name = computed(() => blockName(props.block));
const moveDraft = computed({
    get: () => props.draft,
    set: (text) => emit("act", { type: "set-draft", text }),
});
const addMove = () => {
    const next = addListItem(items.value, moveDraft.value);
    moveDraft.value = "";
    if (next !== items.value) emit("act", { type: "set-mobility-items", items: next });
};
</script>

<template>
    <Card padding="none" class="overflow-hidden">
        <List>
            <li v-for="item in items" :key="item" class="px-3 lg:px-4">
                <Checkbox :model-value="checked.has(item)" :label="item" @update:model-value="toggleItem(item)" />
            </li>
            <li>
                <form
                    class="flex min-h-touch items-center gap-3 px-3 py-2 lg:min-h-row lg:px-4"
                    @submit.prevent="addMove"
                    @focusout="moveDraft.trim() && addMove()"
                >
                    <Plus class="size-4 shrink-0 text-fg-muted" aria-hidden="true" />
                    <div class="min-w-0 flex-1">
                        <Input
                            v-model="moveDraft"
                            variant="plain"
                            :aria-label="`Add a move to ${name}`"
                            placeholder="Add a move…"
                            autocomplete="off"
                            enterkeyhint="done"
                        />
                    </div>
                </form>
            </li>
        </List>
    </Card>
</template>
