import { computed } from "vue";
import { useCopyTimePlan, useRepeatTimeBlock, useUndoCopyTimePlan } from "~/api/time/mutations";
import type { CopyPair, TimeBlock } from "~/api/time/types";
import { toast } from "~/composables/toast/useToast";
import { copyMessage, repeatMessage } from "./domain/copyPlan";

export function useCopyPlan() {
    const copyPlan = useCopyTimePlan();
    const repeatBlock = useRepeatTimeBlock();
    const undo = useUndoCopyTimePlan();

    const report = (message: string, ids: number[]) =>
        toast.push({
            message,
            tone: ids.length ? "success" : "info",
            action: ids.length ? { label: "Undo", onClick: () => undo.mutate(ids) } : undefined,
        });

    /** True once something was copied. */
    async function copy(pairs: CopyPair[]): Promise<boolean> {
        try {
            const result = await copyPlan.mutateAsync(pairs);
            const ids = result.created_ids;
            report(copyMessage(result), ids);
            return ids.length > 0;
        } catch {
            return false; // The mutation's toast reports it.
        }
    }

    async function repeat(block: TimeBlock, byDays: number[]) {
        try {
            const created = await repeatBlock.mutateAsync({ id: block.id, byDays });
            report(repeatMessage(created, byDays.length), created.map((b) => b.id));
        } catch {
            // The mutation's toast reports it.
        }
    }

    return { repeat, copy, copying: computed(() => copyPlan.isPending.value) };
}
