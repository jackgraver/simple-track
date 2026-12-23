import type { FatBreakdown, Food } from "~/api/diet/types";

export type FatKind = keyof FatBreakdown;

export const fatKinds: readonly { key: FatKind; label: string }[] = [
    { key: "saturated_fat", label: "Saturated" },
    { key: "trans_fat", label: "Trans" },
    { key: "mono_fat", label: "Mono" },
    { key: "poly_fat", label: "Poly" },
];

/** Absorbs floating-point error, so 0.1 + 0.2 isn't "more than" 0.3. */
const FLOAT_TOLERANCE = 0.001;

export function exceedsTotalFat(b: FatBreakdown, total: number): boolean {
    return fatKinds.reduce((sum, k) => sum + (b[k.key] ?? 0), 0) > total + FLOAT_TOLERANCE;
}

export type FatPart = { key: FatKind | "unspecified"; label: string; grams: number; percent: number };

/**
 * The fat in these foods split by kind, as parts of their total fat. Whatever the foods don't
 * specify is its own last part. Null when there's no fat or no food has a breakdown.
 */
export function fatSplit(items: { food?: Food; amount: number }[]): FatPart[] | null {
    const sum = (value: (f: Food) => number | null | undefined) =>
        items.reduce((total, i) => total + (i.food ? (value(i.food) ?? 0) * (Number(i.amount) || 0) : 0), 0);
    const total = sum((f) => f.fat);
    const known = fatKinds.filter((k) => items.some((i) => i.food?.[k.key] != null));
    if (!(total > 0) || !known.length) return null;

    const part = (key: FatPart["key"], label: string, grams: number): FatPart => ({
        key, label, grams, percent: (grams / total) * 100,
    });
    const parts = known.map((k) => part(k.key, k.label, sum((f) => f[k.key])));
    const unspecified = total - parts.reduce((s, p) => s + p.grams, 0);
    return unspecified >= 0.05 ? [...parts, part("unspecified", "Not specified", unspecified)] : parts;
}

/** "1.9 g · 14%" */
export function fatPartValue(p: FatPart): string {
    return `${Math.round(p.grams * 10) / 10} g · ${Math.round(p.percent)}%`;
}
