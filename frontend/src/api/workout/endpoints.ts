import { apiDELETE, apiGET, apiPATCH, apiPOST, apiPUT } from "~/api/client";
import { searchParams } from "~/composables/useServerSearch";
import type {
    BlockType,
    Cardio,
    CreatePlanBlockBody,
    DeleteSetResponse,
    Exercise,
    ExerciseInput,
    ExerciseSearchPage,
    ExerciseSettings,
    Frequency,
    LoggedExercise,
    LogSetBody,
    LogSetResponse,
    PlanBlock,
    PlanBlockConfig,
    PlanSchedule,
    PlanSessions,
    ProgressionEntry,
    SavedLogBlock,
    ScheduleRange,
    UpdateSetResponse,
    WorkoutActivityOpts,
    WorkoutActivityResponse,
    WorkoutLogsPreviousResponse,
    WorkoutPlan,
    WorkoutProgram,
    WorkoutTimingOpts,
    SwitchPreview,
    WorkoutTimingStats,
} from "./types";
import type { Ymd } from "~/utils/day";

export async function getWorkoutPrograms(): Promise<{ programs: WorkoutProgram[] }> {
    return apiGET<{ programs: WorkoutProgram[] }>("/workout/programs");
}

export async function createWorkoutProgram(name: string): Promise<{ program: WorkoutProgram }> {
    return apiPOST<{ program: WorkoutProgram }>("/workout/programs", { name });
}

export async function renameWorkoutProgram(id: number, name: string): Promise<{ program: WorkoutProgram }> {
    return apiPATCH<{ program: WorkoutProgram }>(`/workout/programs/${id}`, { name });
}

export async function deleteWorkoutProgram(id: number): Promise<void> {
    await apiDELETE(`/workout/programs/${id}`);
}

export async function activateWorkoutProgram(id: number): Promise<{ program: WorkoutProgram }> {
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

export async function setPlanSchedule(planId: number, schedule: PlanSchedule): Promise<{ plan: WorkoutPlan }> {
    return apiPUT<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/schedule`, schedule);
}

export async function getPlanSessions(planId: number, date: Ymd): Promise<PlanSessions> {
    return apiGET<PlanSessions>(`/workout/plans/${planId}/sessions`, { params: { date } });
}

export async function getSchedule(from: Ymd, to: Ymd): Promise<ScheduleRange> {
    return apiGET<ScheduleRange>("/workout/schedule", { params: { from, to } });
}

export async function getWorkoutPlans(): Promise<{ plans: WorkoutPlan[] }> {
    return apiGET<{ plans: WorkoutPlan[] }>("/workout/plans/all");
}

export async function renamePlan(planId: number, name: string): Promise<{ plan: WorkoutPlan }> {
    return apiPATCH<{ plan: WorkoutPlan }>(`/workout/plans/${planId}`, { name });
}

export async function deletePlan(planId: number): Promise<void> {
    await apiDELETE(`/workout/plans/${planId}`);
}

export async function restorePlan(planId: number): Promise<{ plan: WorkoutPlan }> {
    return apiPOST<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/restore`);
}

export async function createPlanBlock(
    planId: number,
    body: CreatePlanBlockBody,
): Promise<{ plan: WorkoutPlan; block: PlanBlock }> {
    return apiPOST<{ plan: WorkoutPlan; block: PlanBlock }>(`/workout/plans/${planId}/blocks`, body);
}

export async function setPlanExerciseFrequency(
    planId: number,
    blockId: number,
    exerciseId: number,
    frequency: Frequency,
): Promise<{ plan: WorkoutPlan }> {
    return apiPATCH<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/blocks/${blockId}/exercises/${exerciseId}`, { frequency });
}

export async function updatePlanBlock(
    planId: number,
    blockId: number,
    body: PlanBlockConfig,
): Promise<{ plan: WorkoutPlan }> {
    return apiPATCH<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/blocks/${blockId}`, body);
}

export async function deletePlanBlock(planId: number, blockId: number): Promise<void> {
    await apiDELETE(`/workout/plans/${planId}/blocks/${blockId}`);
}

