/**
 * Pure cache patches for adding and removing an exercise (optimistic-ui G3). They operate on the
 * `workoutKeys.days.day(date)` entry (`GET /workout/logs/previous`). Per-set patches live in `setsCache.ts`.
 */
import type { ExerciseGroup, WorkoutLogsPreviousResponse } from "~/api/workout/api";
import { groupMatches } from "~/api/workout/setsCache";
import type { Exercise, LoggedExercise } from "~/types/workout";

type Day = WorkoutLogsPreviousResponse;

export type AddExerciseVars = { date: string; exerciseId: number; exercise?: Exercise };
export type RemoveExerciseVars = { date: string; exerciseId: number };

function emptyLoggedFor(day: Day, exercise: Exercise): LoggedExercise {
    const at = new Date().toISOString();
    return {
        ID: 0,
        workout_log_id: day.day?.ID ?? 0,
        exercise_id: exercise.ID,
        exercise,
        sets: [],
        notes: "",
        created_at: at,
        updated_at: at,
    };
}

/** Add an exercise to the day. No-op without the exercise (nothing to render) or when it is already there. */
export function addExerciseGroup(day: Day, v: AddExerciseVars): Day {
    const groups = day.planned_exercises ?? [];
    if (!v.exercise) return day;
    const existing = groups.find((g) => groupMatches(g, v.exerciseId));
    if (existing?.logged) return day;
    if (existing) {
        return {
            ...day,
            planned_exercises: groups.map((g) => (g === existing ? { ...g, logged: emptyLoggedFor(day, v.exercise!) } : g)),
        };
    }
    return { ...day, planned_exercises: [...groups, { logged: emptyLoggedFor(day, v.exercise) }] };
}

/**
 * Server answer for add: the saved logged row replaces the temporary one (previous/max arrive on
 * refetch). With `keepSets` (other writes to the day still pending, e.g. the first set right after
 * the add) the cached sets stay: the add's response has none yet, and those writes merge their own.
 */
export function applyAddedExercise(day: Day, exerciseId: number, logged: LoggedExercise, keepSets = false): Day {
    const groups = day.planned_exercises ?? [];
    const i = groups.findIndex((g) => groupMatches(g, exerciseId));
    if (i < 0) return { ...day, planned_exercises: [...groups, { logged }] };
    const cached = groups[i].logged;
    const next = keepSets && cached ? { ...logged, sets: cached.sets } : logged;
    const planned_exercises = [...groups];
    planned_exercises[i] = { ...groups[i], logged: next };
    return { ...day, planned_exercises };
}

/**
 * Remove an exercise's log. A group that is also in the plan stays as planned (the server rebuilds it
 * that way); an ad-hoc one disappears. Groups with nothing logged are left alone.
 */
export function removeExerciseGroup(day: Day, exerciseId: number): Day {
    const groups = day.planned_exercises ?? [];
    const i = groups.findIndex((g) => groupMatches(g, exerciseId));
    if (i < 0 || !groups[i].logged) return day;
    const planned_exercises = [...groups];
    if (groups[i].planned) {
        const { logged: _drop, ...rest } = groups[i];
        planned_exercises[i] = rest;
    } else {
        planned_exercises.splice(i, 1);
    }
    return { ...day, planned_exercises };
}

/** Inverse of `removeExerciseGroup` from the snapshot: restore the logged row, or re-insert the group in place. */
export function restoreExerciseGroup(cur: Day, snapshot: Day, exerciseId: number): Day {
    const snapGroups = snapshot.planned_exercises ?? [];
    const si = snapGroups.findIndex((g) => groupMatches(g, exerciseId));
    if (si < 0) return cur;
    const groups = cur.planned_exercises ?? [];
    const i = groups.findIndex((g) => groupMatches(g, exerciseId));
    const planned_exercises = [...groups];
    if (i >= 0) {
        planned_exercises[i] = { ...groups[i], logged: snapGroups[si].logged };
    } else {
        planned_exercises.splice(Math.min(si, planned_exercises.length), 0, snapGroups[si] as ExerciseGroup);
    }
    return { ...cur, planned_exercises };
}
