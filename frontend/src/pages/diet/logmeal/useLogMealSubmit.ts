import { getApiErrorMessage } from "~/api/httpError";
import { computed, type ComputedRef, type Ref } from "vue";
import type { Meal } from "~/api/diet/types";
import { toast } from "~/composables/toast/useToast";
import { announce, useSavedFlash } from "~/shared/ui";
import {
    useCreateMeal,
    useCreateSavedMeal,
    useLogEditedMeal,
    useUpdateLoggedMeal,
    useUpdateSavedMeal,
} from "~/api/diet/mutations";
import { EDIT_VARIANT } from "./logmealMode";
import type { EditMealVariant } from "./logmealMode";
import { emptyMeal } from "./useEditableMeal";
import type { Ymd } from "~/utils/day";

type DraftStorage = {
    clearAndPause: () => void;
};

export function useLogMealSubmit(options: {
    meal: Ref<Meal>;
    /** The day shown, `YYYY-MM-DD`. */
    date: ComputedRef<Ymd>;
    editVariant: ComputedRef<EditMealVariant | null>;
    routeMealId: ComputedRef<number>;
    mealLogDayId: ComputedRef<number | undefined>;
    draftStorage: DraftStorage;
}) {
    const createMealMutation = useCreateMeal();
    const createSavedMealMutation = useCreateSavedMeal();
    const logEditedMealMutation = useLogEditedMeal();
    const updateLoggedMealMutation = useUpdateLoggedMeal();
    const updateSavedMealMutation = useUpdateSavedMeal();

    const saved = useSavedFlash();

    function resetAfterDraftSubmit() {
        options.draftStorage.clearAndPause();
        options.meal.value = emptyMeal();
    }

    async function logMealToDay(saveToLibrary: boolean) {
        const mealToCreate = { ...options.meal.value, ID: 0 };
        try {
            await createMealMutation.mutateAsync({
                meal: mealToCreate,
                log: { date: options.date.value, saveToLibrary },
            });
            // The day view shows the log, but nothing on it says the meal is in the library too.
            if (saveToLibrary) toast.push("Meal logged and saved for later!", "success");
            else announce("Meal logged");
            resetAfterDraftSubmit();
        } catch (error: unknown) {
            const message =
                getApiErrorMessage(error, "Something went wrong");
            toast.push("Log meal failed! " + message, "error");
        }
    }

    async function saveSavedMealTemplate() {
        const name = options.meal.value.name.trim();
        if (!name || options.meal.value.items.length === 0) {
            toast.push("Add a name and at least one food.", "error");
            return;
        }
        try {
            await createSavedMealMutation.mutateAsync({
                name,
                items: options.meal.value.items.map((i) => ({
                    food_id: i.food_id,
                    amount: i.amount,
                    group_id: i.group_id ?? "",
                    group_label: i.group_label ?? "",
                    composite_food_id: i.composite_food_id ?? null,
                })),
            });
            saved.flash("Meal saved");
            resetAfterDraftSubmit();
        } catch (error: unknown) {
            const message =
                getApiErrorMessage(error, "Something went wrong");
            toast.push("Could not save meal. " + message, "error");
        }
    }

    function requireDayId(): number | null {
        const dayId = options.mealLogDayId.value;
        if (!dayId) toast.push("This day hasn't loaded yet. Try again in a moment.", "error");
        return dayId ?? null;
    }

    async function logEditedMeal() {
        const dayId = requireDayId();
        if (!dayId) return;
        const mealToLog = { ...options.meal.value, ID: 0 };
        const plannedSourceMealId =
            options.editVariant.value === EDIT_VARIANT.planned &&
            options.routeMealId.value !== 0
                ? options.routeMealId.value
                : undefined;
        try {
            await logEditedMealMutation.mutateAsync({
                meal: mealToLog,
                plannedSourceMealId,
                dayId,
            });
            announce("Meal logged");
        } catch (error: unknown) {
            const message =
                getApiErrorMessage(error, "Something went wrong");
            toast.push("Log Edited Failed! " + message, "error");
        }
    }

    async function updateLoggedMeal() {
        const dayId = requireDayId();
        if (!dayId) return;
        const mealToUpdate = { ...options.meal.value, ID: 0 };
        try {
            await updateLoggedMealMutation.mutateAsync({
                meal: mealToUpdate,
                oldMealId: options.routeMealId.value,
                dayId,
            });
            announce("Meal updated");
        } catch (error: unknown) {
            const message =
                getApiErrorMessage(error, "Something went wrong");
            toast.push("Update Failed! " + message, "error");
        }
    }

    async function saveEditedSavedMeal() {
        const name = options.meal.value.name.trim();
        if (!name || options.meal.value.items.length === 0) {
            toast.push("Add a name and at least one food.", "error");
            return;
        }
        if (options.routeMealId.value === 0) return;
        try {
            await updateSavedMealMutation.mutateAsync({
                savedMealId: options.routeMealId.value,
                name,
                items: options.meal.value.items.map((i) => ({
                    food_id: i.food_id,
                    amount: i.amount,
                    group_id: i.group_id ?? "",
                    group_label: i.group_label ?? "",
                    composite_food_id: i.composite_food_id ?? null,
                })),
            });
            saved.flash("Meal saved");
        } catch (error: unknown) {
            const message =
                getApiErrorMessage(error, "Something went wrong");
            toast.push("Could not update saved meal. " + message, "error");
        }
    }

    return {
        justSaved: computed(() => saved.isSaved()),
        logMealToDay,
        saveSavedMealTemplate,
        logEditedMeal,
        updateLoggedMeal,
        saveEditedSavedMeal,
    };
}
