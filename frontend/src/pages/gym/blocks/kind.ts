import type { Component } from "vue";
import type { CreatePlanBlockBody, LogBlock, PlanBlock } from "~/api/workout/types";

export type UnfinishedLift = { key: string; exerciseId: number; name: string };

/** What one block type means in a plan and in a day's log. Anything all types share (label, order,
 *  frequency, done and skipped marks) stays with the callers. */
export type BlockKind = {
    label: string;
    icon: Component;

    planSummary: (b: PlanBlock) => string;
    /** Extra facts for a routine's card, beyond its exercise count. */
    planFacts: (b: PlanBlock) => string[];
    recreateFields: (b: PlanBlock) => Partial<CreatePlanBlockBody>;

    defaultLogName: (b: LogBlock) => string;
    logDetail: (b: LogBlock) => string | null;
    started: (b: LogBlock) => boolean;
    workDone: (b: LogBlock) => boolean;
    unfinishedLifts: (b: LogBlock) => UnfinishedLift[];
    hasBreakdown: (b: LogBlock) => boolean;
    /** Opened on the /gym card when nothing is up next. */
    opensByDefault: boolean;
};
