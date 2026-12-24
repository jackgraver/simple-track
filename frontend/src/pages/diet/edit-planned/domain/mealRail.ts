import type { SavedMeal } from "~/api/diet/types";
import { savedMealMacros } from "./planWeek";

export type RailTab = "most" | "recent" | "fits";

/** Meals picked in the rail, in the order they were picked (the order they get added in). */
export type Selection = { ids: number[]; anchor: number | null };

export const EMPTY_SELECTION: Selection = { ids: [], anchor: null };

export type PickMods = { shift: boolean; toggle: boolean };

/**
 * Click: just this meal (clicking the only selected meal clears it). Ctrl/Cmd: add or remove it.
 * Shift: the meals between the last pick and this one, in the list's current order, added after
 * whatever is already picked.
 */
export function pick(sel: Selection, id: number, order: readonly number[], mods: PickMods): Selection {
    if (mods.shift && sel.anchor !== null) {
        const a = order.indexOf(sel.anchor);
        const b = order.indexOf(id);
        if (a >= 0 && b >= 0) {
            const range = a <= b ? order.slice(a, b + 1) : order.slice(b, a + 1).reverse();
            const ids = [...sel.ids, ...range.filter((r) => !sel.ids.includes(r))];
            return { ids, anchor: sel.anchor };
        }
    }
    if (mods.toggle || mods.shift) {
        const ids = sel.ids.includes(id) ? sel.ids.filter((x) => x !== id) : [...sel.ids, id];
        return { ids, anchor: id };
    }
    if (sel.ids.length === 1 && sel.ids[0] === id) return EMPTY_SELECTION;
    return { ids: [id], anchor: id };
}

/** Drops picks that are no longer in the list (a deleted saved meal). */
export function pruneSelection(sel: Selection, ids: readonly number[]): Selection {
    const keep = sel.ids.filter((id) => ids.includes(id));
    if (keep.length === sel.ids.length) return sel;
    return { ids: keep, anchor: sel.anchor !== null && ids.includes(sel.anchor) ? sel.anchor : null };
}

function normalise(s: string): string {
    return s.toLocaleLowerCase().normalize("NFKD").replace(/\p{M}/gu, "");
}

/** Every word of the query appears in the name (any order, case and accents ignored). */
export function matchesQuery(name: string, query: string): boolean {
    const words = normalise(query).split(/\s+/).filter(Boolean);
    const n = normalise(name);
    return words.every((w) => n.includes(w));
}

const lastPlanned = (sm: SavedMeal) => (sm.last_planned_at ? Date.parse(sm.last_planned_at) : 0);
const byName = (a: SavedMeal, b: SavedMeal) => a.name.localeCompare(b.name);

/**
 * The rail's list for a tab. Most planned: by count, then recency. Recent: newest pick first, never
 * planned last. Fits: closest kcal to what's left of the day (`left`); with no target it falls back
 * to Most planned.
 */
export function railMeals(meals: readonly SavedMeal[], tab: RailTab, query: string, left: number | null): SavedMeal[] {
    const list = meals.filter((m) => matchesQuery(m.name, query));
    if (tab === "fits" && left !== null) {
        const kcal = new Map(list.map((m) => [m.ID, savedMealMacros(m).calories]));
        return list.sort((a, b) => Math.abs(kcal.get(a.ID)! - left) - Math.abs(kcal.get(b.ID)! - left) || byName(a, b));
    }
    if (tab === "recent") return list.sort((a, b) => lastPlanned(b) - lastPlanned(a) || byName(a, b));
    return list.sort(
        (a, b) => (b.planned_count ?? 0) - (a.planned_count ?? 0) || lastPlanned(b) - lastPlanned(a) || byName(a, b),
    );
}

export const RAIL_TOP_MAX = 8;
export const FITS_TOP = 5;
export const RECENT_DAYS = 14;
const DAY_MS = 86_400_000;

export type RailSections = { top: SavedMeal[]; others: SavedMeal[] };

/**
 * The tab's best matches on top and every other meal, by name, under them. Frequent: planned at
 * least twice (in the usage window); Recent: planned in the last two weeks; Fits: the closest few.
 * A search shows one list.
 */
export function railSections(
    meals: readonly SavedMeal[],
    tab: RailTab,
    query: string,
    left: number | null,
    now = Date.now(),
): RailSections {
    const sorted = railMeals(meals, tab, query, left);
    if (query.trim()) return { top: sorted, others: [] };
    const qualifies = (m: SavedMeal, i: number) => {
        if (tab === "fits") return left !== null && i < FITS_TOP;
        if (tab === "recent") return lastPlanned(m) > 0 && now - lastPlanned(m) <= RECENT_DAYS * DAY_MS;
        return (m.planned_count ?? 0) >= 2;
    };
    const top = sorted.filter(qualifies).slice(0, RAIL_TOP_MAX);
    const inTop = new Set(top.map((m) => m.ID));
    return { top, others: sorted.filter((m) => !inTop.has(m.ID)).sort(byName) };
}
