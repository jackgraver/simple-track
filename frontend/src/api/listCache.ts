/** Pure patches for a cached flat list of rows, used by the optimistic hooks (`api/optimistic.ts`). */

export type Row = { ID: number; client_id?: string | null };

/** Finds a row by server id or by `client_id`, which also works while its id is still temporary. */
export type RowRef = { id?: number; client_id?: string | null };

const matches = (row: Row, ref: RowRef) => row.ID === ref.id || (!!ref.client_id && row.client_id === ref.client_id);

export function findRow<T extends Row>(list: T[], ref: RowRef): T | undefined {
    return list.find((r) => matches(r, ref));
}

/** Append a row. Already there by `client_id` (a retry): the same array. */
export function addRow<T extends Row>(list: T[], row: T): T[] {
    return row.client_id && list.some((r) => r.client_id === row.client_id) ? list : [...list, row];
}

/** Absent: the same array. */
export function removeRow<T extends Row>(list: T[], ref: RowRef): T[] {
    return list.some((r) => matches(r, ref)) ? list.filter((r) => !matches(r, ref)) : list;
}

/**
 * Swap in the server's row. An absent row stays absent: it may have been deleted while its create
 * was in flight, and the settle refetch has the final say.
 */
export function replaceRow<T extends Row>(list: T[], ref: RowRef, row: T): T[] {
    return list.map((r) => (matches(r, ref) ? row : r));
}

/**
 * Undo a removal without touching siblings' changes: the row goes back after its nearest preceding
 * snapshot neighbour that is still listed, or first. An index would be off once a sibling removed a row.
 */
export function restoreRow<T extends Row>(current: T[], snapshot: T[], ref: RowRef): T[] {
    if (current.some((r) => matches(r, ref))) return current;
    const from = snapshot.findIndex((r) => matches(r, ref));
    if (from < 0) return current;
    let at = 0;
    for (let i = from - 1; i >= 0 && at === 0; i--) {
        const { ID, client_id } = snapshot[i]!;
        at = current.findIndex((r) => matches(r, { id: ID, client_id })) + 1;
    }
    return [...current.slice(0, at), snapshot[from]!, ...current.slice(at)];
}

/** `null` is written; `undefined` means "not changed". */
export function patchFields<T extends object>(row: T, fields: Partial<T>): T {
    const next = { ...row };
    for (const key of changedKeys(fields)) next[key] = fields[key] as T[keyof T];
    return next;
}

/** Put back only the keys `fields` changed, leaving a sibling's edits to other fields alone. */
export function revertFields<T extends object>(row: T, snapshot: T, fields: Partial<T>): T {
    const next = { ...row };
    for (const key of changedKeys(fields)) next[key] = snapshot[key];
    return next;
}

export function patchRow<T extends Row>(list: T[], ref: RowRef, fields: Partial<T>): T[] {
    return list.map((r) => (matches(r, ref) ? patchFields(r, fields) : r));
}

export function revertRow<T extends Row>(current: T[], snapshot: T[], ref: RowRef, fields: Partial<T>): T[] {
    const before = findRow(snapshot, ref);
    return before ? current.map((r) => (matches(r, ref) ? revertFields(r, before, fields) : r)) : current;
}

/** `ids`, in their new order, take the slots they already hold; every other row keeps its place. */
export function reorderSlots<T extends Row>(list: T[], ids: number[]): T[] {
    const byId = new Map(list.map((r) => [r.ID, r]));
    const moved = ids.map((id) => byId.get(id)).filter((r): r is T => r !== undefined);
    const movedIds = new Set(moved.map((r) => r.ID));
    let next = 0;
    return list.map((r) => (movedIds.has(r.ID) ? moved[next++]! : r));
}

function changedKeys<T extends object>(fields: Partial<T>): (keyof T)[] {
    return (Object.keys(fields) as (keyof T)[]).filter((k) => fields[k] !== undefined);
}
