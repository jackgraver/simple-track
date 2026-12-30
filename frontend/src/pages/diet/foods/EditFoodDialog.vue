<script setup lang="ts">
import { computed, ref } from "vue";
import type { Food } from "~/api/diet/types";
import { useSetFoodTags, useUpdateFood } from "~/api/diet/mutations";
import { getApiErrorMessage } from "~/api/httpError";
import { isAdmin } from "~/composables/auth/session";
import { toast } from "~/composables/toast/useToast";
import { announce, Button, Toggle } from "~/shared/ui";
import FoodFormFields from "./FoodFormFields.vue";
import FoodTagsField from "./FoodTagsField.vue";
import { useFoodForm } from "./useFoodForm";

export type EditFoodResult = "saved" | "delete";

const props = defineProps<{
    food: Food;
    onResolve: (result: EditFoodResult) => void;
    onCancel?: () => void;
}>();

const form = useFoodForm(props.food);
const isGlobal = ref(props.food.is_global === true);
const update = useUpdateFood();

const savedTags = props.food.tags ?? [];
const tags = ref([...savedTags]);
const tagsField = ref<InstanceType<typeof FoodTagsField> | null>(null);
const setTags = useSetFoodTags();
const saving = computed(() => update.isPending.value || setTags.isPending.value);

async function saveTags() {
    if ([...tags.value].sort().join() === [...savedTags].sort().join()) return;
    await setTags.mutateAsync({ foodId: props.food.ID, tags: tags.value });
}

async function save() {
    if (saving.value) return;
    tagsField.value?.commitDraft();
    const input = form.build();
    if (!input) return;
    try {
        await update.mutateAsync({
            id: props.food.ID,
            input: isAdmin.value ? { ...input, is_global: isGlobal.value } : input,
        });
        await saveTags();
        announce("Food saved");
        props.onResolve("saved");
    } catch (error) {
        toast.push(getApiErrorMessage(error, "Couldn’t save the food"), "error");
    }
}
</script>

<template>
    <form class="flex flex-col gap-4 text-left" @submit.prevent="save">
        <FoodFormFields :form="form" />
        <FoodTagsField ref="tagsField" v-model="tags" />
        <div v-if="isAdmin" class="flex flex-col gap-1">
            <Toggle v-model="isGlobal" label="Global (everyone can use it)" />
            <p class="m-0 text-xs text-fg-muted">
                A global food stays global while someone else has it in a meal, saved meal or recipe.
            </p>
        </div>
        <div class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-between">
            <Button variant="danger" :disabled="saving" @click="props.onResolve('delete')">
                Delete
            </Button>
            <Button type="submit" variant="primary" :loading="saving">Save</Button>
        </div>
    </form>
</template>
