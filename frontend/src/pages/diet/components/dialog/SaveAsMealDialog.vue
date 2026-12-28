<script setup lang="ts">
import { TriangleAlert } from "lucide-vue-next";
import { computed, ref } from "vue";
import { useCreateSavedMeal } from "~/api/diet/mutations";
import { useSavedMeals } from "~/api/diet/queries";
import type { Meal } from "~/api/diet/types";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { macroLine, mealMacros } from "~/pages/diet/home/domain/dietDay";
import { itemsPayload, sameFoodsAs } from "~/pages/diet/saved-meals/domain/savedMeals";
import { Button, Field, Input, useSavedFlash } from "~/shared/ui";

const props = defineProps<{
    meal: Meal;
    onResolve?: (v?: unknown) => void;
    onCancel?: () => void;
}>();

const name = ref(props.meal.name.trim());
const touched = ref(false);
const missing = computed(() => !name.value.trim());

const { data: savedMeals } = useSavedMeals();
const twin = computed(() => sameFoodsAs(props.meal.items, savedMeals.value ?? []));

const create = useCreateSavedMeal();
const saved = useSavedFlash();
async function submit() {
    touched.value = true;
    if (missing.value || create.isPending.value || saved.isSaved()) return;
    const n = name.value.trim();
    try {
        await create.mutateAsync({ name: n, items: itemsPayload(props.meal.items) });
        if (await saved.hold(`Saved ${n}`)) props.onResolve?.(true);
    } catch (err) {
        toast.push(getApiErrorMessage(err, "Couldn’t save the meal"), "error");
    }
}
</script>

<template>
    <form class="flex flex-col gap-4 text-left" @submit.prevent="submit">
        <p class="m-0 text-sm text-fg-muted tabular-nums">
            {{ meal.items.length }} {{ meal.items.length === 1 ? "food" : "foods" }} · {{ macroLine(mealMacros(meal)) }}
        </p>
        <Field label="Name" hint="Pick a name you'll find again when planning." :error="touched && missing ? 'Give it a name' : undefined">
            <Input v-model="name" autocomplete="off" enterkeyhint="done" @blur="touched = true" />
        </Field>
        <p v-if="twin && !saved.isSaved()" class="m-0 flex items-start gap-2 rounded-control bg-surface-2 px-3 py-2 text-sm text-fg" role="status">
            <TriangleAlert class="mt-0.5 size-4 shrink-0 text-warn" aria-hidden="true" />
            <span>Already saved as <span class="font-medium">{{ twin.name }}</span>, with the same foods. Saving makes a second one.</span>
        </p>
        <div class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-end">
            <Button variant="ghost" @click="props.onCancel?.()">Cancel</Button>
            <Button type="submit" variant="primary" :loading="create.isPending.value" :done="saved.isSaved()">{{ saved.isSaved() ? "Saved" : "Save meal" }}</Button>
        </div>
    </form>
</template>
