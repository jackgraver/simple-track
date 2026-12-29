import type { WallTime, Ymd } from "~/utils/day";

export type TimeCategory = {
    id: number;
    name: string;
    /** `chart-1..5`, or 0 for grey. */
    color: number;
    /** Not offered for new blocks; old ones keep it. */
    archived: boolean;
};

export type TimeKind = "planned" | "actual";

/** Blocks of one kind never overlap. */
export type TimeBlock = {
    id: number;
    kind: TimeKind;
    category_id: number;
    label: string;
    starts_at: WallTime;
    ends_at: WallTime;
    /** The planned block a logged one fulfilled. */
    planned_block_id: number | null;
};

export type TimeBlockInput = Omit<TimeBlock, "id">;

/** Adds the plan of day `from` to day `to`. */
export type CopyPair = { from: Ymd; to: Ymd };

/** `skipped`: blocks left out because something was planned at that time. */
export type CopyResult = { created_ids: number[]; skipped: number };

export type TimeCategoryInput = Partial<Omit<TimeCategory, "id">>;
