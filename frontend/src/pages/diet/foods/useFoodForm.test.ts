import { describe, expect, it } from "vitest";
import { useFoodForm } from "./useFoodForm";

describe("useFoodForm", () => {
    it("starts a new food in grams, even with only a name", () => {
        const form = useFoodForm({ name: "Banana" });
        expect(form.servingKind.value).toBe("Grams");
        form.macros.value.calories = "89";
        expect(form.build()).toMatchObject({ name: "Banana", serving_type: "g", serving_amount: 100, calories: 89, protein: 0 });
    });

    it("keeps a unit food's unit when edited", () => {
        const form = useFoodForm({ name: "Milk", serving_type: "cup", serving_amount: 1, calories: 122, protein: 8, carbs: 12, fat: 4.8, fiber: 0 });
        expect(form.servingKind.value).toBe("Unit");
        form.piecesPerServing.value = "2";
        expect(form.build()).toMatchObject({ serving_type: "cup", serving_amount: 2, calories: 122 });
    });

    it("refuses grams without a size", () => {
        const form = useFoodForm();
        form.servingSize.value = "";
        expect(form.build()).toBeNull();
        expect(form.sizeError.value).not.toBe("");
    });

    it("reads a comma decimal and clamps negatives to zero", () => {
        const form = useFoodForm();
        form.macros.value.protein = "2,5";
        form.macros.value.fat = "-3";
        expect(form.build()).toMatchObject({ protein: 2.5, fat: 0 });
    });
});
