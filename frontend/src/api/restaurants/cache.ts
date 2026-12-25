import { replaceRow } from "~/api/listCache";
import type { Restaurant, RestaurantDetail } from "./types";

/** Stores the server's copy without its dishes, appending a restaurant the list lacks. */
export function upsertRow(list: Restaurant[], detail: RestaurantDetail): Restaurant[] {
    const { dishes: _dishes, ...row } = detail;
    return list.some((r) => r.ID === row.ID) ? replaceRow(list, { id: row.ID }, row) : [...list, row];
}
