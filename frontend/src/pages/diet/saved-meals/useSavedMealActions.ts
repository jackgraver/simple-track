import { ref } from "vue";
import { useCreateSavedMeal, useDeleteSavedMeal, usePreviewSavedMealDelete } from "~/api/diet/mutations";
import type { SavedMeal } from "~/api/diet/types";
import { getApiErrorMessage } from "~/api/httpError";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import { EDIT_SAVED_TYPE } from "~/pages/diet/logmeal/logmealMode";
import { withDietDayOffsetQuery } from "~/utils/dateUtil";
import { useSavedFlash } from "~/shared/ui";
import { copyName, itemsPayload } from "./domain/savedMeals";

export const editSavedMealTo = (sm: SavedMeal) => ({
    name: "diet-log",
    query: withDietDayOffsetQuery(0, { type: EDIT_SAVED_TYPE, id: String(sm.ID) }),
});

export function useSavedMealActions() {
    const create = useCreateSavedMeal();
    const preview = usePreviewSavedMealDelete();
    const del = useDeleteSavedMeal();
    const saved = useSavedFlash();
    /** Ids with a duplicate or delete in flight. */
    const busy = ref(new Set<number>());

    async function run(id: number, fn: () => Promise<void>) {
        if (busy.value.has(id)) return;
        busy.value = new Set(busy.value).add(id);
        try {
            await fn();
        } finally {
            const next = new Set(busy.value);
            next.delete(id);
            busy.value = next;
        }
    }

    const duplicate = (sm: SavedMeal, all: SavedMeal[]) =>
        run(sm.ID, async () => {
            const name = copyName(sm.name, all.map((m) => m.name));
            try {
                const created = await create.mutateAsync({ name, items: itemsPayload(sm.items) });
                saved.flash(`Added ${name}`, created.saved_meal_id);
            } catch (err) {
                toast.push(getApiErrorMessage(err, `Couldn’t duplicate ${sm.name}`), "error");
            }
        });

    const remove = (sm: SavedMeal) =>
        run(sm.ID, async () => {
            let planned: number;
            try {
                planned = (await preview.mutateAsync(sm.ID)).reference_count;
            } catch {
                return;
            }
            const ok = await dialogManager.confirm({
                title: `Delete ${sm.name}?`,
                message:
                    planned > 0
                        ? `It’s planned ${planned === 1 ? "once" : `${planned} times`} and not logged yet. Those planned meals are removed too. Logged meals stay.`
                        : "Meals you already logged stay.",
                confirmText: "Delete",
                cancelText: "Cancel",
                tone: "danger",
            });
            if (!ok) return;
            try {
                await del.mutateAsync({ savedMealId: sm.ID, force: true });
                toast.push(`Deleted ${sm.name}`, "success");
            } catch {
                // useDeleteSavedMeal toasts the failure.
            }
        });

    return { busy, isSaved: saved.isSaved, duplicate, remove };
}
