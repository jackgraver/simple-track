import type { BlockType, Frequency as GoFrequency, WorkoutLogBlock, WorkoutPlanBlock } from "./blocks.gen";
import type { Ymd } from "~/utils/day";

export type { BlockType };

/**
 * A generated type `G` without the fields in `Drop` and with those in `Fix` retyped, for what tygo can't
 * express. A field named here that no longer exists in Go is a type error.
 */
type FromGo<G, Drop extends keyof G, Fix extends { [K in keyof Fix]: K extends keyof G ? unknown : never }> = Omit<
    G,
    Drop | keyof Fix
> &
    Fix;

export interface PlannedSet {
    ID: number;
    planned_exercise_id: number;
    reps: number;
    weight: number;
}

export interface PlannedExercise {
    ID: number;
    workout_plan_id: number;
    name: string;
    sets: PlannedSet[];
    threshold: number;
}

export interface WorkoutPlan {
    ID: number;
    /** Set on a plan a day still has although it was deleted since. */
    DeletedAt?: string | null;
    name: string;
    workout_program_id?: number | null;
    day_of_week: number | null; // 0=Sunday, 1=Monday, ..., 6=Saturday, null=unassigned
    assigned_days?: number[];
    assigned_at?: Record<number, string>;
    /** Older cached rows may lack these; treat missing as plain weekly. */
    schedule_kind?: ScheduleKind;
    schedule_every?: number;
    schedule_anchor?: Ymd | null;
    blocks?: PlanBlock[];
    exercises: Exercise[];
}

/** By hand: tygo types it as string, because the Go constants (UnitWeek) don't start with the type's name. */
export type FrequencyUnit = "session" | "week" | "month";

/**
 * In sessions, an item is due on session k (1-based) of its routine when (k - 1) % every_n ==
 * every_offset. In weeks (Sunday to Saturday) or months, it's due on the first session of each period p
 * (counted from the epoch) where p % every_n == every_offset. A missing unit means sessions.
 */
export type Frequency = FromGo<GoFrequency, never, { every_unit?: FrequencyUnit }>;

/** `GET /workout/plans/:id/sessions`: the routine's next session number and when it was last trained. */
export interface PlanSessions {
    next_session: number;
    last_on: Ymd | null;
}

/**
 * How often a routine comes round. weekly: on its weekdays every `every` weeks, counted from the week
 * holding `anchor`. every_n_days: every `every` days from `anchor`, weekdays ignored. monthly: the
 * `every`-th (1-5) of its weekdays in each month.
 */
export type ScheduleKind = "weekly" | "every_n_days" | "monthly";

export interface PlanSchedule {
    kind: ScheduleKind;
    every: number;
    anchor: Ymd | null;
}

/** `GET /workout/schedule`: YYYY-MM-DD to the ids of the active program's routines due that day, in order. */
export interface ScheduleRange {
    days: Record<Ymd, number[]>;
}

export type PlanBlock = FromGo<
    WorkoutPlanBlock,
    "Owner" | "created_at" | "updated_at",
    { frequency?: Frequency }
>;

export interface WorkoutProgram {
    ID: number;
    name: string;
    is_active: boolean;
    plans: WorkoutPlan[];
}

export interface PlannedCardio {
    type: string;
    minutes: number;
}

export interface LoggedSet {
    ID: number;
    CreatedAt: string;
    logged_exercise_id: number;
    reps: number;
    weight: number;
    /** Plate text (e.g. "45 + 2×10"), still written for plate-loaded sets; parsed for old sets. */
    weight_setup: string;
    /** Plates the set was lifted with (plate-loaded exercises). Null before migration 0029. */
    plate_setup?: PlateSetup | null;
    /** "left"/"right" for one side of a unilateral exercise; null/absent for a bilateral set. */
    side?: SetSide | null;
    /** Unilateral: the client_id of the side logged first, on both sides of a set number. */
    pair_id?: string | null;
    /** Client-generated uuid (POST /workout/sets). Null on sets logged before G1. */
    client_id?: string | null;
}

export type SetSide = "left" | "right";

export type PlateMode = "per_side" | "total";

/** How a set was loaded: `plates` maps a plate's weight ("45", "2.5") to its count (per side in
 *  per_side mode). `base` is the bar/sled weight at the time. */
export interface PlateSetup {
    base: number;
    mode: PlateMode;
    plates: Record<string, number>;
}

export interface LoggedExercise {
    ID: number;
    workout_log_id: number;
    log_block_id?: number | null;
    exercise_id: number;
    exercise: Exercise;
    sets: LoggedSet[];
    notes: string;
    percent_change?: number;
    log_date?: string;
}

export interface Exercise {
    ID: number;
    name: string;
    rep_rollover: number;
    cues: string;
    load_type?: ExerciseLoadType;
    /** Logged one side at a time (each set is a left + right pair). */
    unilateral?: boolean;
    /** The signed-in user's own machine positions (seat, pad, pulley); null/absent means none. */
    machine_settings?: MachineSetting[] | null;
    /** The signed-in user's own setup notes (`cues` are shared with everyone); "" means none. */
    setup_notes?: string;
    /** The signed-in user's bar/sled/starting weight; null means the load type's default (see shared/plates/plates.ts). */
    base_weight?: number | null;
    /** The signed-in user's weight change per step; null means 5 lb. */
    weight_step?: number | null;
    /** Only on a plan block's exercises: how often it comes up in that routine. */
    frequency?: Frequency;
    /** Exercises are shared: only their creator (or an admin) may change the shared fields. */
    can_edit?: boolean;
    created_by?: number;
}

export interface MachineSetting {
    label: string;
    value: string;
}

