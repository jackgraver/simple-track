import type { SavedMeal, SavedMealItemPayload } from "~/api/diet/types";
import { savedMealMacros } from "~/pages/diet/edit-planned/domain/planWeek";

type ItemLike = {
    food_id: number;
    amount: number;
    group_id?: string;
    group_label?: string;
    composite_food_id?: number | null;
};

export function itemsPayload(items: ItemLike[]): SavedMealItemPayload[] {
    return items.map((i) => ({
        food_id: i.food_id,
        amount: i.amount,
        group_id: i.group_id ?? "",
        group_label: i.group_label ?? "",
        composite_food_id: i.composite_food_id ?? null,
    }));
}

/** "Oats (copy)", then "Oats (copy 2)" and so on, skipping names already taken. */
export function copyName(name: string, taken: string[]): string {
    const base = name.trim().replace(/ \(copy(?: \d+)?\)$/, "");
    const used = new Set(taken.map((n) => n.trim().toLowerCase()));
    for (let n = 1; ; n++) {
        const candidate = n === 1 ? `${base} (copy)` : `${base} (copy ${n})`;
        if (!used.has(candidate.toLowerCase())) return candidate;
    }
}

const foodsKey = (items: ItemLike[]) =>
    items
        .map((i) => `${i.composite_food_id ?? 0}:${i.food_id}:${Math.round(i.amount * 1000)}`)
        .sort()
        .join("|");

/** A saved meal with exactly these foods in these amounts, ignoring order and grouping. */
export function sameFoodsAs(items: ItemLike[], saved: SavedMeal[]): SavedMeal | null {
    if (items.length === 0) return null;
    const key = foodsKey(items);
    return saved.find((s) => foodsKey(s.items) === key) ?? null;
}

export type LibrarySort = "name" | "planned";

export function libraryRows(saved: SavedMeal[], query: string, sort: LibrarySort) {
    const q = query.trim().toLowerCase();
    const rows = saved
        .filter((s) => !q || s.name.toLowerCase().includes(q))
        .map((sm) => ({ sm, macros: savedMealMacros(sm) }));
    const byName = (a: SavedMeal, b: SavedMeal) => a.name.localeCompare(b.name);
    return rows.sort((a, b) =>
        sort === "planned"
            ? (b.sm.planned_count ?? 0) - (a.sm.planned_count ?? 0) || byName(a.sm, b.sm)
            : byName(a.sm, b.sm),
    );
}
