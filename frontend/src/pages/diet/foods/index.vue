<script setup lang="ts">
import { computed, ref } from "vue";
import { Plus, Search } from "lucide-vue-next";
import type { Food } from "~/api/diet/types";
import { useMyFoods } from "~/api/diet/queries";
import { useDeleteFood } from "~/api/diet/mutations";
import { getApiErrorMessage } from "~/api/httpError";
import { isAdmin } from "~/composables/auth/session";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import CreateFoodDialog from "~/pages/diet/logmeal/dialog/CreateFoodDialog.vue";
import { SLOW_RESULTS_CLASS } from "~/composables/useServerSearch";
import {
    Badge,
    Button,
    Card,
    EmptyState,
    ErrorState,
    Input,
    List,
    ListRow,
    Page,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";
import EditFoodDialog, { type EditFoodResult } from "./EditFoodDialog.vue";

const text = ref("");
const foods = useMyFoods(text);
const deleteMut = useDeleteFood();

const rows = foods.items;
const showSkeleton = useDelayedFlag(() => foods.isPending.value);
const searching = computed(() => foods.q.value !== "");
const description = computed(() =>
    isAdmin.value
        ? "The global foods everyone can log, and your own."
        : "Foods you added. Only you see them; the global foods are kept by the admin.",
);

function serving(f: Food): string {
    const unit = f.serving_type === "g" ? "g" : f.serving_type ? ` ${f.serving_type}` : "";
    return `${f.serving_amount}${unit} · ${Math.round(f.calories)} kcal · ${Math.round(f.protein)}g protein`;
}

async function addFood() {
    await dialogManager.custom<Food>({ title: "New food", component: CreateFoodDialog });
}

async function edit(food: Food) {
    const result = await dialogManager.custom<EditFoodResult>({
        title: `Edit ${food.name}`,
        component: EditFoodDialog,
        componentProps: { food },
    });
    if (result === "delete") await remove(food);
}

async function remove(food: Food) {
    const ok = await dialogManager.confirm({
        title: `Delete ${food.name}?`,
        tone: "danger",
        message: food.is_global
            ? "Nobody can add it to new meals. Meals that already have it keep it."
            : "You can’t add it to new meals. Meals that already have it keep it.",
        confirmText: "Delete",
        cancelText: "Cancel",
    });
    if (!ok) return;
    try {
        await deleteMut.mutateAsync(food.ID);
        toast.push("Food deleted", "success");
    } catch (error) {
        toast.push(getApiErrorMessage(error, "Couldn’t delete the food"), "error");
    }
}
</script>

<template>
    <Page title="My foods" class="max-w-3xl pb-10">
        <template #actions>
            <Button variant="primary" @click="addFood">
                <template #icon-left><Plus class="size-4" /></template>
                New food
            </Button>
        </template>

        <p class="m-0 text-sm text-fg-muted">{{ description }}</p>

        <Input v-model="text" type="search" inputmode="search" placeholder="Search foods" aria-label="Search foods">
            <template #prefix><Search class="size-4" /></template>
        </Input>

        <Card padding="none">
            <ErrorState v-if="foods.isError.value" :error="foods.error.value" title="Couldn't load your foods" @retry="foods.refetch()" />
            <SkeletonList v-else-if="showSkeleton" :rows="5" :leading="false" />
            <EmptyState
                v-else-if="!foods.isPending.value && !rows.length && searching"
                title="No matching foods"
                description="Try another name, or add it as a new food."
            />
            <EmptyState
                v-else-if="!foods.isPending.value && !rows.length"
                title="No foods of your own yet"
                description="Foods you add while logging a meal, or here, show up in this list."
            >
                <template #action><Button @click="addFood">New food</Button></template>
            </EmptyState>
            <List v-else-if="rows.length" :class="foods.isSlow.value ? SLOW_RESULTS_CLASS : ''">
                <ListRow
                    v-for="f in rows"
                    :key="f.ID"
                    :pending="deleteMut.isPending.value && deleteMut.variables.value === f.ID"
                    @click="edit(f)"
                >
                    {{ f.name }}
                    <template #subtitle>{{ serving(f) }}</template>
                    <template v-if="isAdmin" #trailing>
                        <Badge :tone="f.is_global ? 'accent' : 'neutral'">{{ f.is_global ? "Global" : "Private" }}</Badge>
                    </template>
                </ListRow>
            </List>
        </Card>
        <Button
            v-if="foods.hasNextPage.value"
            variant="secondary"
            :loading="foods.isFetchingNextPage.value"
            @click="foods.fetchNextPage()"
        >
            Show more
        </Button>
    </Page>
</template>
