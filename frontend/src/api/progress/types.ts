import type { ExerciseLoadType } from '~/api/workout/types';

/** Dates are "YYYY-MM-DD" strings in the user's progress timezone. */
export type Day = string;

export type PhaseKind = 'cut' | 'gain' | 'maintain';

/** How much a phase lets lifts give while the weight moves. */
export type StrengthGoal = 'accept_loss' | 'hold' | 'progress';

export type WeekSettings = {
    /** 0 = Sunday … 6 = Saturday. */
    week_starts_on: number;
    timezone: string;
};

/** Grams a calorie action keeps protein and fat between; null is no limit. */
export type MacroRanges = {
    protein_min_g: number | null;
    protein_max_g: number | null;
    fat_min_g: number | null;
    fat_max_g: number | null;
};

export type ProgressSettings = WeekSettings & MacroRanges & {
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
    /** Null means the kind's default: hold on a cut, progress otherwise. */
    strength_goal: StrengthGoal | null;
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
    strength_goal?: StrengthGoal;
    note?: string;
    reason?: string;
};

export type LiftGoal = {
    ID: number;
    exercise_id: number;
    exercise_name: string;
    /** The exercise's load type; plate-loaded goals are set by their plates. */
    load_type: ExerciseLoadType;
    /** The user's bar/sled/starting weight; null means the load type's default. */
    base_weight: number | null;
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

export type WeekStatus = 'live' | 'closing' | 'closed';

export type PhaseInfo = {
    kind: PhaseKind;
    started_on: Day;
    week_number: number;
    target_rate_lbs: number;
    target_weight_lbs: number | null;
    /** Missing on weeks closed before strength goals existed. */
    strength_goal?: StrengthGoal;
};

export type WeightPoint = { date: Day; weight: number | null; trend: number | null };

export type WeightSummary = {
    trend_lbs: number | null;
    rate_lbs_per_week: number | null;
    weigh_ins: number;
    low_confidence: boolean;
    on_pace: boolean | null;
    band: { min_lbs_per_week: number; max_lbs_per_week: number } | null;
    finish_estimate: Day | null;
    series: WeightPoint[] | null;
};

export type BestSet = { weight: number; reps: number; e1rm: number; date: Day };

/** Weeks closed before the bodyweight ratio was added have no `bodyweight_ratio`. */
export type LiftPoint = { date: Day; e1rm: number; percent: number; bodyweight_ratio?: number | null };

export type LiftSummary = {
    goal_id: number;
    exercise_id: number;
    exercise_name: string;
    goal_weight: number;
    goal_reps: number;
    goal_e1rm: number;
    best: BestSet | null;
    percent_of_goal: number | null;
    bodyweight_ratio?: number | null;
    e1rm_per_week?: number | null;
    projected_on?: Day | null;
    achieved: boolean;
    achieved_on: Day | null;
    stalled: boolean;
    holding: boolean;
    trained_this_week: boolean;
    series: LiftPoint[] | null;
};

export type DietSummary = {
    complete_days: number;
    days_elapsed: number;
    kcal_avg: number | null;
    protein_avg: number | null;
    kcal_target: number | null;
    protein_target: number | null;
    enough: boolean;
    rating: number | null;
};

export type WeekSummary = {
    sessions: number;
    sessions_target: number | null;
    steps_avg: number | null;
    steps_days_logged: number;
    steps_target: number | null;
    cardio_minutes: number;
    cardio_target: number | null;
    diet: DietSummary;
};

export type Highlight = { kind: string; text: string };

export type SignalAction = {
    kind: 'calories' | 'steps_target' | 'cardio_target' | 'end_phase' | 'start_phase';
    label: string;
    params: Record<string, unknown>;
    reason: string;
};

export type Signal = {
    kind: string;
    title: string;
    evidence: string[] | null;
    actions: SignalAction[] | null;
};

export type Summary = {
    week_start: Day;
    week_end: Day;
    engine_version: number;
    phase: PhaseInfo | null;
    weight: WeightSummary;
    lifts: LiftSummary[] | null;
    week: WeekSummary;
    highlights: Highlight[] | null;
    signals: Signal[] | null;
};

export type ProgressWeek = {
    start: Day;
    end: Day;
    status: WeekStatus;
    /** When a closing week stops accepting edits. */
    closes_at?: string;
    summary: Summary;
};

export type ChangeSource = 'action' | 'phase' | 'diet' | 'habits';

export type ProgressChange = {
    date: Day;
    kind: string;
    text: string;
    reason: string;
    source: ChangeSource;
};

export type ProgressActionInput = {
    kind: SignalAction['kind'];
    params: Record<string, unknown>;
    reason: string;
    week_start?: Day;
};

export type DietTargets = { calories: number; protein: number; fiber: number; carbs: number; fat: number };

export type CaloriePreview = { before: DietTargets; after: DietTargets };

export type ProgressActionResult = { action: unknown; change: ProgressChange };
