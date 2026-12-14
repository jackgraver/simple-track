<script setup lang="ts">
import { ref } from "vue";
import type { Food } from "~/api/diet/types";
import SearchList from "~/shared/SearchList.vue";
import FoodDisplay from "~/pages/diet/logmeal/components/FoodDisplay.vue";
import { useCreateFood } from "~/api/diet/mutations";
import { ChevronDown, ChevronUp } from "lucide-vue-next";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { Badge, Button, Field, IconButton, Input, Select } from "~/shared/ui";

const props = defineProps<{
    foodName?: string;
    onResolve: (food: Food) => void;
    onCancel?: () => void;
}>();

type NumInput = number | string;

const name = ref(props.foodName ?? "");
const macros = ref<Record<"calories" | "protein" | "carbs" | "fat" | "fiber", NumInput>>({
    calories: "",
    protein: "",
    carbs: "",
    fat: "",
    fiber: "",
});
const servingKind = ref<"Grams" | "Unit">("Grams");
const servingSize = ref<NumInput>(100);
const piecesPerServing = ref<NumInput>(1);
const sizeError = ref("");

const relatedOpen = ref(false);
const relatedFood = ref<Food | null>(null);

const createFoodMutation = useCreateFood();
const servingOptions = [
    { label: "Grams", value: "Grams" },
    { label: "Unit", value: "Unit" },
];
const macroFields = [
    { key: "calories", label: "Calories" },
    { key: "protein", label: "Protein (g)" },
    { key: "carbs", label: "Carbs (g)" },
    { key: "fat", label: "Fat (g)" },
    { key: "fiber", label: "Fiber (g)" },
] as const;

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

/** A typed number, or null when blank or not a finite number. */
function parseNum(v: NumInput): number | null {
    if (typeof v === "number") return Number.isFinite(v) ? v : null;
    const t = v.trim().replace(",", ".");
    if (t === "") return null;
    const n = Number(t);
    return Number.isFinite(n) ? n : null;
}

function positiveOrNull(v: NumInput): number | null {
    const n = parseNum(v);
    return n != null && n > 0 ? n : null;
}

const createFood = async () => {
    const grams = servingKind.value === "Grams";
    const amount = positiveOrNull(grams ? servingSize.value : piecesPerServing.value);
    if (grams && amount == null) {
        sizeError.value = "Enter the serving size in grams";
        return;
    }
    sizeError.value = "";
    const m = macros.value;
    const food: Food = {
        ID: 0,
        name: name.value.trim(),
        serving_type: grams ? "g" : "",
        serving_amount: amount ?? 1,
        calories: Math.max(0, parseNum(m.calories) ?? 0),
        protein: Math.max(0, parseNum(m.protein) ?? 0),
        carbs: Math.max(0, parseNum(m.carbs) ?? 0),
        fat: Math.max(0, parseNum(m.fat) ?? 0),
        fiber: Math.max(0, parseNum(m.fiber) ?? 0),
    };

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
        <Field label="Food name" required>
            <Input v-model="name" required autocomplete="off" />
        </Field>
        <div class="grid grid-cols-2 gap-4">
            <Field label="Serving type">
                <Select v-model="servingKind" :options="servingOptions" />
            </Field>
            <Field v-if="servingKind === 'Grams'" label="Serving amount" required :error="sizeError">
                <Input v-model="servingSize" type="number" inputmode="decimal" min="0" required>
                    <template #suffix>g</template>
                </Input>
            </Field>
            <Field v-else label="Serving amount">
                <Input v-model="piecesPerServing" type="number" inputmode="decimal" min="0" placeholder="1" />
            </Field>
        </div>
        <div class="grid grid-cols-2 gap-4 lg:grid-cols-5">
            <Field v-for="f in macroFields" :key="f.key" :label="f.label">
                <Input v-model="macros[f.key]" type="number" inputmode="decimal" min="0" placeholder="0" />
            </Field>
        </div>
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
