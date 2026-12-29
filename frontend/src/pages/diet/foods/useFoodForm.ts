import { ref } from "vue";
import type { Food, FoodInput } from "~/api/diet/types";
import { exceedsTotalFat, type FatKind } from "~/utils/fatBreakdown";

export type NumInput = number | string;
export type ServingKind = "Grams" | "Unit";
export type MacroKey = "calories" | "protein" | "carbs" | "fat" | "fiber";

export const servingOptions = [
    { label: "Grams", value: "Grams" },
    { label: "Unit", value: "Unit" },
];

export const macroFields = [
    { key: "calories", label: "Calories" },
    { key: "protein", label: "Protein (g)" },
    { key: "carbs", label: "Carbs (g)" },
    { key: "fat", label: "Fat (g)" },
    { key: "fiber", label: "Fiber (g)" },
] as const;

/** A typed number, or null when blank or not a finite number. */
export function parseNum(v: NumInput): number | null {
    if (typeof v === "number") return Number.isFinite(v) ? v : null;
    const t = v.trim().replace(",", ".");
    if (t === "") return null;
    const n = Number(t);
    return Number.isFinite(n) ? n : null;
}

function positiveOrNull(v: NumInput): number | null {
    const n = parseNum(v);
    return n != null && n > 0 ? n : null;
}

function gramsOrNull(v: NumInput): number | null {
    const n = parseNum(v);
    return n == null ? null : Math.max(0, n);
}

/**
 * The create/edit food form. A unit food keeps the unit it was saved with ("cup", "each"), since
 * the form only offers grams or a plain unit.
 */
export function useFoodForm(initial?: Partial<Food>) {
    const grams = initial?.serving_type == null || initial.serving_type === "g";
    const name = ref(initial?.name ?? "");
    const servingKind = ref<ServingKind>(grams ? "Grams" : "Unit");
    const servingSize = ref<NumInput>(grams ? (initial?.serving_amount ?? 100) : 100);
    const piecesPerServing = ref<NumInput>(grams ? 1 : (initial?.serving_amount ?? 1));
    const unitLabel = grams ? "" : (initial?.serving_type ?? "");
    const macros = ref<Record<MacroKey, NumInput>>({
        calories: initial?.calories ?? "",
        protein: initial?.protein ?? "",
        carbs: initial?.carbs ?? "",
        fat: initial?.fat ?? "",
        fiber: initial?.fiber ?? "",
    });
    const fats = ref<Record<FatKind, NumInput>>({
        saturated_fat: initial?.saturated_fat ?? "",
        trans_fat: initial?.trans_fat ?? "",
        mono_fat: initial?.mono_fat ?? "",
        poly_fat: initial?.poly_fat ?? "",
    });
    const sizeError = ref("");
    const fatError = ref("");

    /** The food to send, or null after setting `sizeError` or `fatError`. A blank kind of fat stays unknown. */
    function build(): FoodInput | null {
        const isGrams = servingKind.value === "Grams";
        const amount = positiveOrNull(isGrams ? servingSize.value : piecesPerServing.value);
        if (isGrams && amount == null) {
            sizeError.value = "Enter the serving size in grams";
            return null;
        }
        sizeError.value = "";
        const m = macros.value;
        const fat = Math.max(0, parseNum(m.fat) ?? 0);
        const breakdown = {
            saturated_fat: gramsOrNull(fats.value.saturated_fat),
            trans_fat: gramsOrNull(fats.value.trans_fat),
            mono_fat: gramsOrNull(fats.value.mono_fat),
            poly_fat: gramsOrNull(fats.value.poly_fat),
        };
        fatError.value = exceedsTotalFat(breakdown, fat) ? "These add up to more than the total fat" : "";
        if (fatError.value) return null;
        return {
            name: name.value.trim(),
            serving_type: isGrams ? "g" : unitLabel,
            serving_amount: amount ?? 1,
            calories: Math.max(0, parseNum(m.calories) ?? 0),
            protein: Math.max(0, parseNum(m.protein) ?? 0),
            carbs: Math.max(0, parseNum(m.carbs) ?? 0),
            fat,
            ...breakdown,
            fiber: Math.max(0, parseNum(m.fiber) ?? 0),
        };
    }

    return { name, servingKind, servingSize, piecesPerServing, unitLabel, macros, fats, sizeError, fatError, build };
}

export type FoodForm = ReturnType<typeof useFoodForm>;
