import type { FatBreakdown, Food, Meal } from "~/api/diet/types";

export type FatKind = keyof FatBreakdown;

export const fatKinds: readonly { key: FatKind; label: string; short: string }[] = [
    { key: "saturated_fat", label: "Saturated", short: "Sat" },
    { key: "trans_fat", label: "Trans", short: "Trans" },
    { key: "mono_fat", label: "Mono", short: "Mono" },
    { key: "poly_fat", label: "Poly", short: "Poly" },
];

/** Labels round each kind by up to half a gram, so they can add up to a little more than the total. */
const ROUNDING_SLACK = 2.5;

export function exceedsTotalFat(b: FatBreakdown, total: number): boolean {
    return fatKinds.reduce((sum, k) => sum + (b[k.key] ?? 0), 0) > total + ROUNDING_SLACK;
}

/** One decimal, since half a gram of trans fat matters. */
export function formatFatGrams(grams: number): string {
    return String(Math.round(grams * 10) / 10);
}

/** "Sat 7 g · Trans 0 g" */
export function fatLine(food: FatBreakdown): string {
    return fatKinds
        .filter((k) => food[k.key] != null)
        .map((k) => `${k.short} ${formatFatGrams(food[k.key]!)} g`)
        .join(" · ");
}

export type FatTotals = {
    /** `partial`: some food with fat has no value for this kind, so `grams` is a minimum. */
    kinds: { key: FatKind; label: string; grams: number; partial: boolean }[];
    foodsMissingData: number;
};

/** What the meals add up to per kind of fat. A food without fat counts as zero of every kind. */
export function fatTotals(meals: Meal[]): FatTotals {
    const eaten = meals
        .flatMap((m) => m.items ?? [])
        .map((item) => ({ food: item.food, amount: Number(item.amount) || 0 }))
        .filter((e): e is { food: Food; amount: number } => e.food != null && e.amount > 0);
    const missing = new Set<number>();
    const kinds: FatTotals["kinds"] = [];
    for (const { key, label } of fatKinds) {
        const known = eaten.filter((e) => e.food[key] != null);
        if (!known.length) continue;
        const unknown = eaten.filter((e) => e.food[key] == null && e.food.fat > 0);
        for (const e of unknown) missing.add(e.food.ID);
        kinds.push({
            key,
            label,
            grams: known.reduce((sum, e) => sum + e.food[key]! * e.amount, 0),
            partial: unknown.length > 0,
        });
    }
    return { kinds, foodsMissingData: missing.size };
}
