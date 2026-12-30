import { useQueryClient } from "@tanstack/vue-query";
import { workoutQueries } from "~/api/workout/queries";
import type { WorkoutLogsPreviousResponse, WorkoutTimingOpts } from "~/api/workout/types";
import type { Ymd } from "~/utils/day";

/** What the Today card asks for its "usual for this plan" time. */
export const usualTimeOpts = (planIds: number[], date: Ymd): WorkoutTimingOpts => ({ days: 90, planIds, before: date });

/**
 * The day under each plan the user might pick, fetched while the menu is open so the pick can show at
 * once. Dropped on `reset`, because anything logged in between would be missing from them.
 */
export function useSwitchPreviews(date: () => Ymd) {
    const qc = useQueryClient();
    let previews = new Map<string, Promise<void> | WorkoutLogsPreviousResponse>();

    function load(planIds: number[]) {
        const target = previews;
        const key = planIds.join(",");
        if (target.has(key)) return;
        const day = date();
        target.set(
            key,
            qc.fetchQuery(workoutQueries.switchPreview(day, planIds)).then(
                (preview) => void target.set(key, preview),
                () => void target.delete(key),
            ),
        );
        if (planIds.length) void qc.prefetchQuery(workoutQueries.timing(usualTimeOpts(planIds, day)));
    }

    function get(planIds: number[]): WorkoutLogsPreviousResponse | undefined {
        const found = previews.get(planIds.join(","));
        return found instanceof Promise ? undefined : found;
    }

    return { load, get, reset: () => void (previews = new Map()) };
}
