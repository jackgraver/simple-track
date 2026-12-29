<script setup lang="ts">
import { computed, ref, useId, watch } from "vue";
import { useSaveTimeCategory } from "~/api/time/mutations";
import type { TimeCategory } from "~/api/time/types";
import { Button, Field, Input, List, ListRow, Overlay, useSavedFlash } from "~/shared/ui";
import { TONES, toneOf } from "./domain/tones";

const props = defineProps<{ categories: TimeCategory[] }>();
const open = defineModel<boolean>("open", { required: true });

const save = useSaveTimeCategory();
const saved = useSavedFlash();
const editing = ref<TimeCategory | null>(null);
const name = ref("");
const color = ref(1);
const submitted = ref(false);
const radioName = useId();

const sorted = computed(() => [...props.categories].sort((a, b) => Number(a.archived) - Number(b.archived)));

function edit(category: TimeCategory | null) {
    editing.value = category;
    name.value = category?.name ?? "";
    color.value = category?.color ?? (props.categories.length + 1) % TONES.length;
    submitted.value = false;
}
watch(open, (v) => v && edit(null), { immediate: true });

async function store(archived: boolean) {
    submitted.value = true;
    if (!name.value.trim() || save.isPending.value) return;
    try {
        const row = await save.mutateAsync({ id: editing.value?.id, payload: { name: name.value, color: color.value, archived } });
        saved.flash(`${row.name} saved`, row.id);
        edit(null);
    } catch {
        // The mutation's toast reports it; the form keeps its input.
    }
}
</script>

<template>
    <Overlay v-model:open="open" title="Time categories">
        <div class="flex flex-col gap-6">
            <form class="flex flex-col gap-4" novalidate @submit.prevent="store(editing?.archived ?? false)">
                <Field :label="editing ? `Rename ${editing.name}` : 'New category'" :error="submitted && !name.trim() ? 'Name is required' : undefined">
                    <Input v-model="name" autocomplete="off" autocapitalize="words" maxlength="40" />
                </Field>
                <fieldset class="m-0 flex min-w-0 border-0 p-0">
                    <legend class="mb-1.5 p-0 text-xs font-medium text-fg-muted">Colour</legend>
                    <label
                        v-for="(tone, value) in TONES"
                        :key="value"
                        class="flex size-11 cursor-pointer items-center justify-center rounded-full border-2 border-transparent has-checked:border-accent has-focus-visible:ring-2 has-focus-visible:ring-accent"
                    >
                        <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio per colour (radio-card pattern, PRIMITIVES.md) -->
                        <input v-model="color" type="radio" :name="radioName" class="sr-only" :value="value" />
                        <span aria-hidden="true" class="size-6 rounded-full" :class="tone.dot"></span>
                        <span class="sr-only">{{ tone.name }}</span>
                    </label>
                </fieldset>
                <div class="flex justify-end gap-2">
                    <Button v-if="editing" variant="ghost" @click="edit(null)">Cancel</Button>
                    <Button v-if="editing" @click="store(!editing.archived)">{{ editing.archived ? "Restore" : "Archive" }}</Button>
                    <Button variant="primary" type="submit" :loading="save.isPending.value">{{ editing ? "Save" : "Add" }}</Button>
                </div>
            </form>
            <List v-if="sorted.length" class="rounded-card border border-line">
                <ListRow v-for="c in sorted" :key="c.id" :selected="editing?.id === c.id" :saved="saved.isSaved(c.id)" @click="edit(c)">
                    <template #leading><span aria-hidden="true" class="size-3 rounded-full" :class="toneOf(c.color).dot"></span></template>
                    {{ c.name }}
                    <template v-if="c.archived" #trailing>Archived</template>
                </ListRow>
            </List>
        </div>
    </Overlay>
</template>
