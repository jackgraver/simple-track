import { StretchHorizontal } from "lucide-vue-next";
import type { LogBlock } from "~/api/workout/types";
import type { BlockKind } from "../kind";
import { plural } from "../plural";

function progress(b: LogBlock): { checked: number; total: number } {
    const items = b.mobility_items ?? [];
    const ticked = new Set(b.mobility_checked ?? []);
    return { checked: items.filter((i) => ticked.has(i)).length, total: items.length };
}

export const mobilityKind: BlockKind = {
    label: "Mobility",
    icon: StretchHorizontal,

    planSummary: (b) => plural(b.mobility_items?.length ?? 0, "move"),
    planFacts: () => [],
    recreateFields: (b) => ({ mobility_items: b.mobility_items ?? [] }),

    defaultLogName: () => mobilityKind.label,
    logDetail: (b) => {
        const { checked, total } = progress(b);
        if (!total) return "No items";
        if (checked > 0) return `${checked} of ${total} done`;
        return b.done_at ? "Done" : plural(total, "item");
    },
    started: (b) => progress(b).checked > 0,
    workDone: (b) => {
        const { checked, total } = progress(b);
        return total > 0 && checked === total;
    },
    unfinishedLifts: () => [],
    hasBreakdown: (b) => !!b.mobility_items?.length,
    opensByDefault: false,
};
