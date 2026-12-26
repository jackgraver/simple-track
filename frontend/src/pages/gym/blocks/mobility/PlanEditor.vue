<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import { Plus, StretchHorizontal, X } from "lucide-vue-next";
import { Button, Card, EmptyState, IconButton, Input, List, ListRow } from "~/shared/ui";
import type { PlanEditorEmits, PlanEditorProps } from "~/pages/gym/plans/domain/planEditor";
import { addListItem, blockTitle } from "~/pages/gym/plans/domain/routine";

const props = defineProps<PlanEditorProps>();
const emit = defineEmits<PlanEditorEmits>();

const items = computed(() => props.block.mobility_items ?? []);

const draft = ref("");
const adding = ref(false);
const addRow = ref<HTMLElement | null>(null);

const startAdding = async () => {
    adding.value = true;
    await nextTick();
    addRow.value?.querySelector("input")?.focus();
};

const add = () => {
    const next = addListItem(items.value, draft.value);
    draft.value = "";
    if (next !== items.value) emit("save", { mobility_items: next });
};
const onFocusOut = (e: FocusEvent) => {
    if (addRow.value?.contains(e.relatedTarget as Node | null)) return;
    if (draft.value.trim()) add();
    adding.value = false;
};
const remove = (index: number) => emit("save", { mobility_items: items.value.filter((_, i) => i !== index) });
</script>

<template>
    <Card padding="none">
        <EmptyState
            v-if="!items.length && !adding"
            :icon="StretchHorizontal"
            title="No moves yet"
            :description="readonly ? undefined : 'Add the moves for this block, in the order you do them.'"
        >
            <template v-if="!readonly" #action>
                <Button variant="secondary" @click="startAdding">
                    <template #icon-left><Plus class="size-4" /></template>
                    Add move
                </Button>
            </template>
        </EmptyState>
        <List v-else>
            <ListRow v-for="(item, index) in items" :key="item">
                {{ item }}
                <template v-if="!readonly" #end>
                    <IconButton :label="`Remove ${item}`" size="sm" variant="danger" @click="remove(index)">
                        <X />
                    </IconButton>
                </template>
            </ListRow>
            <li v-if="!readonly">
                <form
                    ref="addRow"
                    class="flex min-h-touch items-center gap-3 px-3 py-2 lg:min-h-row lg:px-4"
                    @submit.prevent="add"
                    @focusin="adding = true"
                    @focusout="onFocusOut"
                >
                    <Plus class="size-4 shrink-0 text-fg-muted" aria-hidden="true" />
                    <div class="min-w-0 flex-1">
                        <Input
                            v-model="draft"
                            variant="plain"
                            :aria-label="`Add to ${blockTitle(block)}`"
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
