<script setup lang="ts">
import { Plus, X } from "lucide-vue-next";
import { computed, ref } from "vue";
import { useSetFoodTags } from "~/api/diet/mutations";
import { useFoodTags } from "~/api/diet/queries";
import type { Food } from "~/api/diet/types";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { Button, Field, Input } from "~/shared/ui";

const props = defineProps<{
    food: Food;
    onResolve?: (v?: unknown) => void;
    onCancel?: () => void;
}>();

const tags = ref([...(props.food.tags ?? [])]);
const draft = ref("");
const { data: known } = useFoodTags();
const unused = computed(() => (known.value ?? []).filter((t) => !tags.value.includes(t)));

function add(raw: string) {
    for (const part of raw.split(",")) {
        const tag = part.trim().replace(/\s+/g, " ").toLowerCase();
        if (tag && !tags.value.includes(tag)) tags.value.push(tag);
    }
}
function addDraft() {
    add(draft.value);
    draft.value = "";
}

const save = useSetFoodTags();
async function submit() {
    if (save.isPending.value) return;
    addDraft();
    try {
        await save.mutateAsync({ foodId: props.food.ID, tags: tags.value });
        props.onResolve?.(true);
    } catch (err) {
        toast.push(getApiErrorMessage(err, "Couldn’t save the tags"), "error");
    }
}
</script>

<template>
    <form class="flex flex-col gap-4 text-left" @submit.prevent="submit">
        <ul v-if="tags.length" aria-label="Tags on this food" class="m-0 flex list-none flex-wrap gap-2 p-0">
            <li v-for="t in tags" :key="t">
                <Button :aria-label="`Remove ${t}`" @click="tags = tags.filter((x) => x !== t)">
                    {{ t }} <X class="size-4" aria-hidden="true" />
                </Button>
            </li>
        </ul>
        <Field label="New tag" hint="Find it later by typing tag: in the food search.">
            <Input v-model="draft" autocomplete="off" autocapitalize="none" placeholder="e.g. cereal" @keydown.enter.prevent="draft.trim() ? addDraft() : submit()" />
        </Field>
        <div v-if="unused.length" class="flex flex-col gap-2">
            <h3 class="m-0 text-sm font-medium text-fg-muted">Your other tags</h3>
            <ul class="m-0 flex list-none flex-wrap gap-2 p-0">
                <li v-for="t in unused" :key="t">
                    <Button variant="ghost" :aria-label="`Add ${t}`" @click="add(t)"><Plus class="size-4" aria-hidden="true" /> {{ t }}</Button>
                </li>
            </ul>
        </div>
        <div class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-end">
            <Button variant="ghost" @click="props.onCancel?.()">Cancel</Button>
            <Button type="submit" variant="primary" :loading="save.isPending.value">Save tags</Button>
        </div>
    </form>
</template>
