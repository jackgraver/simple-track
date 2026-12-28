import { Dumbbell } from "lucide-vue-next";
import type { BlockKind } from "../kind";
import { plural } from "../plural";
import { liftRows } from "./rows";

export const liftsKind: BlockKind = {
    label: "Lifts",
    icon: Dumbbell,

    planSummary: (b) => plural(b.exercises?.length ?? 0, "exercise"),
    planFacts: () => [],
    recreateFields: (b) => {
        const exercises = b.exercises ?? [];
        return {
            exercise_ids: exercises.map((e) => e.ID),
            exercise_frequency: Object.fromEntries(
                exercises.filter((e) => (e.frequency?.every_n ?? 1) > 1).map((e) => [e.ID, e.frequency!]),
            ),
        };
    },

    defaultLogName: () => liftsKind.label,
    logDetail: (b) => {
        const groups = b.exercises ?? [];
        if (!groups.length) return "No exercises yet";
        const logged = groups.filter((g) => (g.logged?.sets.length ?? 0) > 0);
        const skipped = liftRows(b).filter((l) => l.skipped).length;
        if (!logged.length && !skipped) return plural(groups.length, "exercise");
        const parts = [`${logged.length} of ${groups.length} done`];
        if (skipped) parts.push(`${skipped} skipped`);
        return parts.join(" · ");
    },
    started: (b) => (b.exercises ?? []).some((g) => (g.logged?.sets.length ?? 0) > 0),
    workDone: (b) => {
        const rows = liftRows(b);
        return rows.some((l) => l.logged) && rows.every((l) => l.logged || l.skipped);
    },
    unfinishedLifts: (b) => liftRows(b).filter((l) => !l.logged && !l.skipped),
    hasBreakdown: (b) => !!b.exercises?.length,
    opensByDefault: true,
};
