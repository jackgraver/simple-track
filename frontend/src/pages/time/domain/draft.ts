import type { TimeBlock, TimeBlockInput, TimeKind } from "~/api/time/types";
import type { Ymd } from "~/utils/day";
import { minutesOn, wallTimeOn } from "./timeDay";

/** A block being added (no id) or edited, in minutes on the page's day. */
export type BlockDraft = {
    id?: number;
    kind: TimeKind;
    categoryId: number | null;
    label: string;
    from: number;
    to: number;
    plannedBlockId: number | null;
};

export function draftOf(block: TimeBlock, day: Ymd): BlockDraft {
    return {
        id: block.id,
        kind: block.kind,
        categoryId: block.category_id,
        label: block.label,
        from: minutesOn(day, block.starts_at),
        to: minutesOn(day, block.ends_at),
        plannedBlockId: block.planned_block_id,
    };
}

export function payloadOf(draft: BlockDraft, categoryId: number, day: Ymd): TimeBlockInput {
    return {
        kind: draft.kind,
        category_id: categoryId,
        label: draft.label.trim(),
        starts_at: wallTimeOn(day, draft.from),
        ends_at: wallTimeOn(day, draft.to),
        planned_block_id: draft.plannedBlockId,
    };
}

/** The other block of the same kind that `draft` would overlap. */
export function overlapOf(draft: BlockDraft, blocks: TimeBlock[], day: Ymd): TimeBlock | undefined {
    const [start, end] = [wallTimeOn(day, draft.from), wallTimeOn(day, draft.to)];
    return blocks.find((b) => b.kind === draft.kind && b.id !== draft.id && b.starts_at < end && b.ends_at > start);
}
