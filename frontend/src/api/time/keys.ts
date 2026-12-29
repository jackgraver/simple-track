import type { Ymd } from "~/utils/day";

export const timeKeys = {
    categories: ["time", "categories"] as const,
    allBlocks: ["time", "blocks"] as const,
    blocks: (from: Ymd, to: Ymd) => ["time", "blocks", from, to] as const,
};

export const timeMutationKeys = {
    saveCategory: ["time", "mutation", "save-category"] as const,
    saveBlock: ["time", "mutation", "save-block"] as const,
    moveBlock: ["time", "mutation", "move-block"] as const,
    copyPlan: ["time", "mutation", "copy-plan"] as const,
    repeatBlock: ["time", "mutation", "repeat-block"] as const,
    undoCopy: ["time", "mutation", "undo-copy"] as const,
    removeBlock: ["time", "mutation", "remove-block"] as const,
};
