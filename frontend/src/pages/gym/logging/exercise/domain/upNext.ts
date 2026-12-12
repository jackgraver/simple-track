import type { MachineSetting } from "~/api/workout/types";
import type { ExerciseGroup } from "../../store/useWorkoutStore";
import { formatSets } from "../../domain/formatSets";
import { initialWeight } from "./loggedSetDefaults";
import { getWeightProgression } from "./weightProgression";
import { weightStepFor } from "~/shared/plates/plates";
import { formatWeightDelta, overloadStatus, visibleMachineSettings, type OverloadStatus } from "./liveLogging";
import { sideStarts } from "./sideStarts";
import { defaultFirstSide, setsForProgression } from "./unilateral";

export type LiftPreview = {
    /** The weight the logging screen will open with (after any auto-increase); null when unknown. */
    weight: number | null;
    overload: OverloadStatus;
    /** "Last 100 lb × 10, 10", or "No history". "Loading…" while a just-added exercise's history is on its way. */
    detail: string;
    machineSettings: MachineSetting[];
};

/** Same rule the logging screen applies on open: last session's final set weight, plus the weight
 *  step if earned (see `sessionOutcome`). */
export function openingWeight(group: ExerciseGroup): number {
    const step = weightStepFor(group.planned ?? group.logged?.exercise ?? group.previous?.exercise);
    // Unilateral history counts one set per pair (its weaker side), as on the logging screen.
    const previous = setsForProgression(group.previous?.sets);
    const { weight } = initialWeight(group.logged?.sets, previous);
    if (group.logged?.sets?.length) return weight;
    // Sides last lifted at different weights: the first side opens at its own.
    const starts = sideStarts(group.previous?.sets, group.previous?.exercise?.rep_rollover, step);
    if (starts) {
        const first = starts[defaultFirstSide(group.previous?.sets)];
        return first.progression?.nextWeight ?? first.weight;
    }
    const progression = getWeightProgression(previous, group.previous?.exercise?.rep_rollover, step);
    return progression?.nextWeight ?? weight;
}

export function liftPreview(group: ExerciseGroup): LiftPreview {
    if (group.historyLoading) return { weight: null, overload: { kind: "none" }, detail: "Loading…", machineSettings: [] };
    const weight = openingWeight(group);
    const rollover = group.planned?.rep_rollover ?? group.previous?.exercise?.rep_rollover;
    const last = formatSets(group.previous?.sets);
    return {
        weight: weight > 0 ? weight : null,
        overload: overloadStatus(setsForProgression(group.previous?.sets), rollover, weight),
        detail: last ? `Last ${last}` : "No history",
        machineSettings: visibleMachineSettings(group.planned?.machine_settings ?? group.logged?.exercise?.machine_settings),
    };
}

/** The row's second line: "100 lb · Seat 4 · Pad 2", or the weight and `detail` when there are no settings. */
export function upNextSubtitle(item: Pick<LiftPreview, "weight" | "machineSettings" | "detail">): string {
    const settings = item.machineSettings
        .slice(0, 3)
        .map((s) => `${s.label} ${s.value.trim() || "—"}`)
        .join(" · ");
    return [item.weight != null ? `${item.weight} lb` : null, settings || item.detail].filter(Boolean).join(" · ");
}

/** "↑ +5 lb" when the opening weight is up on last time (success tone when it was earned). */
export function overloadBadge(item: Pick<LiftPreview, "overload">): { text: string; tone: "success" | "neutral" } | null {
    const o = item.overload;
    if (o.kind !== "up") return null;
    return { text: `${o.earned ? "↑ " : ""}${formatWeightDelta(o.delta)}`, tone: o.earned ? "success" : "neutral" };
}
