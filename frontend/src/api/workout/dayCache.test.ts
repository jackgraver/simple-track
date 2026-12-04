import { describe, expect, it } from "vitest";

import type { WorkoutLogsPreviousResponse } from "~/api/workout/api";
import type { Exercise, LoggedExercise } from "~/types/workout";
import {
    addExerciseGroup,
    applyAddedExercise,
    removeExerciseGroup,
    restoreExerciseGroup,
} from "./dayCache";

const ex = (ID: number): Exercise => ({ ID, name: `E${ID}`, rep_rollover: 10, cues: "", created_at: "", updated_at: "" });
const lg = (exercise_id: number): LoggedExercise => ({
    ID: 90 + exercise_id,
    workout_log_id: 3,
    exercise_id,
    exercise: ex(exercise_id),
    sets: [],
    notes: "",
    created_at: "",
    updated_at: "",
});
const base = (over: Partial<WorkoutLogsPreviousResponse> = {}): WorkoutLogsPreviousResponse => ({
    day: { ID: 3 } as WorkoutLogsPreviousResponse["day"],
    planned_exercises: [],
    blocks: [],
    ...over,
});

describe("add / remove exercise", () => {
    it("appends an ad-hoc group, attaches to a planned one, ignores a logged one", () => {
        expect(addExerciseGroup(base(), { date: "d", exerciseId: 1 })).toEqual(base());
        const added = addExerciseGroup(base(), { date: "d", exerciseId: 1, exercise: ex(1) });
        expect(added.planned_exercises[0].logged).toMatchObject({ exercise_id: 1, ID: 0, sets: [] });
        const planned = base({ planned_exercises: [{ planned: ex(2) }] });
        const p2 = addExerciseGroup(planned, { date: "d", exerciseId: 2, exercise: ex(2) });
        expect(p2.planned_exercises).toHaveLength(1);
        expect(p2.planned_exercises[0].logged?.exercise_id).toBe(2);
        const logged = base({ planned_exercises: [{ logged: lg(3) }] });
        expect(addExerciseGroup(logged, { date: "d", exerciseId: 3, exercise: ex(3) })).toBe(logged);
    });
    it("swaps the temporary row for the saved one", () => {
        const d = addExerciseGroup(base(), { date: "d", exerciseId: 1, exercise: ex(1) });
        expect(applyAddedExercise(d, 1, lg(1)).planned_exercises[0].logged?.ID).toBe(91);
    });
    it("removes ad-hoc groups, keeps planned ones, ignores unlogged ones", () => {
        const d = base({ planned_exercises: [{ logged: lg(1) }, { planned: ex(2), logged: lg(2) }, { planned: ex(3) }] });
        const out = removeExerciseGroup(removeExerciseGroup(d, 1), 2);
        expect(out.planned_exercises).toEqual([{ planned: ex(2) }, { planned: ex(3) }]);
        expect(removeExerciseGroup(out, 3)).toBe(out);
    });
    it("restores the group in place or just its logged row", () => {
        const d = base({ planned_exercises: [{ logged: lg(1) }, { planned: ex(2), logged: lg(2) }, { logged: lg(4) }] });
        const removed = removeExerciseGroup(removeExerciseGroup(d, 1), 2);
        const back = restoreExerciseGroup(restoreExerciseGroup(removed, d, 1), d, 2);
        expect(back.planned_exercises).toEqual(d.planned_exercises);
    });
});
