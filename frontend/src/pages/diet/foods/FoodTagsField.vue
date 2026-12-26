<script setup lang="ts">
import { Plus, X } from "lucide-vue-next";
import { computed, ref } from "vue";
import { useFoodTags } from "~/api/diet/queries";
import { Button, Field, Input } from "~/shared/ui";

const tags = defineModel<string[]>({ required: true });
const draft = ref("");
const { data: known } = useFoodTags();
const unused = computed(() => (known.value ?? []).filter((t) => !tags.value.includes(t)));

function add(raw: string) {
    const typed = raw.split(",").map((t) => t.trim().replace(/\s+/g, " ").toLowerCase());
    tags.value = [...new Set([...tags.value, ...typed.filter(Boolean)])];
}

/** Adds what is still in the input; a form calls it before saving. */
function commitDraft() {
    if (draft.value.trim()) add(draft.value);
    draft.value = "";
}

/** Enter adds the typed tag; with nothing typed it submits the form as usual. */
function onEnter(e: KeyboardEvent) {
    if (!draft.value.trim()) return;
    e.preventDefault();
    commitDraft();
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
        <Field label="New tag" hint="Tags are your own, not everyone’s. Find foods by typing tag: in the food search.">
            <Input v-model="draft" autocomplete="off" autocapitalize="none" placeholder="e.g. cereal" @keydown.enter="onEnter" />
        </Field>
        <div v-if="unused.length" class="flex flex-col gap-2">
            <h3 class="m-0 text-sm font-medium text-fg-muted">Your other tags</h3>
            <ul class="m-0 flex list-none flex-wrap gap-2 p-0">
                <li v-for="t in unused" :key="t">
                    <Button variant="ghost" :aria-label="`Add ${t}`" @click="add(t)"><Plus class="size-4" aria-hidden="true" /> {{ t }}</Button>
                </li>
            </ul>
        </div>
    </div>
</template>
