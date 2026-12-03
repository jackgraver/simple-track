import type { BlockType, ExerciseGroup, LogBlock } from "~/api/workout/api";
import type { MachineSetting } from "~/types/workout";
import type { OverloadStatus } from "../exercise/domain/liveLogging";
import { liftPreview } from "../exercise/domain/upNext";
import { formatSets } from "./formatSets";

export const blockTypeLabel: Record<BlockType, string> = {
    mobility: "Mobility",
    lifts: "Lifts",
    cardio: "Cardio",
};

export type BlockStep = {
    key: string;
    id: number;
    type: BlockType;
    name: string;
    done: boolean;
    detail: string | null;
};

export type LiftRow = {
    key: string;
    exerciseId: number;
    name: string;
    logged: boolean;
    /** Today's sets once logged, else last session. */
    detail: string;
    weight: number | null;
    overload: OverloadStatus;
    machineSettings: MachineSetting[];
};

export const exerciseIdOf = (g: ExerciseGroup): number | null => g.planned?.ID ?? g.logged?.exercise_id ?? null;

const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

export function blockName(b: LogBlock): string {
    const label = b.label.trim();
    if (label) return label;
    if (b.type === "cardio") return b.cardio?.type || b.planned_cardio?.type || blockTypeLabel.cardio;
    return blockTypeLabel[b.type];
}

export function mobilityProgress(b: LogBlock): { checked: number; total: number } {
    const items = b.mobility_items ?? [];
    const ticked = new Set(b.mobility_checked ?? []);
    return { checked: items.filter((i) => ticked.has(i)).length, total: items.length };
}

export function blockDetail(b: LogBlock): string | null {
    switch (b.type) {
        case "lifts": {
            const groups = b.exercises ?? [];
            if (!groups.length) return "No exercises yet";
            const logged = groups.filter((g) => (g.logged?.sets.length ?? 0) > 0);
            const sets = logged.reduce((n, g) => n + (g.logged?.sets.length ?? 0), 0);
            if (!logged.length) return plural(groups.length, "exercise");
            return `${logged.length} of ${plural(groups.length, "exercise")} · ${plural(sets, "set")}`;
        }
        case "cardio": {
            const minutes = b.cardio?.minutes ?? 0;
            if (minutes > 0) return `${minutes} min`;
            return b.planned_cardio?.minutes ? `${b.planned_cardio.minutes} min planned` : null;
        }
        case "mobility": {
            const { checked, total } = mobilityProgress(b);
            if (!total) return "No items";
            return checked > 0 ? `${checked} of ${total} done` : plural(total, "item");
        }
    }
}

export function blockStarted(b: LogBlock): boolean {
    if (b.done_at != null) return true;
    if (b.type === "lifts") return (b.exercises ?? []).some((g) => (g.logged?.sets.length ?? 0) > 0);
    if (b.type === "cardio") return (b.cardio?.minutes ?? 0) > 0;
    return mobilityProgress(b).checked > 0;
}

export function buildBlockSteps(blocks: readonly LogBlock[]): BlockStep[] {
    return blocks.map((b) => ({
        key: `block-${b.id}`,
        id: b.id,
        type: b.type,
        name: blockName(b),
        done: b.done_at != null,
        detail: blockDetail(b),
    }));
}

export function nextBlockIndex(steps: readonly { done: boolean }[]): number {
    return steps.findIndex((s) => !s.done);
}

export function liftRows(b: LogBlock): LiftRow[] {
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
                detail: sets.length ? formatSets(sets) : preview.detail,
                weight: preview.weight,
                overload: preview.overload,
                machineSettings: preview.machineSettings,
            },
        ];
    });
}
