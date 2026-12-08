/** Dates are "YYYY-MM-DD" strings in the user's progress timezone. */
export type Day = string;

export type PhaseKind = 'cut' | 'gain' | 'maintain';

export type ProgressSettings = {
    /** 0 = Sunday … 6 = Saturday. */
    week_starts_on: number;
    timezone: string;
    /** False until the user saves; the values are then the defaults. */
    saved: boolean;
};

export type Phase = {
    ID: number;
    kind: PhaseKind;
    started_on: Day;
    ended_on: Day | null;
    target_rate_lbs: number;
    target_weight_lbs: number | null;
    note: string;
    reason: string;
    end_reason: string;
};

export type PhaseInput = {
    kind?: PhaseKind;
    started_on?: Day;
    target_rate_lbs?: number;
    target_weight_lbs?: number;
    clear_target_weight?: boolean;
    note?: string;
    reason?: string;
};

export type LiftGoal = {
    ID: number;
    exercise_id: number;
    exercise_name: string;
    weight_lbs: number;
    reps: number;
    position: number;
    note: string;
};

export type LiftGoalInput = {
    exercise_id?: number;
    weight_lbs?: number;
    reps?: number;
    position?: number;
    note?: string;
};

export type HabitTarget = {
    ID: number;
    effective_from: Day;
    steps_per_day: number | null;
    cardio_minutes_per_week: number | null;
    sessions_per_week: number | null;
    reason: string;
};

export type HabitTargetInput = {
    effective_from?: Day;
    steps_per_day: number | null;
    cardio_minutes_per_week: number | null;
    sessions_per_week: number | null;
    reason?: string;
};

export type WeekNote = {
    week_start: Day;
    diet_rating: number | null;
    note: string;
};

export type WeekNoteInput = { diet_rating?: number | null; note: string };
