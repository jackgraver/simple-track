import { useQueryClient } from "@tanstack/vue-query";
import { workoutQueries } from "~/api/workout/queries";
import type { WorkoutLogsPreviousResponse, WorkoutTimingOpts } from "~/api/workout/types";
import type { Ymd } from "~/utils/day";

/** What the Today card asks for its "usual for this plan" time. `days` has to match the server's `usualTimeDays`. */
export const usualTimeOpts = (planIds: number[], date: Ymd): WorkoutTimingOpts => ({ days: 90, planIds, before: date });

/**
 * The day under each plan the user might pick, fetched while the menu is open so the pick can show at
 * once. Dropped on `reset`, because anything logged in between would be missing from them.
 */
export function useSwitchPreviews(date: () => Ymd) {
    const qc = useQueryClient();
    let previews = new Map<string, WorkoutLogsPreviousResponse | "loading">();
    const keyOf = (planIds: number[]) => planIds.join(",");

    /** Each option is a set of plan ids (empty: a rest day). */
    async function load(options: number[][]) {
        const target = previews;
        const missing = options.filter((ids) => !target.has(keyOf(ids)));
        if (!missing.length) return;
        for (const ids of missing) target.set(keyOf(ids), "loading");
        const day = date();
        try {
            const loaded = await qc.fetchQuery(workoutQueries.switchPreviews(day, missing));
            missing.forEach((ids, i) => {
                const preview = loaded[i];
                if (!preview) return void target.delete(keyOf(ids));
                target.set(keyOf(ids), preview.day);
                if (preview.timing) qc.setQueryData(workoutQueries.timing(usualTimeOpts(ids, day)).queryKey, preview.timing);
            });
        } catch {
            // Without a preview a pick waits for the save, so this isn't worth an error.
            for (const ids of missing) target.delete(keyOf(ids));
        }
    }

    function get(planIds: number[]): WorkoutLogsPreviousResponse | undefined {
        const found = previews.get(keyOf(planIds));
        return found === "loading" ? undefined : found;
    }

    return { load, get, reset: () => void (previews = new Map()) };
}
