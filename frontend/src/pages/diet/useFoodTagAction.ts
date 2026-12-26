import { Tag } from "lucide-vue-next";
import { computed } from "vue";
import type { Food } from "~/api/diet/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { useShareAccess } from "~/composables/sharing/owners";
import EditFoodTagsDialog from "./EditFoodTagsDialog.vue";

/** The food picker's "Edit tags" row button, for those who may change this person's tags. */
export function useFoodTagAction() {
    const access = useShareAccess();
    return computed(() =>
        access.can("diet.plans")
            ? {
                  icon: Tag,
                  label: (food: Food) => `Edit tags for ${food.name}`,
                  shows: (row: { entry_kind?: string }) => row.entry_kind !== "composite",
                  run: (food: Food) =>
                      void dialogManager.custom({
                          title: `Tags for ${food.name}`,
                          component: EditFoodTagsDialog,
                          componentProps: { food },
                      }),
              }
            : undefined,
    );
}
