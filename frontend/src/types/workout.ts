import type { BaseModel } from "./diet";

export interface PlannedSet extends BaseModel {
    planned_exercise_id: number;
    reps: number;
    weight: number;
}

export interface PlannedExercise extends BaseModel {
    workout_plan_id: number;
    name: string;
    sets: PlannedSet[];
    threshold: number;
}

export interface WorkoutPlan extends BaseModel {
    name: string;
    workout_program_id?: number | null;
    day_of_week: number | null; // 0=Sunday, 1=Monday, ..., 6=Saturday, null=unassigned
    assigned_days?: number[];
    planned_cardio_type?: string;
    planned_cardio_minutes?: number;
    pre_mobility_items?: string[];
    post_mobility_items?: string[];
    blocks?: PlanBlock[];
    exercises: Exercise[];
}

export type BlockType = "mobility" | "lifts" | "cardio";

export interface PlanBlock {
    id: number;
    workout_plan_id: number;
    position: number;
    type: BlockType;
    label: string;
    mobility_items?: string[];
    cardio_type?: string | null;
    cardio_minutes?: number | null;
    exercises?: Exercise[];
}

export interface WorkoutProgram extends BaseModel {
    name: string;
    is_active: boolean;
    plans: WorkoutPlan[];
}

export interface PlannedCardio {
    type: string;
    minutes: number;
}

export interface LoggedSet extends BaseModel {
    logged_exercise_id: number;
    reps: number;
    weight: number;
    weight_setup: string;
    /** "left"/"right" for one side of a unilateral exercise; null/absent for a bilateral set. */
    side?: SetSide | null;
    /** Unilateral: the client_id of the side logged first, on both sides of a set number. */
    pair_id?: string | null;
    /** Client-generated uuid (POST /workout/sets). Null on sets logged before G1. */
    client_id?: string | null;
}

export type SetSide = "left" | "right";

export interface LoggedExercise extends BaseModel {
    workout_log_id: number;
    log_block_id?: number | null;
    exercise_id: number;
    exercise: Exercise;
    sets: LoggedSet[];
    notes: string;
    percent_change?: number;
    log_date?: string;
}

export interface Exercise extends BaseModel {
    name: string;
    rep_rollover: number;
    cues: string;
    load_type?: ExerciseLoadType;
    /** Logged one side at a time (each set is a left + right pair). */
    unilateral?: boolean;
    /** The signed-in user's own machine positions (seat, pad, pulley); null/absent means none. */
    machine_settings?: MachineSetting[] | null;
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

export interface Cardio extends BaseModel {
    workout_log_id: number;
    log_block_id?: number | null;
    minutes: number;
    type: string;
    notes: string;
}

export interface MobilityRoutine {
    title: string;
    items: string[];
}

export interface MobilityLogged extends MobilityRoutine {
    checked: string[];
}

export interface WorkoutLog extends BaseModel {
    date: string; // ISO string for time.Time
    workout_plan_id?: number | null;
    workout_plan?: WorkoutPlan | null;
    exercises: LoggedExercise[];
    cardio?: Cardio | null;
    pre_mobility_checked?: string[];
    post_mobility_checked?: string[];
}
