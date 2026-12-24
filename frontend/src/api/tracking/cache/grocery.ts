/** Grocery rules for the cached list (`trackingKeys.groceryItems`); plain row patches are in `api/listCache.ts`. */
import { tempIdFor } from "~/api/ids";
import { addRow, removeRow, replaceRow, restoreRow } from "~/api/listCache";
import type { GroceryItem } from "~/api/tracking/types";

export type AddGroceryItemVars = { client_id: string; name: string };

/** Identifies a row: its server id, or its client_id while the id is still temporary. */
export type GroceryItemRef = { id: number; client_id?: string | null };

export function optimisticGroceryItem(v: AddGroceryItemVars): GroceryItem {
    return { ID: tempIdFor(v.client_id), client_id: v.client_id, name: v.name, completed_at: null };
}

function findRow(list: GroceryItem[], v: GroceryItemRef): GroceryItem | undefined {
    const others = removeRow(list, v);
    return list.find((r) => !others.includes(r));
}

/** A repeated item moves to the end of the list. */
export function moveGroceryItemToBottomInList(old: GroceryItem[], v: GroceryItemRef): GroceryItem[] {
    const row = findRow(old, v);
    return row ? addRow(removeRow(old, v), row) : old;
}

/** The current row goes back, not the snapshot's copy: its create may have been reconciled since. */
export function revertMoveToBottom(cur: GroceryItem[], v: GroceryItemRef, snapshot: GroceryItem[]): GroceryItem[] {
    const row = findRow(cur, v);
    if (!row || !findRow(snapshot, v)) return cur;
    return restoreRow(removeRow(cur, v), replaceRow(snapshot, v, row), v);
}

/** Path ref for complete/move: the client_id when known (works before the create returns), else the id. */
export function groceryPathRef(v: GroceryItemRef): string {
    return v.client_id ?? String(v.id);
}
