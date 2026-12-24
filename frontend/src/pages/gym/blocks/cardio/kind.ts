import { HeartPulse } from "lucide-vue-next";
import type { LogBlock } from "~/api/workout/types";
import type { BlockKind } from "../kind";

const isLogged = (b: LogBlock) => (b.cardio?.minutes ?? 0) > 0;

export const cardioKind: BlockKind = {
    label: "Cardio",
    icon: HeartPulse,

    planSummary: (b) => {
        const minutes = b.cardio_minutes ? `${b.cardio_minutes} min` : "";
        return [b.cardio_type?.trim(), minutes].filter(Boolean).join(", ") || "Not set";
    },
    planFacts: (b) => {
        const type = b.cardio_type?.trim();
        if (!type) return [];
        return [b.cardio_minutes ? `${type} ${b.cardio_minutes} min` : type];
    },
    recreate: (b) => ({ cardio_type: b.cardio_type ?? "", cardio_minutes: b.cardio_minutes ?? 0 }),

    logName: (b) => b.cardio?.type || b.planned_cardio?.type || cardioKind.label,
    logDetail: (b) => {
        if (isLogged(b)) return `${b.cardio?.minutes} min`;
        return b.planned_cardio?.minutes ? `${b.planned_cardio.minutes} min planned` : null;
    },
    started: isLogged,
    workDone: isLogged,
    unfinished: () => [],
    hasBreakdown: () => false,
    opensByDefault: false,
};
