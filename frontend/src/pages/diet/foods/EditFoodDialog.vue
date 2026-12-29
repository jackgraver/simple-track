<script setup lang="ts">
import { ref } from "vue";
import type { Food } from "~/api/diet/types";
import { useUpdateFood } from "~/api/diet/mutations";
import { getApiErrorMessage } from "~/api/httpError";
import { isAdmin } from "~/composables/auth/session";
import { toast } from "~/composables/toast/useToast";
import { announce, Button, Toggle } from "~/shared/ui";
import FoodFormFields from "./FoodFormFields.vue";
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

async function save() {
    const input = form.build();
    if (!input) return;
    try {
        await update.mutateAsync({
            id: props.food.ID,
            input: isAdmin.value ? { ...input, is_global: isGlobal.value } : input,
        });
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
        <div v-if="isAdmin" class="flex flex-col gap-1">
            <Toggle v-model="isGlobal" label="Global (everyone can use it)" />
            <p class="m-0 text-xs text-fg-muted">
                A global food stays global while someone else has it in a meal, saved meal or recipe.
            </p>
        </div>
        <div class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-between">
            <Button variant="danger" :disabled="update.isPending.value" @click="props.onResolve('delete')">
                Delete
            </Button>
            <Button type="submit" variant="primary" :loading="update.isPending.value">Save</Button>
        </div>
    </form>
</template>
