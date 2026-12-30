<script setup lang="ts">
import { ref } from "vue";
import { useSetFoodTags } from "~/api/diet/mutations";
import type { Food } from "~/api/diet/types";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { Button } from "~/shared/ui";
import FoodTagsField from "./foods/FoodTagsField.vue";

const props = defineProps<{
    food: Food;
    onResolve?: (v?: unknown) => void;
    onCancel?: () => void;
}>();

const tags = ref([...(props.food.tags ?? [])]);
const tagsField = ref<InstanceType<typeof FoodTagsField> | null>(null);

const save = useSetFoodTags();
async function submit() {
    if (save.isPending.value) return;
    tagsField.value?.commitDraft();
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
        <FoodTagsField ref="tagsField" v-model="tags" />
        <div class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-end">
            <Button variant="ghost" @click="props.onCancel?.()">Cancel</Button>
            <Button type="submit" variant="primary" :loading="save.isPending.value">Save tags</Button>
        </div>
    </form>
</template>
