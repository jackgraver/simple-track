import type { Component } from "vue";
import type { CreatePlanBlockBody, LogBlock, PlanBlock } from "~/api/workout/types";

export type UnfinishedLift = { key: string; exerciseId: number; name: string };

/** What one block type means in a plan and in a day's log. Anything all types share (label, order,
 *  frequency, done and skipped marks) stays with the callers. */
export type BlockKind = {
    label: string;
    icon: Component;

    /** What a plan block holds: "3 exercises", "Bike, 15 min". */
    planSummary: (b: PlanBlock) => string;
    /** Extra facts for a routine's card, beyond its exercise count. */
    planFacts: (b: PlanBlock) => string[];
    /** This type's own fields for creating the block again after a delete. */
    recreate: (b: PlanBlock) => Partial<CreatePlanBlockBody>;

    /** The name of an unlabelled log block. */
    logName: (b: LogBlock) => string;
    logDetail: (b: LogBlock) => string | null;
    started: (b: LogBlock) => boolean;
    workDone: (b: LogBlock) => boolean;
    /** Exercises to mark skipped when the workout is finished with this block under way. */
    unfinished: (b: LogBlock) => UnfinishedLift[];
    /** Whether the /gym card has rows to show under the block. */
    hasBreakdown: (b: LogBlock) => boolean;
    /** Opened on the /gym card when nothing is up next. */
    opensByDefault: boolean;
};
