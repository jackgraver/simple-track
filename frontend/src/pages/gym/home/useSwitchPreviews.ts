import { type QueryKey, useQueryClient } from "@tanstack/vue-query";
import { workoutKeys } from "~/api/workout/keys";
import { workoutQueries } from "~/api/workout/queries";
import type { WorkoutLogsPreviousResponse, WorkoutTimingOpts } from "~/api/workout/types";
import type { Ymd } from "~/utils/day";

/** What the Today card asks for its "usual for this plan" time. `days` has to match the server's `usualTimeDays`. */
export const usualTimeOpts = (planIds: number[], date: Ymd): WorkoutTimingOpts => ({ days: 90, planIds, before: date });

/** How long previews can miss a change made on another device. */
const MAX_AGE_MS = 1000 * 60 * 2;

/**
 * The day under each plan the user might pick, fetched while the menu is open so the pick can show at
 * once. Reopening the menu reuses them until the day or the programs change.
 */
export function useSwitchPreviews(date: () => Ymd) {
    const qc = useQueryClient();
    let previews = new Map<string, WorkoutLogsPreviousResponse | "loading">();
    let madeFrom = "";
    let madeAt = 0;
    const updatedAt = (queryKey: QueryKey) => qc.getQueryState(queryKey)?.dataUpdatedAt ?? 0;
    const keyOf = (planIds: number[]) => planIds.join(",");

    /** Call when the menu opens, before `load`. */
    function dropStale() {
        const source = [date(), updatedAt(workoutKeys.days.day(date())), updatedAt(workoutKeys.programs)].join();
        if (source === madeFrom && Date.now() - madeAt < MAX_AGE_MS) return;
        previews = new Map();
        madeFrom = source;
        madeAt = Date.now();
    }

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

    return { load, get, dropStale };
}
