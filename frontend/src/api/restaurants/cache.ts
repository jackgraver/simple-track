import type { Restaurant, RestaurantDetail } from "./types";

/** `ids` take the places they already hold in the list, in the new order; every other row stays. */
export function reorderSlots(list: Restaurant[], ids: number[]): Restaurant[] {
    const byId = new Map(list.map((r) => [r.ID, r]));
    const moved = ids.map((id) => byId.get(id)).filter((r): r is Restaurant => r !== undefined);
    const movedIds = new Set(moved.map((r) => r.ID));
    let next = 0;
    return list.map((r) => (movedIds.has(r.ID) ? moved[next++]! : r));
}

/** The list with one restaurant replaced by a fresh copy from the server (its dishes dropped). */
export function upsertRow(list: Restaurant[], detail: RestaurantDetail): Restaurant[] {
    const { dishes: _dishes, ...row } = detail;
    const at = list.findIndex((r) => r.ID === row.ID);
    if (at < 0) return [...list, row];
    return list.map((r, i) => (i === at ? row : r));
}
