<script setup lang="ts">
import { X } from "lucide-vue-next";
import { computed, ref } from "vue";
import { useFoodTags } from "~/api/diet/queries";
import { Button, Combobox, type ComboboxOption, Field } from "~/shared/ui";

const tags = defineModel<string[]>({ required: true });
const typed = ref("");
const { data: known } = useFoodTags();

const options = computed<ComboboxOption[]>(() => [
    ...(known.value ?? []).filter((t) => !tags.value.includes(t)).map((t) => ({ label: t, value: t })),
    ...tags.value.map((t) => ({ label: t, value: t, disabled: true, note: "Already added" })),
]);

function add(raw: string) {
    const names = raw.split(",").map((t) => t.trim().replace(/\s+/g, " ").toLowerCase());
    tags.value = [...new Set([...tags.value, ...names.filter(Boolean)])];
}

/** Adds what is still typed in the input; a form calls it before saving. */
function commitDraft() {
    add(typed.value);
}

defineExpose({ commitDraft });
</script>

<template>
    <div class="flex flex-col gap-4">
        <ul v-if="tags.length" aria-label="Tags on this food" class="m-0 flex list-none flex-wrap gap-2 p-0">
            <li v-for="t in tags" :key="t">
                <Button :aria-label="`Remove ${t}`" @click="tags = tags.filter((x) => x !== t)">
                    {{ t }} <X class="size-4" aria-hidden="true" />
                </Button>
            </li>
        </ul>
        <Field label="Add a tag" hint="Tags are your own, not everyone’s. Find foods by typing tag: in the food search.">
            <Combobox
                :options="options"
                creatable
                placeholder="Search or create a tag"
                aria-label="Add a tag"
                empty-text="No tags yet. Type to create one."
                @select="(o) => add(o.label)"
                @create="add"
                @search="(text) => (typed = text)"
            />
        </Field>
    </div>
</template>
