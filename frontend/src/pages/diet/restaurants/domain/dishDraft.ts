import type { DishInput } from "~/api/restaurants/types";
import { parsePrice } from "./price";

/** A dish being typed in; `price` is still text. */
export type DishDraft = { name: string; rating: number | null; price: string };
/** A dish ready to save. */
export type NewDish = { name: string; rating: number | null; price: number | null } & DishInput;

const DEFAULT_RATING = 2.5;
export const emptyDraft = (): DishDraft => ({ name: "", rating: DEFAULT_RATING, price: "" });

/** The dish a draft describes, or null while its name is empty or its price isn't one. */
export function dishFromDraft(draft: DishDraft): NewDish | null {
    const name = draft.name.trim();
    const price = parsePrice(draft.price);
    return name && price !== undefined ? { name, rating: draft.rating, price } : null;
}

/** The server refuses two dishes with one name, whatever the case. */
export function hasDish(dishes: { name: string }[], name: string): boolean {
    return dishes.some((d) => d.name.toLowerCase() === name.trim().toLowerCase());
}