export type ExerciseLoadType =
    | "plate_loaded_with_bar"
    | "plate_loaded_without_bar"
    | "plate_loaded_total"
    | "weight_stack"
    | "free_weights";

export const DEFAULT_EXERCISE_LOAD_TYPE: ExerciseLoadType =
    "plate_loaded_with_bar";

export interface Cardio {
    ID: number;
    CreatedAt: string;
    workout_log_id: number;
    log_block_id?: number | null;
    minutes: number;
    type: string;
    notes: string;
}

export interface WorkoutLog {
    ID: number;
    date: Ymd;
    workout_plan_id?: number | null;
    workout_plan?: WorkoutPlan | null;
    workout_plans?: WorkoutPlan[];
    exercises: LoggedExercise[];
    cardio?: Cardio | null;
}

export type ExerciseGroup = {
    planned?: Exercise;
    logged?: LoggedExercise;
    previous?: LoggedExercise;
    max?: LoggedExercise;
    /** Just added: the server hasn't sent its previous/max yet, so "no history" isn't known. */
    historyLoading?: boolean;
};

/** One block of the day's workout, in order (`GET /workout/logs/previous` -> `blocks`). */
export type LogBlock = FromGo<
    WorkoutLogBlock,
    "Owner" | "created_at" | "updated_at",
    { plan_block_id: number | null; done_at: string | null; skipped_at?: string | null }
> & {
    exercises?: ExerciseGroup[];
    planned_cardio?: PlannedCardio;
    cardio?: Cardio | null;
};

/** Inclusive. */
export type WorkoutActivityRange = {
    start: Ymd;
    end: Ymd;
};

export type WorkoutActivityResponse = {
    active_dates: Ymd[];
    day_plans?: Record<Ymd, string[]>;
    range: WorkoutActivityRange;
    mode: string;
};

export type DurationStat = {
    count: number;
    avg_seconds: number;
    median_seconds: number;
};

export type WorkoutTimingStats = {
    days: number;
    start: Ymd;
    workout: DurationStat;
    set_interval: DurationStat;
    transition: DurationStat;
    exercises: { exercise_id: number; name: string; set_interval: DurationStat; transition: DurationStat }[];
    excluded_workouts: number;
};

/** The day under plans it could switch to, and their usual time (none for a rest day). */
export type SwitchPreview = { day: WorkoutLogsPreviousResponse; timing: WorkoutTimingStats | null };

export type WorkoutLogsPreviousResponse = {
    day: WorkoutLog;
    planned_exercises: ExerciseGroup[];
    blocks: LogBlock[];
    /** Plan blocks and exercises left out of this day because they only come up every few sessions. */
    not_due?: NotDueItem[];
};

export interface NotDueItem {
    plan_id: number;
    /** The plan block's id, for a whole block; absent for one exercise. */
    block_id?: number;
    block_type?: BlockType;
    exercise_id?: number;
    name: string;
    every_unit?: FrequencyUnit;
    /** In sessions: sessions of the routine until it's due again (1 = next session). */
    next_in?: number;
    /** In weeks or months: the first day of the period it next comes up in. */
    next_on?: Ymd;
}

export type SavedLogBlock = Omit<LogBlock, "exercises" | "planned_cardio" | "cardio">;

export type LogSetResponse = { exercise: LoggedExercise; set: LoggedSet; created: boolean; first_set_of_day: boolean };
export type UpdateSetResponse = { exercise: LoggedExercise; set: LoggedSet };
export type DeleteSetResponse = {
    success: boolean;
    deleted: boolean;
    logged_exercise_id: number;
    exercise_removed: boolean;
};

/** One page of the exercise picker search (`GET /workout/exercises/all`, ranked by the server). */
export type ExerciseSearchPage = {
    exercises: Exercise[];
    /** Rows matching the query (all of them, not just this page). */
    total?: number;
};

export type WorkoutActivityOpts = {
    mode: "year" | "rolling";
    weeks: number | null;
    days: number | null;
};

export type WorkoutTimingOpts = {
    days: number;
    planIds: readonly number[];
    /** Only logs dated before it. */
    before: Ymd | null;
};

export type ProgressionEntry = {
    date: Ymd;
    weight: number;
    reps: number;
    /** Unilateral sides: each side is its own entry; pairs collapse to one set (see `normalizeEntries`). */
    side?: SetSide | null;
    pair_id?: string | null;
    client_id?: string | null;
};

export type PlanBlockConfig = {
    label?: string;
    mobility_items?: string[];
    cardio_type?: string;
    cardio_minutes?: number;
    frequency?: Frequency;
};

export type CreatePlanBlockBody = PlanBlockConfig & {
    type: BlockType;
    /** Insert here (0 = first); omitted appends. With `exercise_ids` this recreates a deleted block. */
    position?: number;
    exercise_ids?: number[];
    /** By exercise id, for exercises in `exercise_ids` that aren't every session. */
    exercise_frequency?: Record<number, Frequency>;
};

export type ExerciseInput = {
    name: string;
    rep_rollover: number;
    cues: string;
    load_type?: ExerciseLoadType;
    /** Omitted: false on create, the current value on update. */
    unilateral?: boolean;
};

/** The caller's own settings for a shared exercise. Omitted fields are left alone; an empty
 *  `machine_settings` clears them, a null weight resets it to the default. */
export type ExerciseSettings = {
    machine_settings?: MachineSetting[];
    /** "" clears them. */
    setup_notes?: string;
    base_weight?: number | null;
    weight_step?: number | null;
};

export type LogSetBody = {
    client_id: string;
    date: Ymd;
    exercise_id: number;
    log_block_id?: number;
    reps: number;
    weight: number;
    weight_setup: string;
    plate_setup?: PlateSetup;
    side?: SetSide;
    pair_id?: string;
};
