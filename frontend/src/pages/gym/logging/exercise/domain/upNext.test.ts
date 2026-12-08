import { describe, expect, it } from "vitest";
import type { ExerciseGroup } from "../../store/useWorkoutStore";
import { liftPreview, openingWeight, upNextSubtitle } from "./upNext";

const set = (weight: number, reps: number) => ({ weight, reps }) as never;
const group = (id: number, name: string, prev: [number, number][], logged: [number, number][] = [], rollover = 10): ExerciseGroup =>
    ({
        planned: { ID: id, name, rep_rollover: rollover, cues: "", machine_settings: [{ label: "Seat", value: "4" }] },
        previous: prev.length ? { sets: prev.map(([w, r]) => set(w, r)), exercise: { rep_rollover: rollover } } : undefined,
        logged: logged.length ? { exercise_id: id, sets: logged.map(([w, r]) => set(w, r)) } : undefined,
    }) as never;

describe("openingWeight", () => {
    it("adds the increase when every set hit the rollover", () => {
        expect(openingWeight(group(1, "A", [[100, 10], [100, 10]]))).toBe(105);
        expect(openingWeight(group(1, "A", [[100, 10], [100, 9]]))).toBe(100);
    });
    it("opens at the dropped weight, with no increase, after a drop", () => {
        expect(openingWeight(group(1, "A", [[100, 10], [90, 10]]))).toBe(90);
        expect(openingWeight(group(1, "A", [[90, 10], [90, 10]]))).toBe(95);
    });
    it("uses today's last set once logging started", () => {
        expect(openingWeight(group(1, "A", [[100, 10]], [[110, 6]]))).toBe(110);
    });
});

describe("liftPreview", () => {
    it("shows the opening weight, last session and machine settings", () => {
        expect(liftPreview(group(4, "Lat Pulldown", [[130, 10]]))).toMatchObject({
            weight: 135,
            detail: "Last 130 lb × 10",
            machineSettings: [{ label: "Seat", value: "4" }],
        });
        expect(liftPreview(group(3, "Chest Fly", []))).toMatchObject({ weight: null, detail: "No history" });
    });

    it("doesn't claim there is no history while a just-added exercise's history is loading", () => {
        const loading = { ...group(3, "Chest Fly", []), historyLoading: true };
        expect(liftPreview(loading)).toMatchObject({ weight: null, detail: "Loading…", machineSettings: [] });
        expect(upNextSubtitle(liftPreview(loading))).toBe("Loading…");
    });
});
