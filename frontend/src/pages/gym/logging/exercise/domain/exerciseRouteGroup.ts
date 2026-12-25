import type { RouteLocationNormalizedLoaded } from "vue-router";
import type { LogBlock } from "~/api/workout/types";
import type { ExerciseGroup } from "../../store/useWorkoutStore";
import { exerciseIdOf } from "~/pages/gym/blocks/lifts/rows";

function positiveInt(raw: unknown): number | null {
    const str = Array.isArray(raw) ? raw[0] : raw;
    const n = Number.parseInt(String(str ?? ""), 10);
    return Number.isFinite(n) && n > 0 ? n : null;
}

export function parseExerciseIdParam(route: Pick<RouteLocationNormalizedLoaded, "params">): number | null {
    return positiveInt(route.params.id);
}

/** The log block an exercise or cardio page writes to: `?block=` on an exercise, `:block` on cardio. */
export function parseBlockRef(route: Pick<RouteLocationNormalizedLoaded, "params" | "query">): number | null {
    return positiveInt(route.params.block ?? route.query.block);
}

export type BlockExercise = { block: LogBlock; group: ExerciseGroup };

/** The exercise in `blockId`, else in the first lifts block that has it. */
export function findBlockExercise(
    blocks: readonly LogBlock[],
    exerciseId: number,
    blockId: number | null,
): BlockExercise | null {
    const candidates = blockId != null ? blocks.filter((b) => b.id === blockId) : blocks.filter((b) => b.type === "lifts");
    for (const block of candidates) {
        const group = block.exercises?.find((g) => exerciseIdOf(g) === exerciseId);
        if (group) return { block, group };
    }
    return null;
}
