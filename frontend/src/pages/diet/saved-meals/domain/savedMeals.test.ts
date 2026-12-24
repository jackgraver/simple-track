import { describe, expect, it } from "vitest";
import type { SavedMeal } from "~/api/diet/types";
import { copyName, itemsPayload, libraryRows, sameFoodsAs } from "./savedMeals";

const saved = (ID: number, name: string, items: [number, number][], planned_count = 0): SavedMeal => ({
    ID,
    name,
    planned_count,
    items: items.map(([food_id, amount], n) => ({ ID: n, saved_meal_id: ID, food_id, amount })),
});

describe("copyName", () => {
    it("adds (copy), then counts up past names already taken", () => {
        expect(copyName("Oats", ["Oats"])).toBe("Oats (copy)");
        expect(copyName("Oats", ["Oats", "oats (copy)"])).toBe("Oats (copy 2)");
    });

    it("copying a copy doesn't stack suffixes", () => {
        expect(copyName("Oats (copy)", ["Oats", "Oats (copy)"])).toBe("Oats (copy 2)");
        expect(copyName("Oats (copy 2)", ["Oats (copy)", "Oats (copy 2)"])).toBe("Oats (copy 3)");
    });
});

describe("sameFoodsAs", () => {
    const list = [saved(1, "Oats", [[10, 1], [11, 0.5]]), saved(2, "Eggs", [[12, 2]])];

    it("matches the same foods and amounts in any order", () => {
        expect(sameFoodsAs([{ food_id: 11, amount: 0.5 }, { food_id: 10, amount: 1 }], list)?.ID).toBe(1);
    });

    it("a different amount or an extra food is not a match", () => {
        expect(sameFoodsAs([{ food_id: 12, amount: 3 }], list)).toBeNull();
        expect(sameFoodsAs([{ food_id: 12, amount: 2 }, { food_id: 10, amount: 1 }], list)).toBeNull();
    });

    it("an empty meal matches nothing", () => {
        expect(sameFoodsAs([], [saved(3, "Empty", [])])).toBeNull();
    });
});

describe("libraryRows", () => {
    const list = [saved(1, "Toast", [], 1), saved(2, "Oats", [], 5), saved(3, "Eggs", [], 5)];

    it("sorts by name, or by times planned with name breaking ties", () => {
        expect(libraryRows(list, "", "name").map((r) => r.sm.ID)).toEqual([3, 2, 1]);
        expect(libraryRows(list, "", "planned").map((r) => r.sm.ID)).toEqual([3, 2, 1]);
        expect(libraryRows([list[0]!, list[1]!], "", "planned").map((r) => r.sm.ID)).toEqual([2, 1]);
    });

    it("search matches the name, ignoring case", () => {
        expect(libraryRows(list, " oAT ", "name").map((r) => r.sm.ID)).toEqual([2]);
    });
});

describe("itemsPayload", () => {
    it("fills the group fields the API expects", () => {
        expect(itemsPayload([{ food_id: 1, amount: 2 }])).toEqual([
            { food_id: 1, amount: 2, group_id: "", group_label: "", composite_food_id: null },
        ]);
    });
});
