<script setup lang="ts">
import { computed } from "vue";
import { Button, Input } from "~/shared/ui";
import StarRating from "./StarRating.vue";
import { type DishDraft, dishFromDraft, type NewDish } from "./domain/dishDraft";
import { parsePrice } from "./domain/price";

defineProps<{ loading?: boolean }>();
const draft = defineModel<DishDraft>("draft", { required: true });
const emit = defineEmits<{ add: [dish: NewDish] }>();

const dish = computed(() => dishFromDraft(draft.value));

function submit() {
    if (dish.value) emit("add", dish.value);
}
</script>

<template>
    <form class="flex flex-col gap-3 lg:flex-row lg:items-center" novalidate @submit.prevent="submit">
        <Input v-model="draft.name" data-autofocus class="flex-1" aria-label="Dish name" placeholder="Add a dish you had" autocomplete="off" enterkeyhint="done" />
        <div class="flex items-center justify-between gap-3">
            <StarRating v-model="draft.rating" size="md" label="New dish rating" />
            <Input
                v-model="draft.price"
                class="w-20 min-w-0"
                aria-label="Dish price"
                placeholder="$"
                inputmode="decimal"
                autocomplete="off"
                :aria-invalid="parsePrice(draft.price) === undefined"
            />
            <Button type="submit" :disabled="!dish" :loading>Add</Button>
        </div>
    </form>
</template>