export async function reorderPlanBlocks(planId: number, blockIds: number[]): Promise<void> {
    await apiPUT(`/workout/plans/${planId}/blocks/reorder`, { block_ids: blockIds });
}

export async function addPlanBlockExercise(planId: number, blockId: number, exerciseId: number): Promise<void> {
    await apiPOST(`/workout/plans/${planId}/blocks/${blockId}/exercises`, { exercise_id: exerciseId });
}

export async function reorderPlanBlockExercises(planId: number, blockId: number, exerciseIds: number[]): Promise<void> {
    await apiPUT(`/workout/plans/${planId}/blocks/${blockId}/exercises/reorder`, { exercise_ids: exerciseIds });
}

export async function removePlanBlockExercise(planId: number, blockId: number, exerciseId: number): Promise<void> {
    await apiDELETE(`/workout/plans/${planId}/blocks/${blockId}/exercises/${exerciseId}`);
}

/** With `fromDay`, moves the routine off that day in the same write. */
export async function assignPlanDay(planId: number, dayOfWeek: number, fromDay?: number): Promise<{ plan: WorkoutPlan }> {
    return apiPOST<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/assign-day`, { day_of_week: dayOfWeek, from_day_of_week: fromDay });
}

export async function unassignPlanDay(planId: number, dayOfWeek: number): Promise<{ plan: WorkoutPlan }> {
    return apiDELETE<{ plan: WorkoutPlan }>(`/workout/plans/${planId}/assign-day`, { params: { day_of_week: dayOfWeek } });
}

export async function searchExercises(
    o: { q: string; limit?: number; offset?: number; exclude?: readonly number[] },
    signal?: AbortSignal,
): Promise<ExerciseSearchPage> {
    return apiGET<ExerciseSearchPage>("/workout/exercises/all", { params: searchParams(o), signal });
}

export async function createExercise(input: ExerciseInput): Promise<Exercise> {
    return (await apiPOST<{ exercise: Exercise }>("/workout/exercises", input)).exercise;
}

export async function updateExercise(id: number, input: ExerciseInput): Promise<Exercise> {
    return (await apiPUT<{ exercise: Exercise }>(`/workout/exercises/${id}`, input)).exercise;
}

export async function saveExerciseSettings(id: number, settings: ExerciseSettings): Promise<Exercise> {
    return (await apiPUT<{ exercise: Exercise }>(`/workout/exercises/${id}/settings`, settings)).exercise;
}

export async function getExerciseProgression(id: number): Promise<{ progression: ProgressionEntry[] }> {
    return apiGET<{ progression: ProgressionEntry[] }>(`/workout/exercises/progression/${id}`);
}

/** The day's workout. */
export async function getWorkoutDay(date: Ymd): Promise<WorkoutLogsPreviousResponse> {
    return apiGET<WorkoutLogsPreviousResponse>("/workout/logs/previous", { params: { date } });
}

function activityParams(o: WorkoutActivityOpts) {
    const params: Record<string, string | number> = { mode: o.mode };
    if (o.mode === "rolling") {
        if (o.days != null && o.days > 0) {
            params.days = o.days;
        } else if (o.weeks != null && o.weeks > 0) {
            params.weeks = o.weeks;
        }
    }
    return params;
}

export async function getWorkoutActivity(o: WorkoutActivityOpts): Promise<WorkoutActivityResponse> {
    return apiGET<WorkoutActivityResponse>("/workout/logs/activity", { params: activityParams(o) });
}

export async function getWorkoutTiming(o: WorkoutTimingOpts): Promise<WorkoutTimingStats> {
    return apiGET<WorkoutTimingStats>("/workout/logs/timing", {
        params: {
            days: o.days,
            ...(o.planIds.length ? { plan_ids: o.planIds.join(",") } : {}),
            ...(o.before ? { before: o.before } : {}),
        },
    });
}

/**
 * The day as `switchWorkoutPlan` would leave it for each option (a set of plan ids), in the same order
 * (null: it couldn't be worked out), without switching. New blocks' ids are provisional: show them, never write with them.
 */
export async function previewSwitchPlans(date: Ymd, options: readonly number[][]): Promise<(SwitchPreview | null)[]> {
    const params = new URLSearchParams({ date });
    for (const planIds of options) params.append("plans", planIds.join(","));
    const res = await apiGET<{ previews: (SwitchPreview | null)[] }>("/workout/logs/switch-preview", { params });
    return res.previews;
}

export async function switchWorkoutPlan(date: Ymd, planIds: number[]): Promise<WorkoutLogsPreviousResponse> {
    return apiPATCH<WorkoutLogsPreviousResponse>(
        "/workout/logs/switch-plan",
        { plan_ids: planIds },
        { params: { date } },
    );
}

export async function addExerciseToDay(date: Ymd, exerciseId: number): Promise<LoggedExercise> {
    return (
        await apiPOST<{ exercise: LoggedExercise }>(
            "/workout/exercises/add",
            { exercise_id: exerciseId },
            { params: { date } },
        )
    ).exercise;
}

export async function removeExerciseFromDay(date: Ymd, exerciseId: number): Promise<{ success?: boolean }> {
    return apiDELETE<{ success?: boolean }>("/workout/exercises/remove", {
        data: { exercise_id: exerciseId },
        params: { date },
    });
}

/** Legacy full replace of a logged exercise (type "logged"): deletes every stored set missing from it. */
export async function replaceLoggedExercise(exercise: Omit<LoggedExercise, "sets"> & { sets: unknown[] }): Promise<LoggedExercise> {
    return (await apiPOST<{ exercise: LoggedExercise }>("/workout/exercises/log", { type: "logged", exercise })).exercise;
}

export async function logSet(body: LogSetBody): Promise<LogSetResponse> {
    return apiPOST<LogSetResponse>("/workout/sets", body);
}

/** `ref` is a set ref (`setRef`): the client id, or `id:<n>` for a set saved without one. */
export async function updateSet(ref: string, body: Record<string, unknown>): Promise<UpdateSetResponse> {
    return apiPATCH<UpdateSetResponse>(`/workout/sets/${encodeURIComponent(ref)}`, body);
}

export async function deleteSet(ref: string): Promise<DeleteSetResponse> {
    return apiDELETE<DeleteSetResponse>(`/workout/sets/${encodeURIComponent(ref)}`);
}

const blockUrl = (id: number) => `/workout/logs/blocks/${id}`;

export async function addLogBlock(date: Ymd, type: BlockType): Promise<SavedLogBlock> {
    return (await apiPOST<{ block: SavedLogBlock }>("/workout/logs/blocks", { type }, { params: { date } })).block;
}

export async function patchLogBlock(
    blockId: number,
    body: { done?: boolean; skipped?: boolean; skipped_exercise_ids?: number[]; mobility_items?: string[] },
): Promise<SavedLogBlock> {
    return (await apiPATCH<{ block: SavedLogBlock }>(blockUrl(blockId), body)).block;
}

export async function setLogBlockMobility(blockId: number, checked: string[]): Promise<SavedLogBlock> {
    return (await apiPUT<{ block: SavedLogBlock }>(`${blockUrl(blockId)}/mobility`, { checked })).block;
}

export async function upsertLogBlockCardio(
    blockId: number,
    body: { minutes: number; type?: string; notes?: string },
): Promise<Cardio> {
    return (await apiPUT<{ cardio: Cardio }>(`${blockUrl(blockId)}/cardio`, body)).cardio;
}

export async function addLogBlockExercise(blockId: number, exerciseId: number): Promise<LoggedExercise> {
    return (await apiPOST<{ exercise: LoggedExercise }>(`${blockUrl(blockId)}/exercises`, { exercise_id: exerciseId })).exercise;
}

export async function removeLogBlockExercise(blockId: number, exerciseId: number): Promise<{ success?: boolean }> {
    return apiDELETE<{ success?: boolean }>(`${blockUrl(blockId)}/exercises/${exerciseId}`);
}
