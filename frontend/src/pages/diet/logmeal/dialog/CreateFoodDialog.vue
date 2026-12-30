<script setup lang="ts">
import { ref } from "vue";
import type { Food } from "~/api/diet/types";
import SearchList from "~/shared/SearchList.vue";
import FoodDisplay from "~/pages/diet/logmeal/components/FoodDisplay.vue";
import { useCreateFood } from "~/api/diet/mutations";
import { ChevronDown, ChevronUp } from "lucide-vue-next";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { Badge, Button, IconButton } from "~/shared/ui";
import FoodFormFields from "~/pages/diet/foods/FoodFormFields.vue";
import { useFoodForm } from "~/pages/diet/foods/useFoodForm";

const props = defineProps<{
    foodName?: string;
    onResolve: (food: Food) => void;
    onCancel?: () => void;
}>();

const form = useFoodForm({ name: props.foodName ?? "" });

const relatedOpen = ref(false);
const relatedFood = ref<Food | null>(null);

const createFoodMutation = useCreateFood();

function clearRelated() {
    relatedFood.value = null;
    relatedOpen.value = false;
}

async function onPickRelated(
    row: Food & { entry_kind?: string },
): Promise<boolean> {
    if (row.entry_kind === "composite") return false;
    relatedFood.value = row as Food;
    relatedOpen.value = false;
    return true;
}

const createFood = async () => {
    const input = form.build();
    if (!input) return;
    const food: Food = { ID: 0, ...input };

    try {
        const response = await createFoodMutation.mutateAsync({
            food,
            relatedFoodId: relatedFood.value?.ID,
        });
        if (response?.food) {
            props.onResolve(response.food);
        }
    } catch (error) {
        toast.push(getApiErrorMessage(error, "Could not create food"), "error");
    }
};
</script>

<template>
    <form class="flex flex-col gap-4 text-left" @submit.prevent="createFood">
        <FoodFormFields :form="form" />
        <div class="flex flex-col gap-2">
            <div class="flex items-center justify-between gap-2">
                <span class="min-w-0 flex-1 text-sm font-medium text-fg-muted"
                    >Related to existing food (optional)</span
                >
                <IconButton
                    :label="relatedOpen ? 'Hide related food search' : 'Search related food'"
                    variant="secondary"
                    size="sm"
                    :aria-expanded="relatedOpen"
                    aria-controls="related-search-panel"
                    @click="relatedOpen = !relatedOpen"
                >
                    <ChevronUp v-if="relatedOpen" class="size-5" />
                    <ChevronDown v-else class="size-5" />
                </IconButton>
            </div>
            <div
                v-if="relatedFood"
                class="flex items-center justify-between gap-2 rounded-control bg-surface-2 px-3 py-1"
            >
                <Badge tone="accent">Related</Badge>
                <span class="min-w-0 flex-1 truncate text-sm">{{ relatedFood.name }}</span>
                <Button variant="ghost" size="sm" @click="clearRelated">Clear</Button>
            </div>
            <div
                v-show="relatedOpen"
                id="related-search-panel"
                class="flex h-56 flex-col overflow-hidden rounded-control border border-line"
            >
                <SearchList
                    route="diet/meals/food/all"
                    :on-select="onPickRelated"
                    :display-component="FoodDisplay"
                />
            </div>
        </div>
        <Button
            type="submit"
            variant="primary"
            size="lg"
            block
            :loading="createFoodMutation.isPending.value"
        >
            Create
        </Button>
    </form>
</template>
