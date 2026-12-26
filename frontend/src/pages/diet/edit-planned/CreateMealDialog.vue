<script setup lang="ts">
import { X } from "lucide-vue-next";
import { computed, ref, watch } from "vue";
import { useCreateSavedMeal } from "~/api/diet/mutations";
import type { SavedMeal } from "~/api/diet/types";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { formatInt } from "~/pages/diet/home/domain/dietDay";
import FoodDisplay from "~/pages/diet/logmeal/components/FoodDisplay.vue";
import MacroValues from "~/pages/diet/logmeal/components/MacroValues.vue";
import { itemMacros } from "~/pages/diet/logmeal/domain/mealCard";
import { itemLabel } from "~/pages/diet/logmeal/logmealItemFormat";
import { useEditableMeal } from "~/pages/diet/logmeal/useEditableMeal";
import { useFoodFilters } from "~/pages/diet/useFoodFilters";
import { useFoodTagAction } from "~/pages/diet/useFoodTagAction";
import SearchList from "~/shared/SearchList.vue";
import { Button, EmptyState, Field, IconButton, Input, NumberField, Overlay } from "~/shared/ui";

const foodFilters = useFoodFilters();
const foodTagAction = useFoodTagAction();

const open = defineModel<boolean>("open", { required: true });
/** The day "Save and add" adds to; null offers Save only. */
const props = defineProps<{ target: { label: string } | null }>();
const emit = defineEmits<{ created: [meal: SavedMeal, addToTarget: boolean] }>();

const { meal, totalMacros, pickFoodOrComposite, createFood, removeFood, setMealItemAmount, resetMeal } = useEditableMeal();
const nameTouched = ref(false);
watch(open, (o) => {
    if (o) {
        resetMeal();
        nameTouched.value = false;
    }
});

const name = computed({
    get: () => meal.value.name,
    set: (v: string) => (meal.value = { ...meal.value, name: v }),
});
const nameMissing = computed(() => !meal.value.name.trim());
const canSave = computed(() => !nameMissing.value && meal.value.items.length > 0);
const existing = computed(() => meal.value.items.map((i) => i.food_id));

const create = useCreateSavedMeal();
const savingAs = ref<"save" | "add" | null>(null);

async function save(addToTarget: boolean) {
    nameTouched.value = true;
    if (!canSave.value) return;
    savingAs.value = addToTarget ? "add" : "save";
    const items = meal.value.items.map((i) => ({
        food_id: i.food_id,
        amount: i.amount,
        group_id: i.group_id ?? "",
        group_label: i.group_label ?? "",
        composite_food_id: i.composite_food_id ?? null,
    }));
    try {
        const res = await create.mutateAsync({ name: meal.value.name.trim(), items });
        const saved: SavedMeal = {
            ID: res.saved_meal_id,
            name: meal.value.name.trim(),
            items: meal.value.items.map((i, n) => ({ ...i, ID: n, saved_meal_id: res.saved_meal_id })),
            planned_count: 0,
            last_planned_at: null,
        };
        emit("created", saved, addToTarget);
        toast.push(addToTarget && props.target ? `Created ${saved.name} and added it to ${props.target.label}` : `Created ${saved.name}`, "success");
        open.value = false;
    } catch (error) {
        toast.push(`Couldn't create the meal. ${getApiErrorMessage(error, "Something went wrong")}`, "error");
    } finally {
        savingAs.value = null;
    }
}
</script>

<template>
    <Overlay v-model:open="open" title="Create meal" size="lg">
        <div class="flex flex-col gap-4 lg:h-[60vh] lg:flex-row">
            <div class="flex min-h-0 flex-col gap-4 lg:w-1/2">
                <Field label="Name" :error="nameTouched && nameMissing ? 'Give it a name' : undefined">
                    <Input v-model="name" placeholder="e.g. Chicken and rice" enterkeyhint="done" @blur="nameTouched = true" />
                </Field>
                <div class="flex h-80 min-h-0 flex-col lg:h-auto lg:flex-1">
                    <SearchList
                        route="diet/meals/food/all"
                        :filters="foodFilters"
                        search-placeholder="Search, or try high:protein"
                        :row-action="foodTagAction"
                        flush
                        :on-select="pickFoodOrComposite"
                        :on-create="createFood"
                        :display-component="FoodDisplay"
                        :existing="existing"
                    />
                </div>
            </div>

            <section aria-label="In this meal" class="flex min-h-0 flex-col gap-3 rounded-card border border-line bg-surface-2 p-3 lg:w-1/2">
                <EmptyState v-if="!meal.items.length" title="No foods yet" description="Pick foods from the search to add them." />
                <ul v-else class="m-0 flex min-h-0 flex-1 list-none flex-col divide-y divide-line overflow-y-auto p-0">
                    <li v-for="(it, i) in meal.items" :key="`${it.food_id}-${i}`" class="flex flex-wrap items-center gap-2 py-2 lg:flex-nowrap">
                        <span class="flex min-w-0 flex-1 flex-col">
                            <span class="truncate text-sm font-medium text-fg">{{ it.food?.name ?? "Food" }}</span>
                            <span class="truncate text-xs text-fg-muted tabular-nums"
                                >{{ itemLabel(it) }} · {{ formatInt(itemMacros(it).calories) }} kcal</span
                            >
                        </span>
                        <div class="order-last w-full lg:order-none lg:w-36 lg:shrink-0">
                            <NumberField
                                :model-value="it.amount"
                                :label="`${it.food?.name ?? 'Food'} servings`"
                                :min="0"
                                :step="0.5"
                                :decimals="2"
                                @update:model-value="(v) => setMealItemAmount(i, v ?? 0)"
                            />
                        </div>
                        <IconButton :label="`Remove ${it.food?.name ?? 'food'}`" size="sm" @click="removeFood(i)">
                            <X class="size-4" />
                        </IconButton>
                    </li>
                </ul>
                <div class="flex flex-wrap items-baseline gap-x-3 border-t border-line pt-3 text-sm tabular-nums" aria-live="polite">
                    <span><span class="font-semibold text-fg">{{ formatInt(totalMacros.calories) }}</span> <span class="text-fg-muted">kcal</span></span>
                    <MacroValues :macros="totalMacros" />
                </div>
            </section>
        </div>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button
                :variant="target ? 'secondary' : 'primary'"
                :disabled="savingAs === 'add'"
                :loading="savingAs === 'save'"
                @click="save(false)"
                >{{ target ? "Save only" : "Save meal" }}</Button
            >
            <Button v-if="target" variant="primary" :disabled="savingAs === 'save'" :loading="savingAs === 'add'" @click="save(true)">
                Save and add to {{ target.label }}
            </Button>
        </template>
    </Overlay>
</template>
