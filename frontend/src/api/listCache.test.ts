import { describe, expect, it } from "vitest";

import {
    addRow,
    patchFields,
    patchRow,
    removeRow,
    reorderSlots,
    replaceRow,
    restoreRow,
    revertFields,
    revertRow,
    type Row,
} from "./listCache";

type Item = Row & { name?: string; fav?: boolean; note?: string | null };
const rows = (...ids: number[]): Item[] => ids.map((ID) => ({ ID, name: `n${ID}` }));
const ids = (list: Item[]) => list.map((r) => r.ID);
const temp: Item = { ID: -7, client_id: "c1", name: "temp" };

describe("addRow / removeRow / replaceRow", () => {
    it("appends once per client_id", () => {
        const added = addRow(rows(1), temp);
        expect(ids(added)).toEqual([1, -7]);
        expect(addRow(added, { ...temp })).toBe(added);
    });

    it("removes by id or client_id, and returns the same array when absent", () => {
        const list = [...rows(1, 2), temp];
        expect(ids(removeRow(list, { id: 1 }))).toEqual([2, -7]);
        expect(ids(removeRow(list, { client_id: "c1" }))).toEqual([1, 2]);
        expect(removeRow(list, { id: 9 })).toBe(list);
    });

    it("never matches on a missing client_id", () => {
        const list: Item[] = [{ ID: 1, client_id: null }, { ID: 2, client_id: "" }, { ID: 3 }];
        for (const client_id of [null, "", undefined]) expect(removeRow(list, { client_id })).toBe(list);
    });

    it("finds a saved row by client_id when the ref still has the temp id", () => {
        expect(removeRow([{ ID: 40, client_id: "c1" }], { id: -7, client_id: "c1" })).toEqual([]);
    });

    it("swaps in the server row in place, and leaves an absent one absent", () => {
        const saved: Item = { ID: 40, client_id: "c1" };
        const list = [rows(1)[0]!, temp, rows(2)[0]!];
        const next = replaceRow(list, { client_id: "c1" }, saved);
        expect(ids(next)).toEqual([1, 40, 2]);
        expect(next[0]).toBe(list[0]);
        expect(ids(replaceRow(rows(1), { client_id: "c1" }, saved))).toEqual([1]);
    });
});

describe("restoreRow", () => {
    it.each([
        ["in the middle", [5, 3], [5, 4, 3], 4, [5, 4, 3]],
        ["first", [4, 3], [5, 4, 3], 5, [5, 4, 3]],
        ["last", [5, 4], [5, 4, 3], 3, [5, 4, 3]],
        ["when a sibling removed the row above", [3], [5, 4, 3], 4, [4, 3]],
        ["when a sibling removed several rows above", [6, 2], [6, 5, 4, 3, 2], 3, [6, 3, 2]],
        ["keeping a sibling's added row", [5, 3, 9], [5, 4, 3], 4, [5, 4, 3, 9]],
        ["into an empty list", [], [5, 4], 4, [4]],
    ])("puts the row back %s", (_name, current, snapshot, id, expected) => {
        expect(ids(restoreRow(rows(...current), rows(...snapshot), { id }))).toEqual(expected);
    });

    it("finds a neighbour that got its server id since the snapshot", () => {
        const current: Item[] = [...rows(1), { ID: 40, client_id: "c1" }];
        expect(ids(restoreRow(current, [...rows(1), temp, ...rows(2)], { id: 2 }))).toEqual([1, 40, 2]);
    });

    it("is a no-op when the row is present or not in the snapshot", () => {
        const current = rows(1, 2);
        expect(restoreRow(current, rows(1, 2), { id: 2 })).toBe(current);
        expect(restoreRow(current, rows(1, 2), { id: 9 })).toBe(current);
    });
});

describe("field patches", () => {
    it("writes null but ignores undefined", () => {
        const row: Item = { ID: 1, name: "a", note: "x" };
        expect(patchFields(row, { note: null, name: undefined })).toEqual({ ID: 1, name: "a", note: null });
    });

    it("reverts only the changed fields, keeping a sibling's", () => {
        const before: Item = { ID: 1, name: "a", fav: false };
        const current: Item = { ID: 1, name: "b", fav: true };
        expect(revertFields(current, before, { fav: true, name: undefined })).toEqual({ ID: 1, name: "b", fav: false });
    });

    it("patches and reverts one row of a list, keeping the others by identity", () => {
        const list = rows(1, 2);
        const patched = patchRow(list, { id: 2 }, { fav: true });
        expect(patched[0]).toBe(list[0]);
        expect(patched[1]).toEqual({ ID: 2, name: "n2", fav: true });
        expect(revertRow(patched, list, { id: 2 }, { fav: true })[1]!.fav).toBeUndefined();
        expect(revertRow(patched, rows(1), { id: 2 }, { fav: true })).toBe(patched);
    });
});

describe("reorderSlots", () => {
    it("fills the moved rows' slots and leaves the rest, ignoring unknown ids", () => {
        const list = rows(1, 2, 3, 4, 5);
        expect(ids(reorderSlots(list, [4, 2]))).toEqual([1, 4, 3, 2, 5]);
        expect(ids(reorderSlots(list, [3, 1, 2, 4, 5]))).toEqual([3, 1, 2, 4, 5]);
        expect(ids(reorderSlots(list, [9, 2]))).toEqual([1, 2, 3, 4, 5]);
    });
});
