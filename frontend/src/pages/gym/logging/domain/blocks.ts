import type { BlockType, ExerciseGroup, LogBlock } from "~/api/workout/api";
import { liftPreview, type LiftPreview } from "../exercise/domain/upNext";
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
    skipped: boolean;
    detail: string | null;
};

export type LiftRow = LiftPreview & {
    key: string;
    exerciseId: number;
    name: string;
    logged: boolean;
    skipped: boolean;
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
            const skipped = liftRows(b).filter((l) => l.skipped).length;
            const skippedNote = skipped ? ` · ${skipped} skipped` : "";
            if (!logged.length) return `${plural(groups.length, "exercise")}${skippedNote}`;
            return `${logged.length} of ${plural(groups.length, "exercise")} · ${plural(sets, "set")}${skippedNote}`;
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

export const blockDone = (b: LogBlock): boolean => b.done_at != null;
export const blockSkipped = (b: LogBlock): boolean => !blockDone(b) && b.skipped_at != null;
export const blockSettled = (b: LogBlock): boolean => blockDone(b) || blockSkipped(b);

export function blockStarted(b: LogBlock): boolean {
    if (b.done_at != null) return true;
    if (b.type === "lifts") return (b.exercises ?? []).some((g) => (g.logged?.sets.length ?? 0) > 0);
    if (b.type === "cardio") return (b.cardio?.minutes ?? 0) > 0;
    return mobilityProgress(b).checked > 0;
}

export function blockWorkDone(b: LogBlock): boolean {
    switch (b.type) {
        case "lifts": {
            const rows = liftRows(b);
            return rows.some((l) => l.logged) && rows.every((l) => l.logged || l.skipped);
        }
        case "mobility": {
            const { checked, total } = mobilityProgress(b);
            return total > 0 && checked === total;
        }
        case "cardio":
            return (b.cardio?.minutes ?? 0) > 0;
    }
}

export const onlyBlock = (blocks: readonly LogBlock[]): LogBlock | null => (blocks.length === 1 ? blocks[0]! : null);

export type BlockSettle = { blockId: number; done?: true; skipped?: true; skipExerciseIds?: number[] };
export type FinishPlan = { confirm: SkippedSummary | null; settle: BlockSettle[] };

function settleOf(b: LogBlock): { settle: BlockSettle; skipped: SkippedItem[] } {
    const name = blockName(b);
    const asBlock: SkippedItem = { key: `block-${b.id}`, name, kind: name === blockTypeLabel[b.type] ? "" : blockTypeLabel[b.type] };
    if (!blockStarted(b)) return { settle: { blockId: b.id, skipped: true }, skipped: [asBlock] };
    if (b.type !== "lifts") return { settle: { blockId: b.id, done: true }, skipped: [] };
    const left = liftRows(b).filter((l) => !l.logged && !l.skipped);
    if (!left.length) return { settle: { blockId: b.id, done: true }, skipped: [] };
    return {
        settle: { blockId: b.id, done: true, skipExerciseIds: [...(b.skipped_exercise_ids ?? []), ...left.map((l) => l.exerciseId)] },
        skipped: left.map((l) => ({ key: l.key, name: l.name, kind: "Exercise" })),
    };
}

/** Finish settles every open block: started ones are done (their unlogged lifts skipped), the rest skipped. Nothing started at all just leaves. */
export function finishPlan(blocks: readonly LogBlock[]): FinishPlan {
    const open = blocks.filter((b) => !blockSettled(b));
    if (!open.length || !blocks.some(blockStarted)) return { confirm: null, settle: [] };
    const parts = open.map(settleOf);
    const items = parts.flatMap((p) => p.skipped);
    const confirm = items.length ? { heading: items.length === 1 ? "This will be marked skipped:" : `These ${items.length} will be marked skipped:`, items } : null;
    return { confirm, settle: parts.map((p) => p.settle) };
}

export function buildBlockSteps(blocks: readonly LogBlock[]): BlockStep[] {
    return blocks.map((b) => ({
        key: `block-${b.id}`,
        id: b.id,
        type: b.type,
        name: blockName(b),
        done: blockDone(b),
        skipped: blockSkipped(b),
        detail: blockDetail(b),
    }));
}

export function nextBlockIndex(steps: readonly { done: boolean; skipped?: boolean }[]): number {
    return steps.findIndex((s) => !s.done && !s.skipped);
}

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

export type SkippedItem = { key: string; name: string; kind: string };
export type SkippedSummary = { heading: string; items: SkippedItem[] };

export function blockRoutines(
    plans: { name: string; blocks?: { id: number }[] }[],
    blocks: { id: number; plan_block_id?: number | null }[],
): Record<number, string> {
    if (plans.length < 2) return {};
    const byPlanBlock = new Map(plans.flatMap((p) => (p.blocks ?? []).map((b) => [b.id, p.name] as const)));
    const out: Record<number, string> = {};
    for (const b of blocks) {
        const name = b.plan_block_id == null ? undefined : byPlanBlock.get(b.plan_block_id);
        if (name) out[b.id] = name;
    }
    return out;
}

/** What the day skipped: whole blocks, then single lifts in blocks that weren't skipped. */
export function skippedNames(blocks: readonly LogBlock[]): string[] {
    return blocks.flatMap((b) => (blockSkipped(b) ? [blockName(b)] : liftRows(b).filter((l) => l.skipped).map((l) => l.name)));
}
