import type { ExerciseGroup, LogBlock } from "~/api/workout/types";
import { liftPreview, type LiftPreview } from "~/pages/gym/logging/exercise/domain/upNext";
import { formatSets } from "~/pages/gym/logging/domain/formatSets";

export type LiftRow = LiftPreview & {
    key: string;
    exerciseId: number;
    name: string;
    logged: boolean;
    skipped: boolean;
};

export const exerciseIdOf = (g: ExerciseGroup): number | null => g.planned?.ID ?? g.logged?.exercise_id ?? null;

export function liftRows(b: LogBlock): LiftRow[] {
    const skippedIds = new Set(b.skipped_exercise_ids ?? []);
    return (b.exercises ?? []).flatMap((g, i) => {
        const exerciseId = exerciseIdOf(g);
        if (exerciseId == null) return [];
        const sets = g.logged?.sets ?? [];
        const preview = liftPreview(g);
        return [
            {
                key: `lift-${b.id}-${exerciseId}-${i}`,
                exerciseId,
                name: g.planned?.name || g.logged?.exercise?.name || "Exercise",
                logged: sets.length > 0,
                skipped: sets.length === 0 && skippedIds.has(exerciseId),
                ...preview,
                detail: sets.length ? formatSets(sets) : preview.detail,
            },
        ];
    });
}
