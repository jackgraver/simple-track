import { computed, toValue, type MaybeRefOrGetter } from "vue";
import { useCopyPlannedPairs, useUndoPlannedCopy } from "~/api/diet/mutations";
import { useMonthPlannedSummaries } from "~/api/diet/queries";
import type { CopyMode, MonthPlannedSummary } from "~/api/diet/types";
import { toast } from "~/composables/toast/useToast";
import { monthKey } from "~/pages/diet/home/domain/dietDay";
import { dateAtDietDayOffset, ymdForDayOffset } from "~/utils/dateUtil";
import { useDelayedFlag } from "~/shared/ui";
import type { OffsetPair } from "./domain/copyWeeks";

/**
 * Which of `offsets` have planned meals, from one summary per month they span. `hasMeals` counts logged
 * ones (a copy takes them); `planned` doesn't (keep/replace ignore them). Fetches only while `enabled`.
 */
export function usePlannedDays(offsets: MaybeRefOrGetter<number[]>, enabled: MaybeRefOrGetter<boolean> = true) {
    const months = computed(() => [...new Set(toValue(offsets).map((o) => monthKey(dateAtDietDayOffset(o))))]);
    const summaries = useMonthPlannedSummaries(months, enabled);
    const loading = computed(() => toValue(enabled) && summaries.value.some((q) => q.isPending));
    const failed = computed(() => summaries.value.find((q) => q.isError));
    const byMonth = computed(() => new Map(months.value.map((m, i) => [m, summaries.value[i]?.data])));
    const countAt = (o: number, pick: (s: MonthPlannedSummary) => number[]) => {
        const d = dateAtDietDayOffset(o);
        const s = byMonth.value.get(monthKey(d));
        return s ? (pick(s)[d.getDate() - 1] ?? 0) : 0;
    };
    const days = (pick: (s: MonthPlannedSummary) => number[]) =>
        computed(() => new Set(toValue(offsets).filter((o) => countAt(o, pick) > 0)));
    return {
        planned: days((s) => s.unlogged),
        hasMeals: days((s) => s.all),
        /** Logged meals included. */
        mealCount: (offset: number) => countAt(offset, (s) => s.all),
        loading,
        failed,
        showSkeleton: useDelayedFlag(loading),
        retry: () => summaries.value.forEach((q) => q.isError && q.refetch()),
    };
}

/** Sends the copy and offers Undo in the toast. Resolves true when it went through. */
export function useCopySubmit() {
    const copy = useCopyPlannedPairs();
    const undo = useUndoPlannedCopy();
    async function submit(pairs: OffsetPair[], mode: CopyMode, failText: string): Promise<boolean> {
        if (!pairs.length) return false;
        const days = pairs.map((p) => ({ from_date: ymdForDayOffset(p.from), to_date: ymdForDayOffset(p.to) }));
        try {
            const res = await copy.mutateAsync({ pairs: days, mode });
            toast.push({
                message: `Copied to ${res.filled_days} ${res.filled_days === 1 ? "day" : "days"}`,
                tone: "success",
                action: {
                    label: "Undo",
                    onClick: () =>
                        undo.mutate(res, {
                            onSuccess: () => toast.push("Copy undone"),
                            onError: () => toast.push("Couldn't undo the copy", "error"),
                        }),
                },
            });
            return true;
        } catch {
            toast.push(failText, "error");
            return false;
        }
    }
    return { submit, pending: copy.isPending };
}

const short = (o: number) => dateAtDietDayOffset(o).toLocaleDateString(undefined, { month: "short", day: "numeric" });

/** "Fills 3 days, Jan 22 – Jan 30 · keeps 1 already planned". */
export function copySummary(r: { pairs: OffsetPair[]; replace: number; keep: number }, picked: number): string {
    if (!picked) return "Pick the days to copy to.";
    if (!r.pairs.length) return "Nothing to copy: the source days have no meals, or every picked day keeps its own.";
    const targets = r.pairs.map((p) => p.to);
    const n = r.pairs.length;
    const parts = [`${r.replace ? "Changes" : "Fills"} ${n} ${n === 1 ? "day" : "days"}, ${short(Math.max(...targets))} – ${short(Math.min(...targets))}`];
    if (r.keep) parts.push(`keeps ${r.keep} already planned`);
    if (r.replace) parts.push(`replaces ${r.replace}`);
    return parts.join(" · ");
}
