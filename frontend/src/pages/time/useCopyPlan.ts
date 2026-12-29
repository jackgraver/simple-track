import { computed } from "vue";
import { useCopyTimePlan, useUndoCopyTimePlan } from "~/api/time/mutations";
import type { CopyPair } from "~/api/time/types";
import { toast } from "~/composables/toast/useToast";
import { copyMessage } from "./domain/copyPlan";

export function useCopyPlan() {
    const copyPlan = useCopyTimePlan();
    const undo = useUndoCopyTimePlan();

    /** True once something was copied. */
    async function copy(pairs: CopyPair[]): Promise<boolean> {
        try {
            const result = await copyPlan.mutateAsync(pairs);
            const ids = result.created_ids;
            toast.push({
                message: copyMessage(result),
                tone: ids.length ? "success" : "info",
                action: ids.length ? { label: "Undo", onClick: () => undo.mutate(ids) } : undefined,
            });
            return ids.length > 0;
        } catch {
            return false; // The mutation's toast reports it.
        }
    }

    return { copy, copying: computed(() => copyPlan.isPending.value) };
}
