import type { MealItem } from "~/api/diet/types";

export function formatNum(n: number): number {
    const s = n.toFixed(2);
    return Number(s.replace(/\.?0+$/, ""));
}

export function itemServingAmount(item: MealItem): number {
    return (item.food?.serving_amount || 1) * item.amount;
}

/** "180g Salmon", "2 Bananas": a gram amount never pluralises the name. */
export function itemLabel(item: { amount: number; food?: { name?: string; serving_amount?: number; serving_type?: string } | null }): string {
    const name = item.food?.name ?? "Unknown food";
    const amount = formatNum((item.food?.serving_amount || 1) * Number(item.amount));
    if (item.food?.serving_type === "g") return `${amount}g ${name}`;
    const plural = Number(item.amount) > 1 && !name.endsWith("s") ? "s" : "";
    return `${amount} ${name}${plural}`;
}
