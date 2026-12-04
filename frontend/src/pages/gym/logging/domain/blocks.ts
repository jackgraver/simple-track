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
    detail: string | null;
};

export type LiftRow = LiftPreview & {
    key: string;
    exerciseId: number;
    name: string;
    logged: boolean;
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

export function blockWorkDone(b: LogBlock): boolean {
    switch (b.type) {
        case "lifts": {
            const rows = liftRows(b);
            return rows.length > 0 && rows.every((l) => l.logged);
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

export type FinishPlan = { confirm: SkippedSummary | null; markDone: number | null };

export function finishPlan(blocks: readonly LogBlock[]): FinishPlan {
    const only = onlyBlock(blocks);
    if (only && only.done_at == null) {
        if (!blockStarted(only)) return { confirm: null, markDone: null };
        return { confirm: blockWorkDone(only) ? null : skippedSummary(blocks), markDone: only.id };
    }
    const summary = skippedSummary(blocks);
    return { confirm: summary && blocks.some((b) => b.done_at != null) ? summary : null, markDone: null };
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
                ...preview,
                detail: sets.length ? formatSets(sets) : preview.detail,
            },
        ];
    });
}

export type SkippedItem = { key: string; name: string; kind: string };
export type SkippedSummary = { heading: string; items: SkippedItem[] };

function unfinishedParts(b: LogBlock): SkippedItem[] {
    switch (b.type) {
        case "lifts":
            return liftRows(b)
                .filter((l) => !l.logged)
                .map((l) => ({ key: l.key, name: l.name, kind: "Exercise" }));
        case "mobility": {
            const ticked = new Set(b.mobility_checked ?? []);
            return (b.mobility_items ?? []).filter((i) => !ticked.has(i)).map((i) => ({ key: `move-${b.id}-${i}`, name: i, kind: "Move" }));
        }
        case "cardio":
            return (b.cardio?.minutes ?? 0) > 0 ? [] : [{ key: `cardio-${b.id}`, name: blockName(b), kind: blockTypeLabel.cardio }];
    }
}

export function skippedSummary(blocks: readonly LogBlock[]): SkippedSummary | null {
    const open = blocks.filter((b) => b.done_at == null);
    if (!open.length) return null;
    const asBlocks = (): SkippedItem[] =>
        open.map((b) => {
            const name = blockName(b);
            return { key: `block-${b.id}`, name, kind: name === blockTypeLabel[b.type] ? "" : blockTypeLabel[b.type] };
        });
    if (open.length > 1) return { heading: `These ${open.length} blocks aren't done:`, items: asBlocks() };
    const parts = unfinishedParts(open[0]);
    if (!parts.length) return { heading: "This block isn't marked done:", items: asBlocks() };
    return { heading: `Still left in ${blockName(open[0])}:`, items: parts };
}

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
