import { apiDELETE, apiGET, apiPATCH, apiPOST, apiPUT } from '~/api/client';
import type {
    HabitTarget,
    HabitTargetInput,
    LiftGoal,
    LiftGoalInput,
    Phase,
    PhaseInput,
    ProgressActionInput,
    ProgressActionResult,
    ProgressChange,
    MacroRanges,
    CaloriePreview,
    ProgressWeek,
    ProgressSettings,
    WeekNote,
    WeekNoteInput,
    WeekSettings,
} from '~/api/progress/types';
import type { Ymd } from '~/utils/day';

export async function fetchSettings(): Promise<ProgressSettings> {
    const res = await apiGET<{ settings: ProgressSettings }>('/progress/settings');
    return res.settings;
}

export async function saveSettings(body: WeekSettings): Promise<ProgressSettings> {
    const res = await apiPUT<{ settings: ProgressSettings }>('/progress/settings', body);
    return res.settings;
}

export async function saveMacroRanges(body: MacroRanges): Promise<ProgressSettings> {
    const res = await apiPUT<{ settings: ProgressSettings }>('/progress/macro-ranges', body);
    return res.settings;
}

export async function fetchPhases(): Promise<Phase[]> {
    const res = await apiGET<{ phases: Phase[] | null }>('/progress/phases');
    return res.phases ?? [];
}

export async function startPhase(body: PhaseInput): Promise<Phase> {
    const res = await apiPOST<{ phase: Phase }>('/progress/phases', body);
    return res.phase;
}

export async function updatePhase(id: number, body: PhaseInput): Promise<Phase> {
    const res = await apiPATCH<{ phase: Phase }>(`/progress/phases/${id}`, body);
    return res.phase;
}

export async function endPhase(id: number, body: { ended_on?: Ymd; reason?: string }): Promise<Phase> {
    const res = await apiPOST<{ phase: Phase }>(`/progress/phases/${id}/end`, body);
    return res.phase;
}

export async function deletePhase(id: number): Promise<void> {
    await apiDELETE(`/progress/phases/${id}`);
}

export async function fetchGoals(): Promise<LiftGoal[]> {
    const res = await apiGET<{ goals: LiftGoal[] | null }>('/progress/goals');
    return res.goals ?? [];
}

export async function createGoal(body: LiftGoalInput): Promise<LiftGoal> {
    const res = await apiPOST<{ goal: LiftGoal }>('/progress/goals', body);
    return res.goal;
}

export async function updateGoal(id: number, body: LiftGoalInput): Promise<LiftGoal> {
    const res = await apiPATCH<{ goal: LiftGoal }>(`/progress/goals/${id}`, body);
    return res.goal;
}

export async function reorderGoals(ids: number[]): Promise<void> {
    await apiPUT('/progress/goals/order', { ids });
}

export async function deleteGoal(id: number): Promise<void> {
    await apiDELETE(`/progress/goals/${id}`);
}

export async function fetchHabitTargets(): Promise<HabitTarget[]> {
    const res = await apiGET<{ targets: HabitTarget[] | null }>('/progress/habit-targets');
    return res.targets ?? [];
}

export async function saveHabitTargets(body: HabitTargetInput): Promise<HabitTarget> {
    const res = await apiPOST<{ target: HabitTarget }>('/progress/habit-targets', body);
    return res.target;
}

export async function deleteHabitTarget(id: number): Promise<void> {
    await apiDELETE(`/progress/habit-targets/${id}`);
}

export async function fetchWeekNotes(from: Ymd, to: Ymd): Promise<WeekNote[]> {
    const res = await apiGET<{ notes: WeekNote[] | null }>('/progress/week-notes', { params: { from, to } });
    return res.notes ?? [];
}

export async function fetchWeekNote(start: Ymd): Promise<WeekNote | null> {
    const res = await apiGET<{ note: WeekNote | null }>(`/progress/week-notes/${start}`);
    return res.note ?? null;
}

export async function saveWeekNote(start: Ymd, body: WeekNoteInput): Promise<WeekNote> {
    const res = await apiPUT<{ note: WeekNote }>(`/progress/week-notes/${start}`, body);
    return res.note;
}

/** `'current'` or a week start under the user's settings. */
export async function fetchWeek(start: Ymd | 'current'): Promise<ProgressWeek> {
    const res = await apiGET<{ week: ProgressWeek }>(`/progress/weeks/${start}`);
    return res.week;
}

export async function fetchChanges(from: Ymd, to: Ymd): Promise<ProgressChange[]> {
    const res = await apiGET<{ changes: ProgressChange[] | null }>('/progress/changes', { params: { from, to } });
    return res.changes ?? [];
}

export async function fetchCaloriePreview(deltaKcal: number): Promise<CaloriePreview> {
    const res = await apiGET<{ preview: CaloriePreview }>(`/progress/calorie-preview?delta_kcal=${deltaKcal}`);
    return res.preview;
}

export async function applyAction(body: ProgressActionInput): Promise<ProgressActionResult> {
    return apiPOST<ProgressActionResult>('/progress/actions', body);
}
