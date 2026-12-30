import { expect, it } from "vitest";
import { useMacroSliders } from "./useMacroSliders";

const saved = { calories: 2500, protein: 180, carbs: 280, fat: 70, fiber: 35 };

it("calorie, protein and fat edits refill carbs with what is left", () => {
    const s = useMacroSliders();
    s.setMacroTargets(saved);
    s.setCalorieTarget(2200);
    expect(s.carbsG.value).toBe(213); // (2200 - 4 × 180 - 9 × 70) / 4
    s.setProteinG(200);
    s.setFatG(60);
    expect(s.carbsG.value).toBe(215);
});

it("setMacroTargets puts every saved value back, carbs included", () => {
    const s = useMacroSliders();
    s.setMacroTargets(saved);
    s.setCalorieTarget(2200);
    s.setFiberG(30);
    s.setMacroTargets(saved);
    expect([s.calorieTarget, s.proteinG, s.carbsG, s.fatG, s.fiberG].map((r) => r.value)).toEqual([2500, 180, 280, 70, 35]);
});
