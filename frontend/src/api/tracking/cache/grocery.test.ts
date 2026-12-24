import { describe, expect, it } from "vitest";

import { tempIdFor } from "~/api/ids";
import type { GroceryItem } from "~/api/tracking/types";
import { groceryPathRef, moveGroceryItemToBottomInList, optimisticGroceryItem, revertMoveToBottom } from "./grocery";

const item = (ID: number, name: string, client_id?: string): GroceryItem => ({ ID, name, completed_at: null, client_id });
const base = [item(1, "milk"), item(2, "eggs"), item(3, "bread")];
const temp = optimisticGroceryItem({ client_id: "c1", name: "rice" });
const tempRef = { id: temp.ID, client_id: "c1" };

describe("grocery cache rules", () => {
    it("builds an active row on a temp id", () => {
        expect(temp).toEqual({ ID: tempIdFor("c1"), client_id: "c1", name: "rice", completed_at: null });
    });

    it("addresses a row by client_id when it has one, else by id", () => {
        expect(groceryPathRef(tempRef)).toBe("c1");
        expect(groceryPathRef({ id: 4 })).toBe("4");
    });

    it("moving to the bottom takes the row to the end; revert puts it back where it was", () => {
        const moved = moveGroceryItemToBottomInList(base, { id: 1 });
        expect(moved.map((r) => r.ID)).toEqual([2, 3, 1]);
        expect(revertMoveToBottom(moved, { id: 1 }, base)).toEqual(base);
        expect(moveGroceryItemToBottomInList(base, { id: 99 })).toEqual(base);
    });

    it("moves a row by client_id while its id is temporary, and moves back the current row", () => {
        const snapshot = [temp, ...base];
        expect(moveGroceryItemToBottomInList(snapshot, tempRef)).toEqual([...base, temp]);
        const saved = item(9, "rice", "c1");
        expect(revertMoveToBottom([...base, saved], tempRef, snapshot)).toEqual([saved, ...base]);
    });

    it("revert leaves the list alone when the row is gone or was not in the snapshot", () => {
        expect(revertMoveToBottom(base, tempRef, [temp, ...base])).toEqual(base);
        expect(revertMoveToBottom([...base, temp], tempRef, base)).toEqual([...base, temp]);
    });
});
