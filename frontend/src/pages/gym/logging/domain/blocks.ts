import type { BlockType, LogBlock } from "~/api/workout/types";
import { BLOCK_KINDS } from "~/pages/gym/blocks/kinds";

export type BlockStep = {
    key: string;
    id: number;
    type: BlockType;
    name: string;
    done: boolean;
    skipped: boolean;
    detail: string | null;
};

export const blockName = (b: LogBlock): string => b.label.trim() || BLOCK_KINDS[b.type].defaultLogName(b);

export const blockDetail = (b: LogBlock): string | null => BLOCK_KINDS[b.type].logDetail(b);

export const blockDone = (b: LogBlock): boolean => b.done_at != null;
export const blockSkipped = (b: LogBlock): boolean => !blockDone(b) && b.skipped_at != null;
export const blockSettled = (b: LogBlock): boolean => blockDone(b) || blockSkipped(b);

export const blockStarted = (b: LogBlock): boolean => blockDone(b) || BLOCK_KINDS[b.type].started(b);

export const blockWorkDone = (b: LogBlock): boolean => BLOCK_KINDS[b.type].workDone(b);

export const onlyBlock = (blocks: readonly LogBlock[]): LogBlock | null => (blocks.length === 1 ? blocks[0]! : null);

export type BlockSettle = { blockId: number; done?: true; skipped?: true; skipExerciseIds?: number[] };
export type FinishPlan = { confirm: SkippedSummary | null; settle: BlockSettle[] };

function settleOf(b: LogBlock): { settle: BlockSettle; skipped: SkippedItem[] } {
    const kind = BLOCK_KINDS[b.type];
    const name = blockName(b);
    const asBlock: SkippedItem = { key: `block-${b.id}`, name, kind: name === kind.label ? "" : kind.label };
    if (!blockStarted(b)) return { settle: { blockId: b.id, skipped: true }, skipped: [asBlock] };
    const left = kind.unfinishedLifts(b);
    if (!left.length) return { settle: { blockId: b.id, done: true }, skipped: [] };
    return {
        settle: { blockId: b.id, done: true, skipExerciseIds: [...(b.skipped_exercise_ids ?? []), ...left.map((l) => l.exerciseId)] },
        skipped: left.map((l) => ({ key: l.key, name: l.name, kind: "Exercise" })),
    };
}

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
