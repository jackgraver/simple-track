import { apiGET, apiPATCH, apiPOST } from "~/api/client";
import { dayParams } from "~/api/workout/dates";
import type {
    WorkoutLog,
    Exercise,
    LoggedExercise,
    PlannedCardio,
    Cardio,
    WorkoutPlan,
    WorkoutProgram,
} from "~/types/workout";

export type BlockType = "mobility" | "lifts" | "cardio";

export async function getWorkoutPrograms(): Promise<{ programs: WorkoutProgram[] }> {
    return apiGET<{ programs: WorkoutProgram[] }>("/workout/programs");
}

export async function createWorkoutProgram(name: string): Promise<{ program: WorkoutProgram }> {
    return apiPOST<{ program: WorkoutProgram }>("/workout/programs", { name });
}

export async function renameWorkoutProgram(
    id: number,
    name: string,
): Promise<{ program: WorkoutProgram }> {
    return apiPATCH<{ program: WorkoutProgram }>(`/workout/programs/${id}`, { name });
}

export async function activateWorkoutProgram(
    id: number,
): Promise<{ program: WorkoutProgram }> {
    return apiPOST<{ program: WorkoutProgram }>(`/workout/programs/${id}/activate`);
}

export async function createWorkoutPlan(
    programId: number,
    name: string,
    dayOfWeek: number | null,
): Promise<{ plan: WorkoutPlan }> {
    return apiPOST<{ plan: WorkoutPlan }>(`/workout/programs/${programId}/plans`, {
        name,
        ...(dayOfWeek === null ? {} : { day_of_week: dayOfWeek }),
    });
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
export type LogBlock = {
    id: number;
    workout_log_id: number;
    plan_block_id: number | null;
    position: number;
    type: BlockType;
    label: string;
    mobility_items?: string[];
    mobility_checked?: string[];
    done_at: string | null;
    skipped_at?: string | null;
    skipped_exercise_ids?: number[];
    exercises?: ExerciseGroup[];
    planned_cardio?: PlannedCardio;
    cardio?: Cardio | null;
};

export type WorkoutActivityRange = {
    start: string;
    end: string;
};

export type WorkoutActivityResponse = {
    active_dates: string[];
    day_plans?: Record<string, string[]>;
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
    start: string;
    workout: DurationStat;
    set_interval: DurationStat;
    transition: DurationStat;
    exercises: { exercise_id: number; name: string; set_interval: DurationStat; transition: DurationStat }[];
    excluded_workouts: number;
};

export type WorkoutLogsPreviousResponse = {
    day: WorkoutLog;
    planned_exercises: ExerciseGroup[];
    blocks: LogBlock[];
};

export async function switchWorkoutPlan(
    date: string,
    planIds: number[],
): Promise<WorkoutLogsPreviousResponse> {
    return apiPATCH<WorkoutLogsPreviousResponse>(
        "/workout/logs/switch-plan",
        { plan_ids: planIds },
        { params: dayParams(date) },
    );
}
