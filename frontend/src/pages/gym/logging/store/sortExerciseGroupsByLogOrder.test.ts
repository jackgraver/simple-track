import { describe, expect, it } from "vitest";
import type { Exercise, LoggedExercise } from "~/api/workout/types";
import type { ExerciseGroup } from "./useWorkoutStore";
import { sortExerciseGroupsByLogOrder } from "./sortExerciseGroupsByLogOrder";

const exercise = (id: number) => ({ ID: id, name: `E${id}` }) as Exercise;
const planned = (id: number): ExerciseGroup => ({ planned: exercise(id) });
const logged = (id: number, createdAt: string, setTimes: string[] = []): LoggedExercise =>
    ({
        ID: id,
        exercise_id: id,
        exercise: exercise(id),
        created_at: createdAt,
        sets: setTimes.map((t, i) => ({ ID: i, created_at: t })),
    }) as unknown as LoggedExercise;

const ids = (groups: ExerciseGroup[]) => groups.map((g) => (g.planned ?? g.logged?.exercise)?.ID);

describe("sortExerciseGroupsByLogOrder", () => {
    it("puts an added exercise with no sets after the untouched planned ones", () => {
        const added: ExerciseGroup = { logged: logged(3, "2026-01-15T10:00:00Z") };
        expect(ids(sortExerciseGroupsByLogOrder([planned(1), planned(2), added]))).toEqual([1, 2, 3]);
    });

    it("keeps exercises with logged sets first, in the order they were started", () => {
        const first: ExerciseGroup = { planned: exercise(2), logged: logged(2, "2026-01-15T09:00:00Z", ["2026-01-15T09:05:00Z"]) };
        const second: ExerciseGroup = { planned: exercise(1), logged: logged(1, "2026-01-15T09:00:00Z", ["2026-01-15T09:30:00Z"]) };
        expect(ids(sortExerciseGroupsByLogOrder([planned(3), second, first]))).toEqual([2, 1, 3]);
    });
});
